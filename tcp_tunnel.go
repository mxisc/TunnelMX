package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

func (a *app) serveTCPTunnel(w http.ResponseWriter, r *http.Request, hostname string) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ip := clientIP(r)
	a.mu.RLock()
	mapping, exists := a.data.Routes[hostname]
	target := a.routeTargets[hostname]
	paused := exists && a.data.Devices[mapping.Device].Paused
	tunnel := a.tunnels[mapping.Device]
	bfCfg := a.effectiveBruteForceSettings()
	a.mu.RUnlock()

	if !exists || target == nil || target.Scheme != "tcp" {
		http.NotFound(w, r)
		return
	}
	if paused {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "设备穿透已暂停", http.StatusServiceUnavailable)
		return
	}

	token, hasBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !a.brute.beginAttempt(ip, bfCfg, false) {
		http.Error(w, "连接失败，请稍后再试", http.StatusTooManyRequests)
		return
	}
	if !a.loginLimiter.allow(r) {
		a.brute.cancelAttempt(ip)
		http.Error(w, "连接失败，请稍后再试", http.StatusTooManyRequests)
		return
	}

	validToken := mapping.Token != "" && hasBearer && subtle.ConstantTimeCompare([]byte(mapping.Token), []byte(token)) == 1
	justBlocked := a.brute.finishAttempt(ip, "TCP 隧道鉴权", hostname, validToken, bfCfg, false)
	if !validToken {
		if justBlocked {
			a.recordAudit("auth", "error", "触发防爆破封禁", "TCP 客户端", hostname, ip, fmt.Sprintf("连续失败 %d 次，封禁 %d 分钟", bfCfg.MaxFailures, bfCfg.LockMinutes))
			http.Error(w, "连接失败，请稍后再试", http.StatusTooManyRequests)
			return
		}
		a.recordAudit("auth", "warn", "TCP 鉴权失败", "TCP 客户端", hostname, ip, "令牌无效")
		http.Error(w, "访问令牌无效", http.StatusUnauthorized)
		return
	}

	if tunnel == nil || tunnel.session == nil || tunnel.session.IsClosed() {
		http.Error(w, "设备离线", http.StatusServiceUnavailable)
		return
	}

	dialCtx, dialCancel := context.WithTimeout(r.Context(), 10*time.Second)
	backend, err := openTarget(dialCtx, tunnel.session, target.Host)
	dialCancel()
	if err != nil {
		a.audit.recordProxyError(hostname, ip, err.Error())
		http.Error(w, "无法连接内网目标", http.StatusBadGateway)
		return
	}
	backend = tunnel.trackConn(backend)
	defer backend.Close()

	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ws.SetReadLimit(-1)

	a.recordAudit("route", "info", "TCP 隧道连接", "TCP 客户端", hostname, ip, target.Host)

	connCtx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go keepaliveWSPing(connCtx, cancel, ws, 25*time.Second)

	wsConn := websocket.NetConn(connCtx, ws, websocket.MessageBinary)
	bridgeBidirectional(connCtx, wsConn, backend)
}

func keepaliveWSPing(ctx context.Context, cancel context.CancelFunc, ws *websocket.Conn, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pingCtx, pingCancel := context.WithTimeout(ctx, 10*time.Second)
			err := ws.Ping(pingCtx)
			pingCancel()
			if err != nil {
				cancel()
				return
			}
		}
	}
}

func bridgeBidirectional(ctx context.Context, aConn, bConn net.Conn) {
	var once sync.Once
	closeBoth := func() {
		once.Do(func() {
			_ = aConn.Close()
			_ = bConn.Close()
		})
	}
	defer closeBoth()

	stopWatch := context.AfterFunc(ctx, closeBoth)
	defer stopWatch()

	copyStream := func(dst, src net.Conn) {
		buf := proxyBufferPool.Get()
		defer proxyBufferPool.Put(buf)
		_, _ = io.CopyBuffer(dst, src, buf)
		closeBoth()
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		copyStream(aConn, bConn)
	}()
	copyStream(bConn, aConn)
	wg.Wait()
}

func normalizeTCPProxyURL(raw string) (string, string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", errors.New("missing -url (for example https://rdp.tun.mxin.me)")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "wss") ||
		parsed.Hostname() == "" || parsed.User != nil ||
		(parsed.Path != "" && parsed.Path != "/") ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return "", "", errors.New("-url must be an HTTPS origin (for example https://rdp.tun.mxin.me)")
	}
	endpoint := url.URL{Scheme: "wss", Host: parsed.Host, Path: internal + "tcp"}
	return endpoint.String(), parsed.Host, nil
}

func runTCPProxy(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("tcp", flag.ContinueOnError)
	targetRaw := flags.String("url", "", "remote TCP route URL (e.g. https://rdp.tun.mxin.me)")
	listenAddr := flags.String("listen", "127.0.0.1:13389", "local TCP listen address")
	token := flags.String("token", "", "TCP route access token (or set TUNNELMX_TCP_TOKEN)")
	if err := flags.Parse(args); err != nil {
		return err
	}

	endpoint, remoteHost, err := normalizeTCPProxyURL(*targetRaw)
	if err != nil {
		return err
	}
	tok := strings.TrimSpace(*token)
	if tok == "" {
		tok = strings.TrimSpace(os.Getenv("TUNNELMX_TCP_TOKEN"))
	}
	if !validHex(tok, 64) {
		return errors.New("missing or invalid -token (expected 64-character hex token)")
	}

	listener, err := net.Listen("tcp", strings.TrimSpace(*listenAddr))
	if err != nil {
		return err
	}
	defer listener.Close()
	stopWatch := context.AfterFunc(ctx, func() { _ = listener.Close() })
	defer stopWatch()

	// Clone DefaultTransport so corporate/VPN ProxyFromEnvironment settings remain intact,
	// while forcing HTTP/1.1 for reliable WebSocket upgrade through proxies and CDNs.
	var dialTransport *http.Transport
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		dialTransport = base.Clone()
		dialTransport.ForceAttemptHTTP2 = false
	} else {
		dialTransport = &http.Transport{
			Proxy:             http.ProxyFromEnvironment,
			ForceAttemptHTTP2: false,
		}
	}
	httpClient := &http.Client{
		Transport: dialTransport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	log.Printf("TCP proxy listening on %s -> %s", listener.Addr().String(), remoteHost)

	var wg sync.WaitGroup
	defer wg.Wait()

	for {
		localConn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		if tc, ok := localConn.(*net.TCPConn); ok {
			_ = tc.SetKeepAlive(true)
			_ = tc.SetKeepAlivePeriod(30 * time.Second)
			_ = tc.SetNoDelay(true)
		}
		wg.Add(1)
		go func(c net.Conn) {
			defer wg.Done()
			defer c.Close()

			dialCtx, dialCancel := context.WithTimeout(ctx, 15*time.Second)
			ws, res, err := websocket.Dial(dialCtx, endpoint, &websocket.DialOptions{
				HTTPClient: httpClient,
				HTTPHeader: http.Header{
					"Authorization": {"Bearer " + tok},
					"User-Agent":    {"TunnelMX/" + appVersion},
				},
			})
			dialCancel()
			if err != nil {
				if res != nil && res.Body != nil {
					msg, _ := io.ReadAll(io.LimitReader(res.Body, 256))
					_ = res.Body.Close()
					log.Printf("tcp dial %s: %s (%s)", remoteHost, res.Status, strings.TrimSpace(string(msg)))
					return
				}
				log.Printf("tcp dial %s: %v", remoteHost, err)
				return
			}
			defer ws.CloseNow()
			ws.SetReadLimit(-1)

			connCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			go keepaliveWSPing(connCtx, cancel, ws, 25*time.Second)

			wsConn := websocket.NetConn(connCtx, ws, websocket.MessageBinary)
			bridgeBidirectional(connCtx, c, wsConn)
		}(localConn)
	}
}
