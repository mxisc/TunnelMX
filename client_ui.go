package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const defaultClientUIAddr = "127.0.0.1:17890"

type clientPanelSession struct {
	PanelURL  string    `json:"panel_url"`
	Token     string    `json:"token"`
	Actor     string    `json:"actor,omitempty"`
	ExpiresAt time.Time `json:"expires_at"`
}

type clientStateFile struct {
	Sessions map[string]clientPanelSession `json:"sessions,omitempty"`
}

type pendingClientAuth struct {
	State    string
	Host     string
	PanelURL string
	Expires  time.Time
}

type activeClientTunnel struct {
	hostname    string
	panelURL    string
	localPort   int
	listenAddr  string
	cancel      context.CancelFunc
	listener    net.Listener
	activeConns atomic.Int64
	totalConns  atomic.Int64

	mu                sync.RWMutex
	deviceName        string
	connectedAt       time.Time
	degraded          bool
	reconnectCount    int
	deviceConnectedAt int64
	lastError         string
}

func (t *activeClientTunnel) setDeviceName(name string) {
	if name == "" {
		return
	}
	t.mu.Lock()
	t.deviceName = name
	t.mu.Unlock()
}

func (t *activeClientTunnel) setError(msg string) {
	t.mu.Lock()
	t.lastError = msg
	t.mu.Unlock()
}

func (t *activeClientTunnel) markDegraded(msg string) {
	t.mu.Lock()
	t.degraded = true
	if msg != "" {
		t.lastError = msg
	}
	t.mu.Unlock()
}

func (t *activeClientTunnel) markHealthy(deviceConnectedAt int64) {
	t.mu.Lock()
	reconnected := t.degraded
	if deviceConnectedAt > 0 && t.deviceConnectedAt > 0 && deviceConnectedAt != t.deviceConnectedAt {
		reconnected = true
	}
	if deviceConnectedAt > 0 {
		t.deviceConnectedAt = deviceConnectedAt
	}
	if reconnected {
		t.connectedAt = time.Now()
		t.reconnectCount++
	}
	t.degraded = false
	t.lastError = ""
	t.mu.Unlock()
}

func (t *activeClientTunnel) statusSnapshot() (deviceName string, connectedAt time.Time, degraded bool, reconnectCount int, lastError string) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.deviceName, t.connectedAt, t.degraded, t.reconnectCount, t.lastError
}

type clientUI struct {
	baseCtx     context.Context
	statePath   string
	listenAddr  string
	csrfToken   string
	httpClient  *http.Client
	wsClient    *http.Client
	scheme      string // "https" in production; overridable for loopback tests

	mu           sync.RWMutex
	sessions     map[string]clientPanelSession
	probes       map[string]tcpProbeResponse
	active       map[string]*activeClientTunnel
	pendingAuths map[string]pendingClientAuth
	lastProbe    *tcpProbeResponse
	lastAuthURL  string
}

func newClientHTTPClients() (*http.Client, *http.Client) {
	var baseTransport *http.Transport
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		baseTransport = base.Clone()
	} else {
		baseTransport = &http.Transport{Proxy: http.ProxyFromEnvironment}
	}
	wsTransport := baseTransport.Clone()
	wsTransport.ForceAttemptHTTP2 = false

	noRedirect := func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &http.Client{
			Timeout:       12 * time.Second,
			Transport:     baseTransport,
			CheckRedirect: noRedirect,
		}, &http.Client{
			Transport:     wsTransport,
			CheckRedirect: noRedirect,
		}
}

func newClientUI(ctx context.Context, statePath, listenAddr string, httpClient, wsClient *http.Client) *clientUI {
	if httpClient == nil || wsClient == nil {
		hc, wc := newClientHTTPClients()
		if httpClient == nil {
			httpClient = hc
		}
		if wsClient == nil {
			wsClient = wc
		}
	}
	ui := &clientUI{
		baseCtx:      ctx,
		statePath:    statePath,
		listenAddr:   listenAddr,
		csrfToken:    secret(),
		httpClient:   httpClient,
		wsClient:     wsClient,
		scheme:       "https",
		sessions:     make(map[string]clientPanelSession),
		probes:       make(map[string]tcpProbeResponse),
		active:       make(map[string]*activeClientTunnel),
		pendingAuths: make(map[string]pendingClientAuth),
	}
	ui.loadState()
	return ui
}

func (c *clientUI) loadState() {
	if c.statePath == "" {
		return
	}
	raw, err := os.ReadFile(c.statePath)
	if err != nil {
		return
	}
	var saved clientStateFile
	if err := json.Unmarshal(raw, &saved); err != nil {
		log.Printf("load client state: %v", err)
		return
	}
	now := time.Now()
	for panelURL, sess := range saved.Sessions {
		if sess.Token != "" && (sess.ExpiresAt.IsZero() || now.Before(sess.ExpiresAt)) {
			if sess.PanelURL == "" {
				sess.PanelURL = panelURL
			}
			c.sessions[panelURL] = sess
		}
	}
}

func (c *clientUI) saveStateLocked() {
	if c.statePath == "" {
		return
	}
	saved := clientStateFile{
		Sessions: make(map[string]clientPanelSession, len(c.sessions)),
	}
	now := time.Now()
	for panelURL, sess := range c.sessions {
		if sess.Token != "" && (sess.ExpiresAt.IsZero() || now.Before(sess.ExpiresAt)) {
			saved.Sessions[panelURL] = sess
		}
	}
	raw, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return
	}
	dir := filepath.Dir(c.statePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".tcp-client-*")
	if err != nil {
		return
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Close(); err != nil {
		return
	}
	if err := os.Rename(tmpName, c.statePath); err != nil {
		return
	}
	cleanup = false
}

func normalizeClientHost(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("请输入要检测的域名")
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http" && u.Scheme != "wss") ||
		u.Hostname() == "" || u.User != nil ||
		(u.Path != "" && u.Path != "/") ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", errors.New("域名格式无效，请输入有效的映射域名")
	}
	host := strings.ToLower(u.Hostname())
	if port := u.Port(); port != "" && port != "443" {
		if p, err := strconv.Atoi(port); err != nil || p <= 0 || p > 65535 {
			return "", errors.New("域名端口无效")
		}
		return net.JoinHostPort(host, port), nil
	}
	return host, nil
}

func (c *clientUI) remoteOrigin(host string) string {
	scheme := c.scheme
	if scheme == "" {
		scheme = "https"
	}
	return scheme + "://" + host
}

func (c *clientUI) wsScheme() string {
	if c.scheme == "http" {
		return "ws"
	}
	return "wss"
}

func (c *clientUI) candidateSessionLocked(host string) (clientPanelSession, bool) {
	if probe, ok := c.probes[host]; ok && probe.PanelURL != "" {
		if sess, exists := c.sessions[probe.PanelURL]; exists && sess.Token != "" {
			return sess, true
		}
	}
	bareHost := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		bareHost = h
	}
	bestLen := 0
	var best clientPanelSession
	var found bool
	for panelURL, sess := range c.sessions {
		if sess.Token == "" {
			continue
		}
		pu, err := url.Parse(panelURL)
		if err != nil {
			continue
		}
		ph := strings.ToLower(pu.Hostname())
		if bareHost == ph || strings.HasSuffix(bareHost, "."+ph) {
			if len(ph) > bestLen {
				bestLen = len(ph)
				best = sess
				found = true
			}
		}
	}
	if found {
		return best, true
	}
	if len(c.sessions) == 1 {
		for _, sess := range c.sessions {
			if sess.Token != "" {
				return sess, true
			}
		}
	}
	return clientPanelSession{}, false
}

func (c *clientUI) doProbeRequest(ctx context.Context, host, token string) (int, tcpProbeResponse, error) {
	endpoint := c.remoteOrigin(host) + internal + "tcp-probe"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, tcpProbeResponse{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "TunnelMX/"+appVersion)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return 0, tcpProbeResponse{}, fmt.Errorf("无法连接到 %s：%w", host, err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil {
		return res.StatusCode, tcpProbeResponse{}, err
	}
	var probe tcpProbeResponse
	if err := json.Unmarshal(body, &probe); err != nil {
		if res.StatusCode == http.StatusNotFound {
			return res.StatusCode, tcpProbeResponse{}, errors.New("目标服务端暂不支持客户端连接，请先升级服务端")
		}
		return res.StatusCode, tcpProbeResponse{}, fmt.Errorf("服务端返回异常响应 (HTTP %d)", res.StatusCode)
	}
	probe.Hostname = host
	return res.StatusCode, probe, nil
}

func (c *clientUI) buildAuthStartURLLocked(host, panelURL, authURL string) string {
	now := time.Now()
	for k, p := range c.pendingAuths {
		if !now.Before(p.Expires) {
			delete(c.pendingAuths, k)
		}
	}
	stateVal := secret()
	c.pendingAuths[stateVal] = pendingClientAuth{
		State:    stateVal,
		Host:     host,
		PanelURL: panelURL,
		Expires:  now.Add(10 * time.Minute),
	}
	cb := "http://" + c.listenAddr + "/api/auth/callback"
	if authURL == "" {
		authURL = strings.TrimRight(panelURL, "/") + internal + "client-auth"
	}
	u, err := url.Parse(authURL)
	if err != nil {
		return ""
	}
	q := u.Query()
	if host != "" {
		q.Set("host", host)
	}
	q.Set("callback", cb)
	q.Set("state", stateVal)
	u.RawQuery = q.Encode()
	return u.String()
}

func (c *clientUI) probeHost(ctx context.Context, rawHost string) (tcpProbeResponse, string, error) {
	host, err := normalizeClientHost(rawHost)
	if err != nil {
		return tcpProbeResponse{}, "", err
	}

	c.mu.RLock()
	cand, hasCand := c.candidateSessionLocked(host)
	c.mu.RUnlock()

	triedToken := ""
	triedPanel := ""
	if hasCand {
		triedToken = cand.Token
		triedPanel = cand.PanelURL
	}

	status, probe, err := c.doProbeRequest(ctx, host, triedToken)
	if err != nil {
		return tcpProbeResponse{}, "", err
	}

	if status == http.StatusUnauthorized || probe.AuthRequired {
		panelURL := probe.PanelURL
		// If we discovered a different panelURL that already has a saved session, retry once with it.
		if panelURL != "" && panelURL != triedPanel {
			c.mu.RLock()
			sess, ok := c.sessions[panelURL]
			c.mu.RUnlock()
			if ok && sess.Token != "" && sess.Token != triedToken {
				triedToken = sess.Token
				triedPanel = panelURL
				status, probe, err = c.doProbeRequest(ctx, host, triedToken)
				if err != nil {
					return tcpProbeResponse{}, "", err
				}
			}
		}
	}

	if status == http.StatusUnauthorized || probe.AuthRequired {
		c.mu.Lock()
		if triedPanel != "" && triedToken != "" {
			if cur, ok := c.sessions[triedPanel]; ok && cur.Token == triedToken {
				delete(c.sessions, triedPanel)
				c.saveStateLocked()
			}
		}
		authStartURL := c.buildAuthStartURLLocked(host, probe.PanelURL, probe.AuthURL)
		probeCopy := probe
		c.lastProbe = &probeCopy
		c.lastAuthURL = authStartURL
		c.mu.Unlock()
		return probe, authStartURL, nil
	}

	if status != http.StatusOK {
		msg := probe.Message
		if msg == "" {
			msg = fmt.Sprintf("探测失败 (HTTP %d)", status)
		}
		return probe, "", errors.New(msg)
	}

	var stopTunnel *activeClientTunnel
	c.mu.Lock()
	c.probes[host] = probe
	probeCopy := probe
	c.lastProbe = &probeCopy
	c.lastAuthURL = ""

	if !probe.IsTCP {
		// If an active route is no longer 4-layer TCP, stop it immediately.
		if running, ok := c.active[host]; ok {
			stopTunnel = running
			delete(c.active, host)
		}
	}
	c.mu.Unlock()

	if stopTunnel != nil {
		stopTunnel.cancel()
		_ = stopTunnel.listener.Close()
	}
	return probe, "", nil
}

func listenLocalTunnelPort(requestedPort, suggestedPort int) (net.Listener, int, error) {
	if requestedPort < 0 || requestedPort > 65535 {
		return nil, 0, errors.New("本地监听端口必须在 1–65535 之间")
	}
	if requestedPort > 0 {
		addr := fmt.Sprintf("127.0.0.1:%d", requestedPort)
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return nil, 0, fmt.Errorf("本地端口 %s 已被占用，请更换端口或留空自动分配", addr)
		}
		return ln, requestedPort, nil
	}
	base := suggestedPort
	if base < 1 || base > 65535 {
		base = 13389
	}
	for offset := 0; offset <= 20; offset++ {
		port := base + offset
		if port > 65535 {
			break
		}
		if ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
			return ln, port, nil
		}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, 0, fmt.Errorf("无法分配本地空闲端口：%v", err)
	}
	tcpAddr, _ := ln.Addr().(*net.TCPAddr)
	actualPort := 0
	if tcpAddr != nil {
		actualPort = tcpAddr.Port
	}
	return ln, actualPort, nil
}

func (c *clientUI) connectTunnel(ctx context.Context, rawHost string, requestedPort int) (tcpProbeResponse, string, error) {
	host, err := normalizeClientHost(rawHost)
	if err != nil {
		return tcpProbeResponse{}, "", err
	}

	probe, authURL, err := c.probeHost(ctx, host)
	if err != nil {
		return probe, "", err
	}
	if probe.AuthRequired {
		return probe, authURL, errors.New("登录状态已失效，请重新完成面板认证")
	}
	if !probe.IsTCP {
		msg := probe.Message
		if msg == "" {
			msg = "该域名不支持 TCP 客户端连接"
		}
		return probe, "", errors.New(msg)
	}
	if !probe.CanConnect {
		msg := probe.Message
		if msg == "" {
			msg = "目标设备暂不可连接"
		}
		return probe, "", errors.New(msg)
	}

	c.mu.Lock()
	if existing, ok := c.active[host]; ok {
		c.mu.Unlock()
		return probe, "", fmt.Errorf("隧道已在 %s 运行中", existing.listenAddr)
	}
	panelURL := probe.PanelURL
	sess, ok := c.sessions[panelURL]
	if !ok || sess.Token == "" {
		authStartURL := c.buildAuthStartURLLocked(host, panelURL, probe.AuthURL)
		c.mu.Unlock()
		return tcpProbeResponse{AuthRequired: true, Hostname: host, PanelURL: panelURL}, authStartURL, errors.New("请先完成面板认证")
	}
	token := sess.Token
	c.mu.Unlock()

	listener, localPort, err := listenLocalTunnelPort(requestedPort, probe.SuggestedPort)
	if err != nil {
		return probe, "", err
	}

	tunnelCtx, cancel := context.WithCancel(c.baseCtx)
	running := &activeClientTunnel{
		hostname:          host,
		panelURL:          panelURL,
		localPort:         localPort,
		listenAddr:        listener.Addr().String(),
		cancel:            cancel,
		listener:          listener,
		deviceName:        probe.DeviceName,
		connectedAt:       time.Now(),
		deviceConnectedAt: probe.DeviceConnectedAt,
	}

	c.mu.Lock()
	if _, already := c.active[host]; already {
		c.mu.Unlock()
		cancel()
		_ = listener.Close()
		return probe, "", errors.New("隧道已处于连接状态")
	}
	c.active[host] = running
	c.mu.Unlock()

	endpoint := (&url.URL{Scheme: c.wsScheme(), Host: host, Path: internal + "tcp"}).String()
	go c.serveActiveTunnel(tunnelCtx, running, endpoint, token)
	log.Printf("4-layer client connected: %s -> %s", running.listenAddr, host)
	return probe, "", nil
}

func (c *clientUI) serveActiveTunnel(ctx context.Context, running *activeClientTunnel, endpoint, token string) {
	defer func() {
		_ = running.listener.Close()
		c.mu.Lock()
		if c.active[running.hostname] == running {
			delete(c.active, running.hostname)
		}
		c.mu.Unlock()
	}()
	stopWatch := context.AfterFunc(ctx, func() { _ = running.listener.Close() })
	defer stopWatch()

	var wg sync.WaitGroup
	defer wg.Wait()

	wg.Add(1)
	go func() {
		defer wg.Done()
		c.monitorActiveTunnel(ctx, running, token)
	}()

	for {
		localConn, err := running.listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			running.setError(err.Error())
			return
		}
		if tc, ok := localConn.(*net.TCPConn); ok {
			_ = tc.SetKeepAlive(true)
			_ = tc.SetKeepAlivePeriod(30 * time.Second)
			_ = tc.SetNoDelay(true)
		}
		wg.Add(1)
		go func(conn net.Conn) {
			defer wg.Done()
			defer conn.Close()
			running.activeConns.Add(1)
			running.totalConns.Add(1)
			defer running.activeConns.Add(-1)

			dialCtx, dialCancel := context.WithTimeout(ctx, 15*time.Second)
			ws, res, err := websocket.Dial(dialCtx, endpoint, &websocket.DialOptions{
				HTTPClient: c.wsClient,
				HTTPHeader: http.Header{
					"Authorization": {"Bearer " + token},
					"User-Agent":    {"TunnelMX/" + appVersion},
				},
			})
			dialCancel()
			if err != nil {
				if res != nil && res.Body != nil {
					msg, _ := io.ReadAll(io.LimitReader(res.Body, 256))
					_ = res.Body.Close()
					text := strings.TrimSpace(string(msg))
					if text == "" {
						text = res.Status
					}
					if res.StatusCode == http.StatusUnauthorized {
						running.setError(text)
						c.invalidateSession(running.panelURL, token)
						running.cancel()
					} else if res.StatusCode == http.StatusServiceUnavailable || res.StatusCode == http.StatusBadGateway {
						running.markDegraded(text)
					} else {
						running.setError(text)
					}
					return
				}
				if ctx.Err() == nil {
					running.markDegraded(err.Error())
				}
				return
			}
			defer ws.CloseNow()
			ws.SetReadLimit(-1)
			running.markHealthy(0)

			connCtx, connCancel := context.WithCancel(ctx)
			defer connCancel()
			go keepaliveWSPing(connCtx, connCancel, ws, 25*time.Second)

			wsConn := websocket.NetConn(connCtx, ws, websocket.MessageBinary)
			bridgeBidirectional(connCtx, conn, wsConn)
		}(localConn)
	}
}

func (c *clientUI) monitorActiveTunnel(ctx context.Context, running *activeClientTunnel, token string) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		status, probe, err := c.doProbeRequest(reqCtx, running.hostname, token)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			running.markDegraded("隧道连接中断，正在重连...")
			continue
		}
		if status == http.StatusUnauthorized || probe.AuthRequired {
			c.invalidateSession(running.panelURL, token)
			running.cancel()
			return
		}
		if status == http.StatusTooManyRequests {
			continue
		}
		if status != http.StatusOK {
			running.markDegraded("服务端暂不可用，正在重连...")
			continue
		}
		c.mu.Lock()
		c.probes[running.hostname] = probe
		c.mu.Unlock()
		running.setDeviceName(probe.DeviceName)
		if !probe.IsTCP {
			running.cancel()
			return
		}
		if !probe.CanConnect {
			msg := probe.Message
			if msg == "" {
				msg = "目标设备暂不可用，等待恢复..."
			}
			running.markDegraded(msg)
			continue
		}
		running.markHealthy(probe.DeviceConnectedAt)
	}
}

func (c *clientUI) invalidateSession(panelURL, token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if cur, ok := c.sessions[panelURL]; ok && cur.Token == token {
		delete(c.sessions, panelURL)
		c.saveStateLocked()
	}
}

func (c *clientUI) disconnectTunnel(rawHost string) bool {
	host, err := normalizeClientHost(rawHost)
	if err != nil {
		return false
	}
	c.mu.Lock()
	running, ok := c.active[host]
	if ok {
		delete(c.active, host)
	}
	c.mu.Unlock()
	if !ok {
		return false
	}
	running.cancel()
	_ = running.listener.Close()
	log.Printf("4-layer client disconnected: %s", host)
	return true
}

func (c *clientUI) disconnectAll() {
	c.mu.Lock()
	list := make([]*activeClientTunnel, 0, len(c.active))
	for host, running := range c.active {
		list = append(list, running)
		delete(c.active, host)
	}
	c.mu.Unlock()
	for _, running := range list {
		running.cancel()
		_ = running.listener.Close()
	}
}

func (c *clientUI) logoutPanel(ctx context.Context, panelURL string) {
	c.mu.Lock()
	sess, hasSess := c.sessions[panelURL]
	delete(c.sessions, panelURL)
	var toStop []*activeClientTunnel
	for host, running := range c.active {
		if running.panelURL == panelURL || panelURL == "" {
			toStop = append(toStop, running)
			delete(c.active, host)
		}
	}
	if panelURL == "" {
		clear(c.sessions)
	}
	c.saveStateLocked()
	c.mu.Unlock()

	for _, running := range toStop {
		running.cancel()
		_ = running.listener.Close()
	}
	if hasSess && sess.Token != "" && panelURL != "" {
		reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, strings.TrimRight(panelURL, "/")+internal+"client-logout", nil)
		if err == nil {
			req.Header.Set("Authorization", "Bearer "+sess.Token)
			if res, err := c.httpClient.Do(req); err == nil {
				_ = res.Body.Close()
			}
		}
	}
}

func (c *clientUI) exchangeCode(ctx context.Context, panelURL, code string) (clientPanelSession, error) {
	payload, _ := json.Marshal(map[string]string{"code": code})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(panelURL, "/")+internal+"client-exchange", bytes.NewReader(payload))
	if err != nil {
		return clientPanelSession{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "TunnelMX/"+appVersion)
	res, err := c.httpClient.Do(req)
	if err != nil {
		return clientPanelSession{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 16<<10))
	if err != nil {
		return clientPanelSession{}, err
	}
	if res.StatusCode != http.StatusOK {
		return clientPanelSession{}, fmt.Errorf("授权交换失败 (%s): %s", res.Status, strings.TrimSpace(string(body)))
	}
	var resp struct {
		Token     string `json:"token"`
		Actor     string `json:"actor"`
		PanelURL  string `json:"panel_url"`
		ExpiresAt string `json:"expires_at"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || resp.Token == "" {
		return clientPanelSession{}, errors.New("服务端返回的会话数据无效")
	}
	exp, err := time.Parse(time.RFC3339, resp.ExpiresAt)
	if err != nil {
		exp = time.Now().Add(loginLifetime)
	}
	pURL := resp.PanelURL
	if pURL == "" {
		pURL = panelURL
	}
	return clientPanelSession{
		PanelURL:  pURL,
		Token:     resp.Token,
		Actor:     resp.Actor,
		ExpiresAt: exp,
	}, nil
}

type clientSessionView struct {
	PanelURL  string `json:"panel_url"`
	Actor     string `json:"actor"`
	ExpiresAt string `json:"expires_at"`
}

type clientEntryView struct {
	Hostname       string `json:"hostname"`
	PanelURL       string `json:"panel_url,omitempty"`
	DeviceName     string `json:"device_name,omitempty"`
	LocalPort      int    `json:"local_port"`
	ListenAddr     string `json:"listen_addr,omitempty"`
	Connected      bool   `json:"connected"`
	ConnectedAt    int64  `json:"connected_at,omitempty"`
	Degraded       bool   `json:"degraded,omitempty"`
	ReconnectCount int    `json:"reconnect_count,omitempty"`
	ActiveConns    int64  `json:"active_conns"`
	TotalConns     int64  `json:"total_conns"`
	LastError      string `json:"last_error,omitempty"`
	Probed         bool   `json:"probed"`
	IsTCP          bool   `json:"is_tcp"`
	CanConnect     bool   `json:"can_connect"`
	Layer          string `json:"layer,omitempty"`
	DeviceOnline   bool   `json:"device_online"`
	DevicePaused   bool   `json:"device_paused"`
	StatusMessage  string `json:"status_message,omitempty"`
}

type clientStateSnapshot struct {
	Version     string              `json:"version"`
	ListenAddr  string              `json:"listen_addr"`
	Sessions    []clientSessionView `json:"sessions"`
	Entries     []clientEntryView   `json:"entries"`
	LastProbe   *tcpProbeResponse   `json:"last_probe,omitempty"`
	LastAuthURL string              `json:"last_auth_url,omitempty"`
}

func (c *clientUI) snapshot() clientStateSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()

	now := time.Now()
	sessions := make([]clientSessionView, 0, len(c.sessions))
	for _, sess := range c.sessions {
		if sess.Token == "" || (!sess.ExpiresAt.IsZero() && !now.Before(sess.ExpiresAt)) {
			continue
		}
		actor := sess.Actor
		if actor == "" {
			actor = "访客"
		}
		sessions = append(sessions, clientSessionView{
			PanelURL:  sess.PanelURL,
			Actor:     actor,
			ExpiresAt: sess.ExpiresAt.Local().Format("2006-01-02 15:04"),
		})
	}
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].PanelURL < sessions[j].PanelURL
	})

	entries := make([]clientEntryView, 0, len(c.active))
	for host, running := range c.active {
		deviceName, connectedAt, degraded, reconnectCount, lastErr := running.statusSnapshot()
		item := clientEntryView{
			Hostname:       host,
			PanelURL:       running.panelURL,
			DeviceName:     deviceName,
			LocalPort:      running.localPort,
			ListenAddr:     running.listenAddr,
			Connected:      true,
			ConnectedAt:    connectedAt.UnixMilli(),
			Degraded:       degraded,
			ReconnectCount: reconnectCount,
			ActiveConns:    running.activeConns.Load(),
			TotalConns:     running.totalConns.Load(),
			LastError:      lastErr,
			IsTCP:          true,
		}
		if probe, ok := c.probes[host]; ok {
			item.Probed = true
			item.CanConnect = probe.CanConnect
			item.Layer = probe.Layer
			item.DeviceOnline = probe.DeviceOnline
			item.DevicePaused = probe.DevicePaused
			item.StatusMessage = probe.Message
			if probe.DeviceName != "" {
				item.DeviceName = probe.DeviceName
			}
			if probe.PanelURL != "" {
				item.PanelURL = probe.PanelURL
			}
		}
		entries = append(entries, item)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Hostname < entries[j].Hostname
	})

	var lp *tcpProbeResponse
	if c.lastProbe != nil {
		cp := *c.lastProbe
		lp = &cp
	}
	return clientStateSnapshot{
		Version:     appVersion,
		ListenAddr:  c.listenAddr,
		Sessions:    sessions,
		Entries:     entries,
		LastProbe:   lp,
		LastAuthURL: c.lastAuthURL,
	}
}

func (c *clientUI) validLoopbackHost(r *http.Request) bool {
	reqHost, reqPort, err := net.SplitHostPort(r.Host)
	if err != nil {
		return false
	}
	_, bindPort, err := net.SplitHostPort(c.listenAddr)
	if err != nil || reqPort != bindPort {
		return false
	}
	if strings.EqualFold(reqHost, "localhost") {
		return true
	}
	ip, err := netip.ParseAddr(reqHost)
	return err == nil && ip.IsLoopback()
}

func (c *clientUI) checkCSRF(r *http.Request) bool {
	tok := r.Header.Get("X-TunnelMX-CSRF")
	return subtle.ConstantTimeCompare([]byte(tok), []byte(c.csrfToken)) == 1
}

func (c *clientUI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !c.validLoopbackHost(r) {
		http.Error(w, "invalid host", http.StatusForbidden)
		return
	}
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	switch r.URL.Path {
	case "/app.css":
		serveAppStyle(w, r)
		return
	case "/icon.png", "/favicon.ico":
		serveAppIcon(w, r)
		return
	case "/client.js":
		serveClientUIScript(w, r)
		return
	case "/":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = clientUITemplate.Execute(w, map[string]string{
			"CSRF":       c.csrfToken,
			"Version":    appVersion,
			"StyleURL":   "/app.css?v=" + appStyleVersion,
			"IconURL":    "/icon.png?v=" + appIconVersion,
			"ScriptURL":  "/client.js?v=" + clientUIScriptVersion,
			"ListenAddr": c.listenAddr,
		})
		return
	case "/api/auth/callback":
		c.handleAuthCallback(w, r)
		return
	case "/api/state":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, http.StatusOK, c.snapshot())
		return
	case "/api/probe":
		c.handleAPIProbe(w, r)
		return
	case "/api/tunnels/connect":
		c.handleAPIConnect(w, r)
		return
	case "/api/tunnels/disconnect":
		c.handleAPIDisconnect(w, r)
		return
	case "/api/logout":
		c.handleAPILogout(w, r)
		return
	default:
		http.NotFound(w, r)
	}
}

func (c *clientUI) handleAuthCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	stateVal := strings.TrimSpace(r.URL.Query().Get("state"))
	panelRaw := strings.TrimSpace(r.URL.Query().Get("panel"))
	if !validHex(code, 64) || !validHex(stateVal, 64) {
		http.Error(w, "认证回调参数无效", http.StatusBadRequest)
		return
	}

	c.mu.Lock()
	pending, ok := c.pendingAuths[stateVal]
	if ok {
		delete(c.pendingAuths, stateVal)
	}
	c.mu.Unlock()
	if !ok || !time.Now().Before(pending.Expires) {
		http.Error(w, "认证状态已过期，请返回客户端重试", http.StatusForbidden)
		return
	}

	panelURL := pending.PanelURL
	if panelURL == "" {
		panelURL = panelRaw
	}
	if panelURL == "" {
		http.Error(w, "缺少面板地址", http.StatusBadRequest)
		return
	}

	sess, err := c.exchangeCode(r.Context(), panelURL, code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	c.mu.Lock()
	c.sessions[sess.PanelURL] = sess
	c.lastAuthURL = ""
	c.saveStateLocked()
	c.mu.Unlock()

	if pending.Host != "" {
		_, _, _ = c.probeHost(r.Context(), pending.Host)
		http.Redirect(w, r, "/?probed="+url.QueryEscape(pending.Host), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (c *clientUI) handleAPIProbe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !c.checkCSRF(r) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var req struct {
		Host string `json:"host"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	probe, authURL, err := c.probeHost(r.Context(), req.Host)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "state": c.snapshot()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"probe":    probe,
		"auth_url": authURL,
		"state":    c.snapshot(),
	})
}

func (c *clientUI) handleAPIConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !c.checkCSRF(r) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var req struct {
		Host      string `json:"host"`
		LocalPort int    `json:"local_port"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	probe, authURL, err := c.connectTunnel(r.Context(), req.Host, req.LocalPort)
	if err != nil {
		status := http.StatusBadRequest
		if probe.AuthRequired {
			status = http.StatusUnauthorized
		}
		writeJSON(w, status, map[string]any{
			"error":    err.Error(),
			"probe":    probe,
			"auth_url": authURL,
			"state":    c.snapshot(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"probe": probe,
		"state": c.snapshot(),
	})
}

func (c *clientUI) handleAPIDisconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !c.checkCSRF(r) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var req struct {
		Host string `json:"host"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	c.disconnectTunnel(req.Host)
	writeJSON(w, http.StatusOK, map[string]any{"state": c.snapshot()})
}

func (c *clientUI) handleAPILogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !c.checkCSRF(r) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var req struct {
		PanelURL string `json:"panel_url"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	c.logoutPanel(r.Context(), strings.TrimSpace(req.PanelURL))
	writeJSON(w, http.StatusOK, map[string]any{"state": c.snapshot()})
}

func openBrowser(targetURL string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", targetURL)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL)
	default:
		cmd = exec.Command("xdg-open", targetURL)
	}
	_ = cmd.Start()
}

func runClientUI(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("client", flag.ContinueOnError)
	listen := flags.String("listen", defaultClientUIAddr, "local loopback Web UI listen address")
	statePath := flags.String("state", "tcp-client.json", "local 4-layer client state file")
	noOpen := flags.Bool("no-open", false, "do not automatically open browser")
	if err := flags.Parse(args); err != nil {
		return err
	}

	explicitListen := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "listen" {
			explicitListen = true
		}
	})

	addr := strings.TrimSpace(*listen)
	host, _, err := net.SplitHostPort(addr)
	ip := net.ParseIP(host)
	if err != nil || ip == nil || !ip.IsLoopback() {
		return errors.New("-listen must be a loopback address (for example 127.0.0.1:17890)")
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil && !explicitListen {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		return err
	}
	defer ln.Close()

	boundAddr := ln.Addr().String()
	ui := newClientUI(ctx, strings.TrimSpace(*statePath), boundAddr, nil, nil)
	defer ui.disconnectAll()

	server := &http.Server{
		Handler:           ui,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}

	go func() {
		<-ctx.Done()
		ui.disconnectAll()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	uiURL := "http://" + boundAddr + "/"
	log.Printf("TunnelMX 4-layer client UI running at %s (visitor-only mode)", uiURL)
	if !*noOpen {
		go openBrowser(uiURL)
	}

	err = server.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

var clientUITemplate = template.Must(template.New("client-ui").Parse(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="csrf" content="{{.CSRF}}">
<link rel="icon" type="image/png" href="{{.IconURL}}">
<title>TunnelMX</title>
<link rel="stylesheet" href="{{.StyleURL}}">
<style>
  .c-center-card{
    width:min(100%,420px);
  }
  .c-brand{
    margin-bottom:22px;
  }
  .c-head-row{
    display:flex;
    align-items:center;
    justify-content:space-between;
    gap:10px;
  }
  .c-reprobe{
    font-size:12px;
    font-weight:600;
    color:var(--accent);
    border:0;
    background:transparent;
    padding:2px 4px;
  }
  .c-reprobe:hover{text-decoration:underline;text-underline-offset:3px}

  .c-port-compound{
    display:flex;
    align-items:stretch;
    height:42px;
    border:1px solid var(--border-strong);
    border-radius:var(--radius-sm);
    background:var(--surface);
    box-shadow:var(--shadow-sm);
    overflow:hidden;
    transition:border-color .14s ease,box-shadow .14s ease;
  }
  .c-port-compound:focus-within{border-color:var(--accent);box-shadow:var(--ring)}
  .c-port-prefix{
    display:inline-flex;
    align-items:center;
    padding:0 11px;
    background:var(--surface-2);
    border-right:1px solid var(--border);
    font-family:var(--mono);
    font-size:13px;
    color:var(--muted);
    user-select:none;
  }
  .c-port-compound input{
    flex:1 1 0;
    width:auto;
    min-width:0;
    height:40px;
    border:0;
    border-radius:0;
    box-shadow:none;
    background:transparent;
    font-family:var(--mono);
    font-size:14px;
    font-weight:600;
  }
  .c-port-compound input:focus{box-shadow:none}

  .c-live-card{
    display:flex;
    align-items:center;
    justify-content:space-between;
    gap:12px;
    padding:13px 14px;
    border-radius:12px;
    background:var(--green-bg);
    border:1px solid var(--green-border);
  }
  .c-live-card.is-degraded{
    background:var(--amber-bg);
    border-color:var(--amber-border);
  }
  .c-live-info{display:grid;gap:3px;min-width:0}
  .c-live-meta{display:flex;align-items:center;gap:7px;font-size:12px;font-weight:600;color:var(--green)}
  .c-live-card.is-degraded .c-live-meta{color:var(--amber)}
  .c-live-meta::before{
    content:"";
    width:7px;
    height:7px;
    border-radius:50%;
    background:var(--green-dot);
    animation:pulse-ring 2.2s infinite;
  }
  .c-live-card.is-degraded .c-live-meta::before{
    background:var(--amber);
    animation:none;
  }
  .c-live-addr{
    font-family:var(--mono);
    font-size:15px;
    font-weight:700;
    color:var(--ink);
    overflow:hidden;
    text-overflow:ellipsis;
    white-space:nowrap;
  }
  .c-live-duration{
    font-family:var(--mono);
    font-size:12px;
    color:var(--muted);
    font-variant-numeric:tabular-nums;
  }

  .c-notice{
    display:flex;
    align-items:center;
    gap:9px;
    padding:10px 12px;
    border-radius:11px;
    font-size:13px;
    line-height:1.45;
    border:1px solid var(--border);
    background:var(--surface-2);
    color:var(--ink-2);
  }
  .c-notice.ok{background:var(--green-bg);border-color:var(--green-border);color:var(--green)}
  .c-notice.warn{background:var(--amber-bg);border-color:var(--amber-border);color:var(--amber)}
  .c-notice.err{background:var(--red-bg);border-color:var(--red-border);color:var(--red)}
  .c-notice-dot{width:7px;height:7px;border-radius:50%;background:currentColor;flex:none}

  .c-btn-danger{
    background:linear-gradient(180deg,#ef4444,#dc2626);
    border-color:#b91c1c;
    color:#fff;
    box-shadow:0 1px 2px rgba(15,23,42,.18),inset 0 1px 0 rgba(255,255,255,.18);
  }
  .c-btn-danger:hover{background:linear-gradient(180deg,#f87171,#dc2626)}

  .c-foot-sess{
    margin-top:16px;
    padding-top:12px;
    border-top:1px solid var(--border);
    display:flex;
    align-items:center;
    justify-content:space-between;
    gap:8px;
    flex-wrap:wrap;
    font-size:12px;
    color:var(--muted);
  }
  .c-foot-sess-left{display:flex;align-items:center;gap:6px;min-width:0}
  .c-foot-sess-left code{font-size:11.5px;color:var(--ink-2)}
  .c-foot-logout{
    border:0;background:transparent;color:var(--red);font-size:12px;font-weight:600;padding:2px 4px;
  }
  .c-foot-logout:hover{text-decoration:underline;text-underline-offset:3px}

  .c-active-sec{
    margin-top:16px;
    padding-top:14px;
    border-top:1px solid var(--border);
    display:grid;
    gap:8px;
  }
  .c-active-head{
    display:flex;
    align-items:center;
    justify-content:space-between;
    font-size:12px;
    font-weight:600;
    color:var(--muted);
  }
  .c-active-row{
    display:flex;
    align-items:center;
    justify-content:space-between;
    gap:8px;
    padding:9px 11px;
    border-radius:10px;
    border:1px solid var(--border);
    background:var(--surface-2);
  }
  .c-active-row.is-current{
    border-color:var(--accent);
    background:var(--accent-soft);
  }
  .c-active-main{
    display:grid;
    gap:2px;
    min-width:0;
    cursor:pointer;
  }
  .c-active-host{
    display:flex;
    align-items:center;
    gap:6px;
    font-family:var(--mono);
    font-size:12.5px;
    font-weight:600;
    color:var(--ink);
    overflow:hidden;
    text-overflow:ellipsis;
    white-space:nowrap;
  }
  .c-active-dot{width:6px;height:6px;border-radius:50%;background:var(--green-dot);flex:none}
  .c-active-row.is-degraded .c-active-dot{background:var(--amber)}
  .c-active-sub{
    font-family:var(--mono);
    font-size:11.5px;
    color:var(--muted);
    font-variant-numeric:tabular-nums;
  }
  .c-active-acts{display:flex;align-items:center;gap:6px;flex:none}
  .c-mini-btn{
    height:26px;padding:0 9px;border-radius:7px;border:1px solid var(--border-strong);
    background:var(--surface);color:var(--ink-2);font-size:11.5px;font-weight:600;cursor:pointer;
  }
  .c-mini-btn:hover{background:var(--surface-hover);color:var(--ink)}
  .c-mini-btn.danger{color:var(--red);border-color:var(--red-border)}
  .c-mini-btn.danger:hover{background:var(--red-bg)}

  *{scrollbar-width:thin;scrollbar-color:var(--border-strong) transparent}
  *::-webkit-scrollbar{width:6px;height:6px}
  *::-webkit-scrollbar-track{background:transparent}
  *::-webkit-scrollbar-thumb{background:var(--border-strong);border-radius:99px}
  *::-webkit-scrollbar-corner{background:transparent}
</style>
</head>
<body class="auth-body">
<div class="auth-form c-center-card">
  <div class="brand c-brand">
    <span class="logo"><img src="{{.IconURL}}" alt="" width="38" height="38"></span>
    <span class="brand-text"><strong>TunnelMX</strong></span>
  </div>
  <div class="c-head-row">
    <h1 class="guest-host" id="card-title">连接内网隧道</h1>
    <button type="button" class="c-reprobe" id="reprobe-btn" hidden>重新检测</button>
    <button type="button" class="c-reprobe" id="add-conn-btn" hidden>+ 连接其他</button>
  </div>

  <form class="form-list" id="portal-form">
    <label class="field">
      <span class="label">映射域名</span>
      <input id="probe-host" type="text" placeholder="输入映射域名" autocomplete="off" spellcheck="false" autofocus required>
    </label>

    <label class="field" id="port-field" hidden>
      <span class="label">本机监听端口（留空自动分配）</span>
      <span class="c-port-compound">
        <span class="c-port-prefix">127.0.0.1:</span>
        <input id="local-port" type="number" min="1" max="65535" inputmode="numeric" placeholder="自动">
      </span>
    </label>

    <div class="c-live-card" id="live-card" hidden></div>
    <div class="c-notice" id="notice-box" hidden></div>

    <div id="action-slot">
      <button type="submit" class="btn primary block">检测</button>
    </div>
  </form>

  <div class="c-active-sec" id="active-list" hidden></div>
  <div class="c-foot-sess" id="sessions-foot" hidden></div>
</div>

<script src="{{.ScriptURL}}" defer></script>
</body>
</html>`))

var (
	clientUIScriptVersion = digest(clientUIScript)[:12]
	clientUIScriptBytes   = []byte(clientUIScript)
	clientUIScriptGzip    = gzipBytes(clientUIScriptBytes)
)

func serveClientUIScript(w http.ResponseWriter, r *http.Request) {
	serveStaticAsset(w, r, "text/javascript; charset=utf-8", clientUIScriptVersion, clientUIScriptBytes, clientUIScriptGzip)
}

const clientUIScript = `
(() => {
  const csrf = document.querySelector('meta[name="csrf"]')?.content || "";
  const form = document.getElementById("portal-form");
  const cardTitle = document.getElementById("card-title");
  const reprobeBtn = document.getElementById("reprobe-btn");
  const addConnBtn = document.getElementById("add-conn-btn");
  const hostInput = document.getElementById("probe-host");
  const portField = document.getElementById("port-field");
  const portInput = document.getElementById("local-port");
  const liveCard = document.getElementById("live-card");
  const noticeBox = document.getElementById("notice-box");
  const actionSlot = document.getElementById("action-slot");
  const activeList = document.getElementById("active-list");
  const sessionsFoot = document.getElementById("sessions-foot");

  let appState = null;
  let currentProbe = null;
  let currentAuthURL = "";
  let customError = "";
  let busy = false;
  let pollTimer = null;
  let tickTimer = null;
  let copiedAddr = "";
  let copiedUntil = 0;

  function formatDuration(connectedAtMs) {
    if (!connectedAtMs) return "00:00:00";
    const totalSec = Math.max(0, Math.floor((Date.now() - connectedAtMs) / 1000));
    const days = Math.floor(totalSec / 86400);
    const hours = Math.floor((totalSec % 86400) / 3600);
    const mins = Math.floor((totalSec % 3600) / 60);
    const secs = totalSec % 60;
    const pad = n => String(n).padStart(2, "0");
    const hms = pad(hours) + ":" + pad(mins) + ":" + pad(secs);
    return days > 0 ? days + "天 " + hms : hms;
  }

  function formatDurationLine(entry) {
    if (entry.degraded) return "连接已中断，等待恢复...";
    const base = "已连接 " + formatDuration(entry.connected_at);
    return entry.reconnect_count > 0 ? base + " · 已重连 " + entry.reconnect_count + " 次" : base;
  }

  function updateLiveDuration() {
    for (const durEl of document.querySelectorAll("[data-connected-at]")) {
      const ts = Number(durEl.dataset.connectedAt || "0");
      const rc = Number(durEl.dataset.reconnectCount || "0");
      const prefix = durEl.dataset.prefix || "";
      const base = prefix + (prefix ? " · " : "已连接 ") + formatDuration(ts);
      durEl.textContent = rc > 0 ? base + " · 已重连 " + rc + " 次" : base;
    }
  }

  function normHost(raw) {
    return (raw || "").trim().toLowerCase().replace(/^https?:\/\//, "").replace(/^wss?:\/\//, "").replace(/\/+$/, "");
  }

  function el(tag, props = {}, ...children) {
    const node = document.createElement(tag);
    for (const [k, v] of Object.entries(props)) {
      if (v === undefined || v === null || v === false) continue;
      if (k === "className") node.className = v;
      else if (k === "textContent") node.textContent = v;
      else if (k.startsWith("on") && typeof v === "function") node.addEventListener(k.slice(2).toLowerCase(), v);
      else node.setAttribute(k, v === true ? "" : String(v));
    }
    for (const child of children) {
      if (child !== undefined && child !== null && child !== false) node.append(child);
    }
    return node;
  }

  async function api(path, body) {
    const opts = body === undefined
      ? { method: "GET", headers: { "Accept": "application/json" } }
      : {
          method: "POST",
          headers: {
            "Accept": "application/json",
            "Content-Type": "application/json",
            "X-TunnelMX-CSRF": csrf,
          },
          body: JSON.stringify(body),
        };
    const res = await fetch(path, opts);
    const data = await res.json().catch(() => ({}));
    return { ok: res.ok, status: res.status, data };
  }

  function findEntry(host) {
    if (!appState?.entries || !host) return null;
    return appState.entries.find(e => e.hostname === host) || null;
  }

  function setNotice(kind, text) {
    noticeBox.hidden = false;
    noticeBox.className = "c-notice " + kind;
    noticeBox.replaceChildren(
      el("span", { className: "c-notice-dot" }),
      el("span", { textContent: text })
    );
  }

  function renderSessions() {
    const sessions = appState?.sessions || [];
    sessionsFoot.hidden = sessions.length === 0;
    sessionsFoot.replaceChildren();
    if (!sessions.length) return;
    const s = sessions[0];
    let hostLabel = s.panel_url;
    try { hostLabel = new URL(s.panel_url).host; } catch {}
    sessionsFoot.append(
      el("div", { className: "c-foot-sess-left" },
        el("span", { textContent: (s.actor || "访客") + " ·" }),
        el("code", { textContent: hostLabel })
      ),
      el("button", {
        type: "button",
        className: "c-foot-logout",
        textContent: "退出登录",
        onClick: async () => {
          const { data } = await api("/api/logout", { panel_url: s.panel_url });
          currentProbe = null;
          currentAuthURL = "";
          customError = "";
          if (data.state) appState = data.state;
          render();
        },
      })
    );
  }

  function renderActiveList(currentHost) {
    const entries = (appState?.entries || []).filter(e => e.connected);
    const showList = entries.length > 1 || (entries.length === 1 && entries[0].hostname !== currentHost);
    activeList.hidden = !showList;
    activeList.replaceChildren();
    if (!showList) return;
    activeList.append(el("div", { className: "c-active-head" },
      el("span", { textContent: "当前活跃连接（" + entries.length + "）" })
    ));
    for (const item of entries) {
      const addr = item.listen_addr || ("127.0.0.1:" + item.local_port);
      const isCurrent = item.hostname === currentHost;
      const isCopied = copiedAddr === addr && Date.now() < copiedUntil;
      const subProps = {
        className: "c-active-sub",
        textContent: item.degraded
          ? (addr + " · 重连中")
          : (addr + " · " + formatDuration(item.connected_at)),
      };
      if (!item.degraded && item.connected_at) {
        subProps["data-connected-at"] = String(item.connected_at);
        subProps["data-reconnect-count"] = String(item.reconnect_count || 0);
        subProps["data-prefix"] = addr;
      }
      activeList.append(el("div", { className: "c-active-row" + (isCurrent ? " is-current" : "") + (item.degraded ? " is-degraded" : "") },
        el("div", {
          className: "c-active-main",
          onClick: () => {
            hostInput.value = item.hostname;
            customError = "";
            currentAuthURL = "";
            render();
          },
        },
          el("div", { className: "c-active-host" },
            el("span", { className: "c-active-dot" }),
            el("span", { textContent: item.hostname })
          ),
          el("div", subProps)
        ),
        el("div", { className: "c-active-acts" },
          el("button", {
            type: "button",
            className: "c-mini-btn",
            textContent: isCopied ? "已复制" : "复制",
            onClick: async e => {
              const btn = e.currentTarget;
              try {
                await navigator.clipboard.writeText(addr);
                copiedAddr = addr;
                copiedUntil = Date.now() + 1200;
                btn.textContent = "已复制";
                setTimeout(() => { if (Date.now() >= copiedUntil) btn.textContent = "复制"; }, 1250);
              } catch {
                window.prompt("本机连接地址", addr);
              }
            },
          }),
          el("button", {
            type: "button",
            className: "c-mini-btn danger",
            disabled: busy,
            textContent: "断开",
            onClick: () => doDisconnect(item.hostname),
          })
        )
      ));
    }
  }

  function render() {
    renderSessions();

    const host = normHost(hostInput.value);
    const entry = findEntry(host);
    const probe = currentProbe && currentProbe.hostname === host ? currentProbe : null;
    renderActiveList(host);

    reprobeBtn.hidden = true;
    addConnBtn.hidden = true;
    portField.hidden = true;
    liveCard.hidden = true;
    noticeBox.hidden = true;
    actionSlot.replaceChildren();

    if (entry?.connected) {
      addConnBtn.hidden = false;
      const addr = entry.listen_addr || ("127.0.0.1:" + entry.local_port);
      cardTitle.textContent = entry.hostname;
      liveCard.hidden = false;
      liveCard.className = "c-live-card" + (entry.degraded ? " is-degraded" : "");
      const stateText = entry.degraded ? "重连中" : ("活跃连接 " + (entry.active_conns || 0));
      const metaText = (entry.device_name ? entry.device_name + " · " : "") + stateText;
      const durProps = {
        className: "c-live-duration",
        textContent: formatDurationLine(entry),
      };
      if (!entry.degraded && entry.connected_at) {
        durProps["data-connected-at"] = String(entry.connected_at);
        durProps["data-reconnect-count"] = String(entry.reconnect_count || 0);
      }
      const isCopied = copiedAddr === addr && Date.now() < copiedUntil;
      liveCard.replaceChildren(
        el("div", { className: "c-live-info" },
          el("span", { className: "c-live-meta", textContent: metaText }),
          el("span", { className: "c-live-addr", textContent: addr }),
          el("span", durProps)
        ),
        el("button", {
          type: "button",
          className: "btn secondary sm",
          textContent: isCopied ? "已复制" : "复制",
          onClick: async e => {
            const btn = e.currentTarget;
            try {
              await navigator.clipboard.writeText(addr);
              copiedAddr = addr;
              copiedUntil = Date.now() + 1200;
              btn.textContent = "已复制";
              setTimeout(() => {
                if (Date.now() >= copiedUntil) btn.textContent = "复制";
              }, 1250);
            } catch {
              window.prompt("本机连接地址", addr);
            }
          },
        })
      );
      if (entry.last_error) setNotice(entry.degraded ? "warn" : "err", entry.last_error);
      actionSlot.append(el("button", {
        type: "button",
        className: "btn c-btn-danger block",
        disabled: busy,
        textContent: busy ? "正在断开..." : "断开连接",
        onClick: () => doDisconnect(entry.hostname),
      }));
      schedulePoll();
      return;
    }

    if (customError) {
      cardTitle.textContent = host || "连接内网隧道";
      setNotice("err", customError);
      actionSlot.append(el("button", { type: "submit", className: "btn primary block", disabled: busy, textContent: busy ? "检测中..." : "检测" }));
      schedulePoll();
      return;
    }

    if (probe?.auth_required && currentAuthURL) {
      cardTitle.textContent = probe.hostname || host || "连接内网隧道";
      setNotice("warn", probe.message || "请先通过面板完成身份验证");
      actionSlot.append(el("a", {
        className: "btn primary block",
        href: currentAuthURL,
        textContent: "前往面板登录",
      }));
      schedulePoll();
      return;
    }

    if (probe && probe.is_tcp) {
      reprobeBtn.hidden = false;
      portField.hidden = false;
      const suggested = probe.suggested_port || 13389;
      portInput.placeholder = "留空自动（建议 " + suggested + "）";
      if (portInput.dataset.forHost !== host) {
        portInput.value = "";
        portInput.dataset.forHost = host;
      }
      cardTitle.textContent = host;
      const prefix = probe.device_name ? probe.device_name + " · " : "";
      setNotice(probe.can_connect ? "ok" : "warn", prefix + (probe.message || "TCP 隧道就绪"));
      actionSlot.append(el("button", {
        type: "button",
        className: "btn primary block",
        disabled: busy || !probe.can_connect,
        textContent: busy ? "正在连接..." : "建立连接",
        onClick: () => doConnect(host, parseInt(portInput.value, 10) || 0),
      }));
      schedulePoll();
      return;
    }

    if (probe && !probe.is_tcp) {
      cardTitle.textContent = host;
      setNotice("warn", probe.message || "该域名不支持 TCP 客户端连接");
      actionSlot.append(el("button", { type: "submit", className: "btn primary block", disabled: busy, textContent: busy ? "检测中..." : "检测" }));
      schedulePoll();
      return;
    }

    cardTitle.textContent = "连接内网隧道";
    actionSlot.append(el("button", { type: "submit", className: "btn primary block", disabled: busy, textContent: busy ? "检测中..." : "检测" }));
    schedulePoll();
  }

  function schedulePoll() {
    clearTimeout(pollTimer);
    clearInterval(tickTimer);
    const hasActive = (appState?.entries || []).some(e => e.connected);
    if (!document.hidden && hasActive) {
      tickTimer = setInterval(updateLiveDuration, 1000);
      pollTimer = setTimeout(async () => {
        const { ok, data } = await api("/api/state");
        if (ok) {
          appState = data;
          render();
        }
      }, 2500);
    }
  }

  async function doProbe(rawHost) {
    const host = normHost(rawHost);
    if (!host || busy) return;
    busy = true;
    customError = "";
    currentAuthURL = "";
    render();
    try {
      const { ok, data } = await api("/api/probe", { host });
      if (data.state) appState = data.state;
      if (!ok) {
        currentProbe = null;
        customError = data.error || "检测失败";
        return;
      }
      currentProbe = data.probe || null;
      currentAuthURL = data.auth_url || "";
      if (currentProbe?.hostname) hostInput.value = currentProbe.hostname;
    } finally {
      busy = false;
      render();
    }
  }

  async function doConnect(host, localPort) {
    if (!host || busy) return;
    busy = true;
    customError = "";
    render();
    try {
      const { ok, data } = await api("/api/tunnels/connect", { host, local_port: localPort });
      if (data.state) appState = data.state;
      if (!ok) {
        if (data.probe?.auth_required) {
          currentProbe = data.probe;
          currentAuthURL = data.auth_url || "";
        } else {
          customError = data.error || "连接失败";
        }
        return;
      }
      currentProbe = data.probe || currentProbe;
    } finally {
      busy = false;
      render();
    }
  }

  async function doDisconnect(host) {
    if (!host || busy) return;
    busy = true;
    customError = "";
    render();
    try {
      const { data } = await api("/api/tunnels/disconnect", { host });
      if (data.state) appState = data.state;
    } finally {
      busy = false;
      render();
    }
  }

  form.addEventListener("submit", e => {
    e.preventDefault();
    const host = normHost(hostInput.value);
    if (!host) return;
    const entry = findEntry(host);
    if (entry?.connected) {
      doDisconnect(host);
      return;
    }
    if (currentProbe?.hostname === host && currentProbe.is_tcp && currentProbe.can_connect) {
      doConnect(host, parseInt(portInput.value, 10) || 0);
      return;
    }
    doProbe(host);
  });

  hostInput.addEventListener("input", () => {
    customError = "";
    currentAuthURL = "";
    const host = normHost(hostInput.value);
    if (currentProbe && currentProbe.hostname !== host) {
      currentProbe = null;
    }
    render();
  });

  reprobeBtn.addEventListener("click", () => doProbe(hostInput.value));
  addConnBtn.addEventListener("click", () => {
    hostInput.value = "";
    portInput.value = "";
    portInput.dataset.forHost = "";
    currentProbe = null;
    currentAuthURL = "";
    customError = "";
    render();
    hostInput.focus();
  });

  document.addEventListener("visibilitychange", async () => {
    if (!document.hidden) {
      const { ok, data } = await api("/api/state");
      if (ok) {
        appState = data;
        render();
      }
    }
  });

  const params = new URLSearchParams(location.search);
  const probed = params.get("probed");
  if (probed) {
    hostInput.value = probed;
    history.replaceState(null, "", "/");
  }

  async function init() {
    const { ok, data } = await api("/api/state");
    if (!ok) return;
    appState = data;
    if (probed && data.last_probe) {
      currentProbe = data.last_probe;
      currentAuthURL = data.last_auth_url || "";
    } else if (!hostInput.value && (data.entries || []).length > 0) {
      hostInput.value = data.entries[0].hostname;
    }
    render();
  }
  init();
})();
`
