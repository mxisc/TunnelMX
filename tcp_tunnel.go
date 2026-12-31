package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type tcpProbeResponse struct {
	AuthRequired  bool   `json:"auth_required,omitempty"`
	Exists        bool   `json:"exists"`
	Hostname      string `json:"hostname,omitempty"`
	Layer         string `json:"layer,omitempty"`
	Scheme        string `json:"scheme,omitempty"`
	IsTCP         bool   `json:"is_tcp"`
	CanConnect    bool   `json:"can_connect"`
	SuggestedPort int    `json:"suggested_port,omitempty"`
	DeviceName        string `json:"device_name,omitempty"`
	DeviceOnline      bool   `json:"device_online"`
	DevicePaused      bool   `json:"device_paused"`
	DeviceConnectedAt int64  `json:"device_connected_at,omitempty"`
	PanelURL          string `json:"panel_url,omitempty"`
	AuthURL       string `json:"auth_url,omitempty"`
	Actor         string `json:"actor,omitempty"`
	Message       string `json:"message,omitempty"`
}

func suggestedLocalPort(targetHost string) int {
	_, portStr, err := net.SplitHostPort(targetHost)
	if err != nil {
		return 13389
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 || port > 65535 {
		return 13389
	}
	if port == 3389 {
		return 13389
	}
	if port < 1024 {
		return 10000 + port
	}
	return port
}

func validClientCallback(raw string) (*url.URL, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "http" || u.User != nil ||
		u.Path != "/api/auth/callback" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, false
	}
	host := u.Hostname()
	portStr := u.Port()
	if host == "" || portStr == "" {
		return nil, false
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.IsLoopback() || ip.Zone() != "" {
		return nil, false
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 || port > 65535 {
		return nil, false
	}
	return u, true
}

func redirectClientAuth(w http.ResponseWriter, r *http.Request, adminHost, callback, state, code string) {
	if code == "" {
		http.Error(w, "请稍后重试", http.StatusServiceUnavailable)
		return
	}
	cb, ok := validClientCallback(callback)
	if !ok {
		http.Error(w, "客户端回调地址无效", http.StatusBadRequest)
		return
	}
	panelOrigin := "https://" + hostWithPort(adminHost, r.Host)
	q := url.Values{
		"code":  {code},
		"state": {state},
		"panel": {panelOrigin},
	}
	cb.RawQuery = q.Encode()
	http.Redirect(w, r, cb.String(), http.StatusSeeOther)
}

func (a *app) clientAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rawCallback := strings.TrimSpace(r.URL.Query().Get("callback"))
	cbURL, ok := validClientCallback(rawCallback)
	stateParam := strings.TrimSpace(r.URL.Query().Get("state"))
	if !ok || !validHex(stateParam, 64) {
		http.Error(w, "客户端认证回调参数无效", http.StatusBadRequest)
		return
	}
	displayHost := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("host")))
	if len(displayHost) > 253 || strings.ContainsAny(displayHost, " \t\r\n/\\") {
		displayHost = ""
	}
	cbOrigin := cbURL.Scheme + "://" + cbURL.Host
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; form-action 'self' "+cbOrigin+"; script-src 'self'; connect-src 'self'")

	a.mu.Lock()
	viewerHash := a.data.ViewerHash
	adminHash := a.data.AdminHash
	passwordEnabled := !a.data.DisableGuestPassword
	methods := a.guestMethods(false)
	var viewerNonce, viewerSalt string
	if passwordEnabled {
		viewerNonce, viewerSalt = a.issueChallengeLocked("login:viewer", viewerHash, loginChallengeLifetime)
	}
	adminNonce, adminSalt := a.issueChallengeLocked("login:admin", adminHash, loginChallengeLifetime)
	a.mu.Unlock()

	view := page{
		Hostname:            displayHost,
		GuestPassword:       passwordEnabled,
		GuestMethods:        methods,
		LegacyPassword:      legacyPassword(viewerHash),
		AuthSalt:            viewerSalt,
		AuthNonce:           viewerNonce,
		AdminLegacyPassword: legacyPassword(adminHash),
		AdminAuthSalt:       adminSalt,
		AdminAuthNonce:      adminNonce,
		ClientCallback:      cbURL.String(),
		ClientState:         stateParam,
	}

	if r.Method == http.MethodGet {
		render(w, "client-auth", view)
		return
	}
	if !parseForm(w, r, a.admin) {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	mode := r.PostForm.Get("mode")
	if mode != "admin" {
		mode = "viewer"
	}

	if mode == "admin" {
		status, result := a.checkLoginPassword(r, "login:admin", "4层客户端", adminHash, r.PostForm.Get("password"))
		if status != 0 {
			if status == http.StatusUnauthorized {
				a.recordAudit("auth", "warn", "登录失败", "管理员", displayHost, clientIP(r), "TCP 客户端管理员验证失败（目标 "+displayHost+"）："+result)
			}
			view.AdminLoginOpen = true
			view.AdminLoginError = result
			renderStatus(w, "client-auth", view, status)
			return
		}
		if result != "" {
			a.saveMu.Lock()
			a.mu.RLock()
			data := a.data
			same := adminHash == a.data.AdminHash
			a.mu.RUnlock()
			if same {
				data.AdminHash = result
				if err := a.commitState(data); err != nil {
					log.Printf("migrate admin password: %v", err)
				}
			}
			a.saveMu.Unlock()
		}
		a.mu.Lock()
		if result == "" && adminHash != a.data.AdminHash {
			latestHash := a.data.AdminHash
			nonce, salt := a.issueChallengeLocked("login:admin", latestHash, loginChallengeLifetime)
			a.mu.Unlock()
			view.AdminLoginOpen = true
			view.AdminLoginError = "管理员密码已变更，请重新输入"
			view.AdminLegacyPassword = legacyPassword(latestHash)
			view.AdminAuthSalt = salt
			view.AdminAuthNonce = nonce
			renderStatus(w, "client-auth", view, http.StatusUnauthorized)
			return
		}
		code := a.issueGrantWithActorLocked("grant:client:admin", 60*time.Second, "", "管理员")
		a.mu.Unlock()
		a.recordAudit("auth", "info", "客户端登录", "管理员", displayHost, clientIP(r), "登录 TCP 客户端（目标 "+displayHost+"）")
		redirectClientAuth(w, r, a.admin, cbURL.String(), stateParam, code)
		return
	}

	if !passwordEnabled {
		http.Error(w, "访客密码登录已关闭", http.StatusForbidden)
		return
	}
	status, result := a.checkLoginPassword(r, "login:viewer", "4层客户端", viewerHash, r.PostForm.Get("password"))
	if status != 0 {
		if status == http.StatusUnauthorized {
			a.recordAudit("auth", "warn", "登录失败", "访客", displayHost, clientIP(r), "TCP 客户端访客密码验证失败（目标 "+displayHost+"）："+result)
		}
		view.LoginError = result
		renderStatus(w, "client-auth", view, status)
		return
	}
	if result != "" {
		a.saveMu.Lock()
		a.mu.RLock()
		invalid := a.data.DisableGuestPassword
		same := !invalid && viewerHash == a.data.ViewerHash
		data := a.data
		a.mu.RUnlock()
		if invalid {
			a.saveMu.Unlock()
			http.Error(w, "访问设置已变更，请重新登录", http.StatusUnauthorized)
			return
		}
		if same {
			data.ViewerHash = result
			if err := a.commitState(data); err != nil {
				log.Printf("migrate viewer password: %v", err)
			}
		}
		a.saveMu.Unlock()
	}
	a.mu.Lock()
	if a.data.DisableGuestPassword {
		a.mu.Unlock()
		http.Error(w, "访问设置已变更，请重新登录", http.StatusUnauthorized)
		return
	}
	if result == "" && viewerHash != a.data.ViewerHash {
		latestHash := a.data.ViewerHash
		nonce, salt := a.issueChallengeLocked("login:viewer", latestHash, loginChallengeLifetime)
		a.mu.Unlock()
		view.LoginError = "访问密码已变更，请重新输入"
		view.LegacyPassword = legacyPassword(latestHash)
		view.AuthSalt = salt
		view.AuthNonce = nonce
		renderStatus(w, "client-auth", view, http.StatusUnauthorized)
		return
	}
	code := a.issueGrantWithActorLocked("grant:client", 60*time.Second, "", "访客")
	a.mu.Unlock()
	a.recordAudit("auth", "info", "客户端登录", "访客", displayHost, clientIP(r), "通过共享密码登录 TCP 客户端（目标 "+displayHost+"）")
	redirectClientAuth(w, r, a.admin, cbURL.String(), stateParam, code)
}

func (a *app) clientAuthExchange(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.loginLimiter.allow(r) {
		http.Error(w, "请求过于频繁，请稍后重试", http.StatusTooManyRequests)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !validHex(req.Code, 64) {
		http.Error(w, "授权码无效", http.StatusBadRequest)
		return
	}

	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	a.mu.Lock()
	grant, ok := a.lookupTicket(req.Code)
	var sessionScope string
	switch {
	case ok && a.valid(req.Code, "grant:client", true):
		sessionScope = "client"
	case ok && a.valid(req.Code, "grant:client:admin", true):
		sessionScope = "client:admin"
	}
	a.mu.Unlock()
	if sessionScope == "" {
		http.Error(w, "授权码无效或已过期", http.StatusUnauthorized)
		return
	}
	actor := grant.Actor
	if actor == "" {
		if sessionScope == "client:admin" {
			actor = "管理员"
		} else {
			actor = "访客"
		}
	}
	sessionID := a.issueSessionWithActor(sessionScope, loginLifetime, grant.GuestID, actor)
	if sessionID == "" {
		http.Error(w, "无法签发客户端会话", http.StatusServiceUnavailable)
		return
	}
	panelURL := "https://" + hostWithPort(a.admin, r.Host)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"token":      sessionID,
		"actor":      actor,
		"panel_url":  panelURL,
		"expires_at": time.Now().Add(loginLifetime).UTC().Format(time.RFC3339),
	})
}

func (a *app) clientAuthLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token, hasBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !hasBearer || token == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	a.saveMu.Lock()
	a.mu.RLock()
	tk, key, ok := a.validClientSessionLocked(token)
	a.mu.RUnlock()
	if ok {
		a.revokeSession(token)
		a.saveMu.Unlock()
		go a.closeSessionStreams(map[string]struct{}{key: {}})
		actor := tk.Actor
		if actor == "" {
			actor = "访客"
		}
		a.recordAudit("auth", "info", "退出登录", actor, "", clientIP(r), "退出 TCP 客户端会话并断开活跃连接")
	} else {
		a.saveMu.Unlock()
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (a *app) serveTCPProbe(w http.ResponseWriter, r *http.Request, hostname string) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.loginLimiter.allow(r) {
		writeJSON(w, http.StatusTooManyRequests, tcpProbeResponse{Message: "请求过于频繁，请稍后重试"})
		return
	}
	panelURL := "https://" + hostWithPort(a.admin, r.Host)
	authURL := panelURL + internal + "client-auth"
	token, hasBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")

	a.mu.RLock()
	tk, _, sessionOK := a.validClientSessionLocked(token)
	mapping, exists := a.data.Routes[hostname]
	target := a.routeTargets[hostname]
	dev := a.data.Devices[mapping.Device]
	tunnel := a.tunnels[mapping.Device]
	routeTokenOK := exists && target != nil && target.Scheme == "tcp" && mapping.Token != "" && hasBearer &&
		subtle.ConstantTimeCompare([]byte(mapping.Token), []byte(token)) == 1
	a.mu.RUnlock()

	if !hasBearer || (!sessionOK && !routeTokenOK) {
		writeJSON(w, http.StatusUnauthorized, tcpProbeResponse{
			AuthRequired: true,
			Hostname:     hostname,
			PanelURL:     panelURL,
			AuthURL:      authURL,
			Message:      "请先通过面板完成访客认证",
		})
		return
	}

	actor := tk.Actor
	if actor == "" && routeTokenOK {
		actor = "令牌客户端"
	}

	if hostname == a.admin {
		writeJSON(w, http.StatusOK, tcpProbeResponse{
			Exists:   true,
			Hostname: hostname,
			Layer:    "panel",
			IsTCP:    false,
			PanelURL: panelURL,
			Actor:    actor,
			Message:  "该域名为管理后台入口，不支持 TCP 连接",
		})
		return
	}
	if !exists || target == nil {
		writeJSON(w, http.StatusOK, tcpProbeResponse{
			Exists:   false,
			Hostname: hostname,
			Layer:    "none",
			IsTCP:    false,
			PanelURL: panelURL,
			Actor:    actor,
			Message:  "面板未配置该域名映射",
		})
		return
	}
	online := tunnel != nil && tunnel.session != nil && !tunnel.session.IsClosed()
	deviceName := dev.Name
	if deviceName == "" {
		deviceName = mapping.Device
	}
	if target.Scheme != "tcp" {
		writeJSON(w, http.StatusOK, tcpProbeResponse{
			Exists:       true,
			Hostname:     hostname,
			Layer:        "l7",
			Scheme:       target.Scheme,
			IsTCP:        false,
			CanConnect:   false,
			DeviceName:   deviceName,
			DeviceOnline: online,
			DevicePaused: dev.Paused,
			PanelURL:     panelURL,
			Actor:        actor,
			Message:      "该域名为网页映射，请直接通过浏览器访问",
		})
		return
	}
	msg := "TCP 隧道就绪"
	if mapping.Paused {
		msg = "该映射已暂停"
	} else if dev.Paused {
		msg = "目标设备穿透已暂停"
	} else if !online {
		msg = "目标设备当前离线"
	}
	var deviceConnectedAt int64
	if online && !tunnel.connectedAt.IsZero() {
		deviceConnectedAt = tunnel.connectedAt.UnixMilli()
	}
	writeJSON(w, http.StatusOK, tcpProbeResponse{
		Exists:            true,
		Hostname:          hostname,
		Layer:             "l4",
		Scheme:            "tcp",
		IsTCP:             true,
		CanConnect:        online && !dev.Paused && !mapping.Paused,
		SuggestedPort:     suggestedLocalPort(target.Host),
		DeviceName:        deviceName,
		DeviceOnline:      online,
		DevicePaused:      dev.Paused || mapping.Paused,
		DeviceConnectedAt: deviceConnectedAt,
		PanelURL:          panelURL,
		Actor:             actor,
		Message:           msg,
	})
}

func (a *app) serveTCPTunnel(w http.ResponseWriter, r *http.Request, hostname string) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ip := clientIP(r)
	token, hasBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")

	a.mu.RLock()
	mapping, exists := a.data.Routes[hostname]
	target := a.routeTargets[hostname]
	routePaused := exists && mapping.Paused
	paused := exists && a.data.Devices[mapping.Device].Paused
	tunnel := a.tunnels[mapping.Device]
	bfCfg := a.effectiveBruteForceSettings()
	tk, sessionKey, sessionOK := a.validClientSessionLocked(token)
	a.mu.RUnlock()

	if !exists || target == nil || target.Scheme != "tcp" {
		http.NotFound(w, r)
		return
	}
	if routePaused {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "映射已暂停", http.StatusServiceUnavailable)
		return
	}
	if paused {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "设备穿透已暂停", http.StatusServiceUnavailable)
		return
	}

	if !a.brute.beginAttempt(ip, bfCfg, false) {
		http.Error(w, "连接失败，请稍后再试", http.StatusTooManyRequests)
		return
	}
	if !a.loginLimiter.allow(r) {
		a.brute.cancelAttempt(ip)
		http.Error(w, "连接失败，请稍后再试", http.StatusTooManyRequests)
		return
	}

	routeTokenOK := mapping.Token != "" && hasBearer && subtle.ConstantTimeCompare([]byte(mapping.Token), []byte(token)) == 1
	validToken := hasBearer && (routeTokenOK || sessionOK)
	justBlocked := a.brute.finishAttempt(ip, "TCP 隧道鉴权", hostname, validToken, bfCfg, false)
	if !validToken {
		if justBlocked {
			banMsg := fmt.Sprintf("连接 %s 鉴权连续失败 %d 次，已封禁 %d 分钟", hostname, bfCfg.MaxFailures, bfCfg.LockMinutes)
			a.recordAudit("auth", "error", "触发封禁", "客户端", hostname, ip, banMsg)
			a.notifyEvent("brute_ban", "TunnelMX 触发登录封禁", fmt.Sprintf("来源 %s（TCP 客户端）%s", ip, banMsg))
			http.Error(w, "连接失败，请稍后再试", http.StatusTooManyRequests)
			return
		}
		a.recordAudit("auth", "warn", "鉴权失败", "客户端", hostname, ip, "连接 "+hostname+" 被拒绝：令牌或会话无效")
		http.Error(w, "访问认证无效或已过期", http.StatusUnauthorized)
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
		if r.Context().Err() != nil && errors.Is(err, context.Canceled) {
			return
		}
		a.audit.recordProxyError(hostname, ip, err.Error())
		http.Error(w, "无法连接内网目标", http.StatusBadGateway)
		return
	}
	trackedSessionKey := ""
	actor := "TCP 客户端"
	if sessionOK {
		trackedSessionKey = sessionKey
		if tk.Actor != "" {
			actor = tk.Actor
		} else {
			actor = "访客"
		}
	}
	backend = tunnel.trackStream(backend, hostname, trackedSessionKey)
	defer backend.Close()

	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ws.SetReadLimit(-1)

	a.recordAudit("route", "info", "建立连接", actor, hostname, ip, "经 "+hostname+" 建立 TCP 转发至 "+target.Host)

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
		return "", "", errors.New("missing -url (for example https://rdp.tunnel.example.com)")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "wss") ||
		parsed.Hostname() == "" || parsed.User != nil ||
		(parsed.Path != "" && parsed.Path != "/") ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return "", "", errors.New("-url must be an HTTPS origin (for example https://rdp.tunnel.example.com)")
	}
	endpoint := url.URL{Scheme: "wss", Host: parsed.Host, Path: internal + "tcp"}
	return endpoint.String(), parsed.Host, nil
}

func runTCPProxy(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("tcp", flag.ContinueOnError)
	targetRaw := flags.String("url", "", "remote TCP route URL (e.g. https://rdp.tunnel.example.com)")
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
