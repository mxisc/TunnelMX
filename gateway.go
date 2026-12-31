package main

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/hashicorp/yamux"
)

const sessionCookie = "__Host-lanrelay"

func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	hostname := r.Host
	if host, _, err := net.SplitHostPort(hostname); err == nil {
		hostname = host
	}
	hostname = strings.ToLower(hostname)
	if hostname == a.admin {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; form-action 'self'; script-src 'self'; connect-src 'self'")
		if strings.HasPrefix(r.URL.Path, internal+"oauth/") {
			serveBrowserPage(w, r, a.oauth, nil)
			return
		}
		switch r.URL.Path {
		case internal + "enroll":
			a.enroll(w, r)
		case internal + "update":
			a.updateEndpoint(w, r)
		case internal + "routes":
			a.deviceRoutesEndpoint(w, r)
		case internal + "build":
			serveBrowserPage(w, r, a.buildHTTP, a.panel)
		case internal + "restore":
			serveBrowserPage(w, r, a.restoreStateHTTP, a.panel)
		case internal + "app.css":
			serveAppStyle(w, r)
		case internal + "password.js":
			servePasswordScript(w, r)
		case internal + "package-selector.js":
			servePackageSelector(w, r)
		case internal + "pane.js":
			servePaneScript(w, r)
		case internal + "icon.png", "/favicon.ico":
			serveAppIcon(w, r)
		case internal + "connect":
			a.connect(w, r)
		case internal + "visit":
			serveBrowserPage(w, r, a.visit, nil)
		case internal + "client-auth":
			serveBrowserPage(w, r, a.clientAuth, nil)
		case internal + "client-exchange":
			a.clientAuthExchange(w, r)
		case internal + "client-logout":
			a.clientAuthLogout(w, r)
		case internal + "tcp-probe":
			a.serveTCPProbe(w, r, hostname)
		case "/":
			serveBrowserPage(w, r, a.panel, a.panel)
		default:
			writeBrowserError(w, r, "404 page not found", http.StatusNotFound)
		}
		return
	}

	switch r.URL.Path {
	case internal + "app.css":
		serveAppStyle(w, r)
		return
	case internal + "icon.png":
		serveAppIcon(w, r)
		return
	case internal + "tcp":
		a.serveTCPTunnel(w, r, hostname)
		return
	case internal + "tcp-probe":
		a.serveTCPProbe(w, r, hostname)
		return
	}

	if r.URL.Path == internal+"grant" && r.Method == http.MethodGet {
		code := r.URL.Query().Get("code")
		a.saveMu.Lock()
		defer a.saveMu.Unlock()
		a.mu.Lock()
		mapping, exists := a.data.Routes[hostname]
		if !exists {
			a.mu.Unlock()
			writeBrowserError(w, r, "404 page not found", http.StatusNotFound)
			return
		}
		if strings.HasPrefix(mapping.Target, "tcp://") {
			a.mu.Unlock()
			w.Header().Set("Cache-Control", "no-store")
			writeBrowserError(w, r, "此域名为 TCP 隧道映射，请使用 TunnelMX 客户端连接", http.StatusBadRequest)
			return
		}
		if mapping.Paused {
			a.mu.Unlock()
			w.Header().Set("Cache-Control", "no-store")
			writeBrowserError(w, r, "映射已暂停", http.StatusServiceUnavailable)
			return
		}
		if a.data.Devices[mapping.Device].Paused {
			a.mu.Unlock()
			w.Header().Set("Cache-Control", "no-store")
			writeBrowserError(w, r, "设备穿透已暂停", http.StatusServiceUnavailable)
			return
		}
		grant, _ := a.lookupTicket(code)
		valid := a.valid(code, "grant:"+mapping.Revision, true)
		a.mu.Unlock()
		var id string
		if valid {
			id = a.issueSession(mapping.Revision, loginLifetime, grant.GuestID)
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if id == "" {
			writeBrowserError(w, r, "访问链接已失效", http.StatusForbidden)
			return
		}
		setSession(w, id)
		http.Redirect(w, r, returnPath(r.URL.Query().Get("next")), http.StatusSeeOther)
		return
	}

	a.mu.RLock()
	mapping, exists := a.data.Routes[hostname]
	if !exists {
		a.mu.RUnlock()
		writeBrowserError(w, r, "404 page not found", http.StatusNotFound)
		return
	}
	if strings.HasPrefix(r.URL.Path, internal) {
		a.mu.RUnlock()
		writeBrowserError(w, r, "404 page not found", http.StatusNotFound)
		return
	}
	allowed := a.valid(readSession(r), mapping.Revision, false)
	routePaused := mapping.Paused
	paused := a.data.Devices[mapping.Device].Paused
	tunnel := a.tunnels[mapping.Device]
	target := a.routeTargets[hostname]
	a.mu.RUnlock()

	if target != nil && target.Scheme == "tcp" {
		w.Header().Set("Cache-Control", "no-store")
		writeBrowserError(w, r, "此域名为 TCP 隧道映射，请使用 TunnelMX 客户端连接", http.StatusBadRequest)
		return
	}
	if routePaused {
		w.Header().Set("Cache-Control", "no-store")
		writeBrowserError(w, r, "映射已暂停", http.StatusServiceUnavailable)
		return
	}
	if paused {
		w.Header().Set("Cache-Control", "no-store")
		writeBrowserError(w, r, "设备穿透已暂停", http.StatusServiceUnavailable)
		return
	}
	if !allowed {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeBrowserError(w, r, "请先在浏览器中登录", http.StatusUnauthorized)
			return
		}
		query := url.Values{"host": {hostname}, "next": {r.URL.RequestURI()}}
		http.Redirect(w, r, "https://"+hostWithPort(a.admin, r.Host)+internal+"visit?"+query.Encode(), http.StatusSeeOther)
		return
	}
	if tunnel == nil || tunnel.session == nil || tunnel.session.IsClosed() {
		writeBrowserError(w, r, "设备离线", http.StatusServiceUnavailable)
		return
	}
	a.forward(tunnel, mapping, target, hostWithPort(hostname, r.Host), w, r)
}

func hostWithPort(host, referenceHost string) string {
	_, port, err := net.SplitHostPort(referenceHost)
	if err != nil || port == "" || port == "443" {
		return host
	}
	return net.JoinHostPort(host, port)
}

func readSession(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func setSession(w http.ResponseWriter, id string) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: id, Path: "/", MaxAge: int(loginLifetime.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

func returnPath(raw string) string {
	if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.ContainsAny(raw, "\\\r\n") {
		return "/"
	}
	parsed, err := url.ParseRequestURI(raw)
	if err != nil || strings.HasPrefix(parsed.Path, "//") || strings.ContainsAny(parsed.Path, "\\\r\n") {
		return "/"
	}
	return parsed.RequestURI()
}

func parseForm(w http.ResponseWriter, r *http.Request, admin string) bool {
	origin := r.Header.Get("Origin")
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" ||
		!strings.EqualFold(u.Host, r.Host) || !strings.EqualFold(u.Hostname(), admin) {
		http.Error(w, "请求来源无效", http.StatusForbidden)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "表单无效", http.StatusBadRequest)
		return false
	}
	return true
}

func (a *app) checkLoginPassword(r *http.Request, scope, target, hash, password string) (int, string) {
	isGuest := scope != "login:admin"
	ip := clientIP(r)
	a.mu.RLock()
	bfCfg := a.effectiveBruteForceSettings()
	a.mu.RUnlock()
	if !a.brute.beginAttempt(ip, bfCfg, isGuest) {
		return http.StatusTooManyRequests, "登录失败，请稍后再试"
	}
	if !a.loginLimiter.allow(r) {
		a.brute.cancelAttempt(ip)
		return http.StatusTooManyRequests, "登录失败，请稍后再试"
	}
	select {
	case a.loginSlots <- struct{}{}:
		defer func() { <-a.loginSlots }()
	default:
		a.brute.cancelAttempt(ip)
		return http.StatusTooManyRequests, "登录失败，请稍后再试"
	}
	ok, migrated := a.verifyAuthCredential(scope, hash, password)
	reason, actor := "管理员登录", "管理员"
	if isGuest {
		reason, actor = "访客密码登录", "访客"
	}
	justBlocked := a.brute.finishAttempt(ip, reason, target, ok, bfCfg, isGuest)
	if !ok {
		if justBlocked {
			banDetail := fmt.Sprintf("连续失败 %d 次，已封禁 %d 分钟", bfCfg.MaxFailures, bfCfg.LockMinutes)
			if target != "" {
				banDetail = fmt.Sprintf("访问 %s %s", target, banDetail)
			}
			a.recordAudit("auth", "error", "触发封禁", actor, target, ip, banDetail)
			a.notifyEvent("brute_ban", "TunnelMX 触发登录封禁", fmt.Sprintf("来源 %s（%s）%s", ip, actor, banDetail))
			return http.StatusTooManyRequests, "登录失败，请稍后再试"
		}
		return http.StatusUnauthorized, "密码不正确"
	}
	return 0, migrated
}

func (a *app) visit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	hostname, next := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("host"))), returnPath(r.URL.Query().Get("next"))
	a.mu.Lock()
	mapping, ok := a.data.Routes[hostname]
	paused := ok && a.data.Devices[mapping.Device].Paused
	viewerHash := a.data.ViewerHash
	passwordEnabled := !a.data.DisableGuestPassword
	methods := a.guestMethods(false)
	var authNonce, authSalt string
	if ok && !paused && passwordEnabled {
		authNonce, authSalt = a.issueChallengeLocked("login:viewer", viewerHash, loginChallengeLifetime)
	}
	a.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	if strings.HasPrefix(mapping.Target, "tcp://") {
		w.Header().Set("Cache-Control", "no-store")
		writeBrowserError(w, r, "此域名为 TCP 隧道映射，请使用 TunnelMX 客户端连接", http.StatusBadRequest)
		return
	}
	if paused {
		w.Header().Set("Cache-Control", "no-store")
		writeBrowserError(w, r, "设备穿透已暂停", http.StatusServiceUnavailable)
		return
	}
	redirectHost := hostWithPort(hostname, r.Host)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; form-action 'self' https://"+redirectHost+"; script-src 'self'; connect-src 'self'")
	view := page{
		Hostname: hostname, GuestPassword: passwordEnabled, GuestMethods: methods, GuestNext: next,
		LegacyPassword: legacyPassword(viewerHash), AuthSalt: authSalt, AuthNonce: authNonce,
		PreconnectOrigin: "https://" + redirectHost,
	}
	if r.Method == http.MethodGet {
		render(w, "visit", view)
		return
	}
	if !passwordEnabled {
		http.Error(w, "访客密码登录已关闭", http.StatusForbidden)
		return
	}
	if !parseForm(w, r, a.admin) {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	status, result := a.checkLoginPassword(r, "login:viewer", hostname, viewerHash, r.PostForm.Get("password"))
	if status != 0 {
		if status == http.StatusUnauthorized {
			a.recordAudit("auth", "warn", "登录失败", "访客", hostname, clientIP(r), "访问 "+hostname+" 密码校验失败："+result)
		}
		view.LoginError = result
		renderStatus(w, "visit", view, status)
		return
	}
	upgraded := result
	if upgraded != "" {
		a.saveMu.Lock()
		a.mu.RLock()
		invalid := a.data.DisableGuestPassword || mapping != a.data.Routes[hostname]
		changedHash := ""
		if !invalid && viewerHash != a.data.ViewerHash {
			changedHash = a.data.ViewerHash
		}
		data := a.data
		a.mu.RUnlock()
		if invalid {
			a.saveMu.Unlock()
			http.Error(w, "访问设置已变更，请重新登录", http.StatusUnauthorized)
			return
		}
		if changedHash == "" {
			data.ViewerHash = upgraded
			if err := a.commitState(data); err != nil {
				log.Printf("migrate viewer password: %v", err)
			}
		}
		a.saveMu.Unlock()
	}
	a.mu.Lock()
	if a.data.DisableGuestPassword || mapping != a.data.Routes[hostname] {
		a.mu.Unlock()
		http.Error(w, "访问设置已变更，请重新登录", http.StatusUnauthorized)
		return
	}
	if upgraded == "" && viewerHash != a.data.ViewerHash {
		latestHash := a.data.ViewerHash
		nonce, salt := a.issueChallengeLocked("login:viewer", latestHash, loginChallengeLifetime)
		a.mu.Unlock()
		view.LoginError = "访问密码已变更，请重新输入"
		view.LegacyPassword = legacyPassword(latestHash)
		view.AuthSalt = salt
		view.AuthNonce = nonce
		renderStatus(w, "visit", view, http.StatusUnauthorized)
		return
	}
	code := a.issueGrantLocked("grant:"+mapping.Revision, 45*time.Second, "")
	a.mu.Unlock()
	a.recordAudit("auth", "info", "密码登录", "访客", hostname, clientIP(r), "通过共享密码登录并访问 "+hostname)
	redirectGuest(w, r, hostname, next, code)
}

func redirectGuest(w http.ResponseWriter, r *http.Request, hostname, next, code string) {
	if code == "" {
		http.Error(w, "请稍后重试", http.StatusServiceUnavailable)
		return
	}
	query := url.Values{"code": {code}, "next": {next}}
	http.Redirect(w, r, "https://"+hostWithPort(hostname, r.Host)+internal+"grant?"+query.Encode(), http.StatusSeeOther)
}

func hasCapability(header, capName string) bool {
	for _, item := range strings.Split(header, ",") {
		if strings.EqualFold(strings.TrimSpace(item), capName) {
			return true
		}
	}
	return false
}

func (a *app) isDevicePaused(id string) bool {
	a.mu.RLock()
	paused := a.data.Devices[id].Paused
	a.mu.RUnlock()
	return paused
}

func (a *app) connect(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("X-Lanrelay-Device")
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	a.mu.RLock()
	current, exists := a.data.Devices[id]
	a.mu.RUnlock()
	if !ok || !exists || current.Review != "" || subtle.ConstantTimeCompare([]byte(current.Hash), []byte(digest(token))) != 1 {
		http.Error(w, "设备凭据无效", http.StatusUnauthorized)
		return
	}

	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer ws.CloseNow()
	connection := websocket.NetConn(context.Background(), ws, websocket.MessageBinary)
	session, err := yamux.Client(connection, muxConfig())
	if err != nil {
		return
	}
	peerIP := clientIP(r)
	localTLS := hasCapability(r.Header.Get("X-Lanrelay-Caps"), agentCapLocalTLS)
	tunnel := &deviceTunnel{
		session:     session,
		version:     sanitizeHeaderToken(r.Header.Get("X-Lanrelay-Version")),
		platform:    sanitizeHeaderToken(r.Header.Get("X-Lanrelay-Platform")),
		peerIP:      peerIP,
		localTLS:    localTLS,
		connectedAt: time.Now(),
		activeConns: make(map[net.Conn]activeStreamMeta),
	}
	dialTarget := func(ctx context.Context, targetAddr string) (net.Conn, error) {
		if a.isDevicePaused(id) {
			return nil, errors.New("device tunnel paused")
		}
		var routeHost string
		if info, ok := ctx.Value(proxyRouteKey{}).(proxyRoute); ok {
			routeHost = info.publicHost
			if host, _, err := net.SplitHostPort(routeHost); err == nil {
				routeHost = host
			}
			routeHost = strings.ToLower(routeHost)
		}
		conn, err := openTarget(ctx, session, targetAddr)
		if err != nil {
			return nil, err
		}
		return tunnel.trackStream(conn, routeHost, ""), nil
	}
	transport := &http.Transport{
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   128,
		IdleConnTimeout:       180 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		WriteBufferSize:       64 << 10,
		ReadBufferSize:        64 << 10,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
			ClientSessionCache: tls.NewLRUClientSessionCache(128),
		},
		DialContext: func(ctx context.Context, _, address string) (net.Conn, error) {
			return dialTarget(ctx, address)
		},
	}
	if localTLS {
		transport.DialTLSContext = func(ctx context.Context, _, address string) (net.Conn, error) {
			return dialTarget(ctx, tlsTargetPrefix+address)
		}
	}
	tunnel.transport = transport
	tunnel.proxy = newTunnelProxy(tunnel, a.audit)
	defer tunnel.close()

	a.mu.Lock()
	latest, exists := a.data.Devices[id]
	if a.closing || !exists || latest.Review != "" || latest.Hash != current.Hash {
		a.mu.Unlock()
		return
	}
	old := a.tunnels[id]
	a.tunnels[id] = tunnel
	a.mu.Unlock()
	if old != nil {
		old.close()
	}
	log.Printf("device %s connected", id)
	deviceName := latest.Name
	if deviceName == "" {
		deviceName = id
	}
	detail := strings.TrimSpace(tunnel.version + " " + tunnel.platform)
	if localTLS {
		if detail != "" {
			detail += " · "
		}
		detail += "local-tls"
	}
	onlineDetail := "设备「" + deviceName + "」建立隧道连接"
	if detail != "" {
		onlineDetail += "（" + detail + "）"
	}
	a.cancelOfflineNotify(id)
	a.recordAudit("device", "info", "上线连接", "设备", deviceName, peerIP, onlineDetail)
	<-session.CloseChan()
	a.mu.Lock()
	if a.tunnels[id] == tunnel {
		delete(a.tunnels, id)
		a.deviceLastSeen[id] = time.Now()
	}
	a.mu.Unlock()
	log.Printf("device %s disconnected", id)
	a.recordAudit("device", "info", "断开离线", "设备", deviceName, peerIP, "设备「"+deviceName+"」断开隧道连接")
	a.scheduleOfflineNotify(id, deviceName, peerIP)
}

func isCacheableStaticResponse(res *http.Response) bool {
	if res == nil || res.StatusCode != http.StatusOK || res.Request == nil {
		return false
	}
	if res.Request.Method != http.MethodGet && res.Request.Method != http.MethodHead {
		return false
	}
	if len(res.Header.Values("Set-Cookie")) > 0 {
		return false
	}
	if res.Header.Get("ETag") == "" && res.Header.Get("Last-Modified") == "" {
		return false
	}
	if strings.Contains(strings.ToLower(res.Header.Get("Pragma")), "no-cache") {
		return false
	}
	if exp := strings.TrimSpace(res.Header.Get("Expires")); exp == "0" || exp == "-1" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if err != nil {
		return false
	}
	switch {
	case mediaType == "text/css",
		mediaType == "text/javascript",
		mediaType == "application/javascript",
		mediaType == "application/x-javascript",
		mediaType == "application/font-woff",
		mediaType == "application/font-woff2",
		mediaType == "application/vnd.ms-fontobject",
		mediaType == "application/wasm",
		strings.HasPrefix(mediaType, "image/"),
		strings.HasPrefix(mediaType, "font/"):
		return true
	case mediaType == "application/octet-stream":
		switch strings.ToLower(path.Ext(res.Request.URL.Path)) {
		case ".woff", ".woff2", ".ttf", ".otf", ".eot", ".ico", ".svg", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".wasm":
			return true
		}
	}
	return false
}

func privateCacheControl(header string, cacheableStatic bool) string {
	if strings.TrimSpace(header) == "" {
		if cacheableStatic {
			return "private, max-age=3600"
		}
		return "private, no-cache"
	}
	var kept []string
	hasPrivate := false
	hasNoStore := false
	for _, part := range strings.Split(header, ",") {
		directive := strings.TrimSpace(part)
		if directive == "" {
			continue
		}
		lower := strings.ToLower(directive)
		if lower == "public" || strings.HasPrefix(lower, "s-maxage=") {
			continue
		}
		if lower == "private" {
			hasPrivate = true
		}
		if lower == "no-store" {
			hasNoStore = true
		}
		kept = append(kept, directive)
	}
	if !hasPrivate && !hasNoStore {
		kept = append([]string{"private"}, kept...)
	}
	if len(kept) == 0 {
		return "private, no-cache"
	}
	return strings.Join(kept, ", ")
}

func defaultSchemePort(scheme string) string {
	if strings.EqualFold(scheme, "https") {
		return "443"
	}
	if strings.EqualFold(scheme, "http") {
		return "80"
	}
	return ""
}

func sameOriginHostPort(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	if !strings.EqualFold(a.Hostname(), b.Hostname()) {
		return false
	}
	pa := a.Port()
	if pa == "" {
		pa = defaultSchemePort(a.Scheme)
	}
	pb := b.Port()
	if pb == "" {
		pb = defaultSchemePort(b.Scheme)
	}
	return pa == pb
}

func sameTargetHost(location, target *url.URL) bool {
	if sameOriginHostPort(location, target) {
		return true
	}
	if location == nil || target == nil || !strings.EqualFold(location.Hostname(), target.Hostname()) {
		return false
	}
	locDef := defaultSchemePort(location.Scheme)
	tgtDef := defaultSchemePort(target.Scheme)
	if locDef == "" || tgtDef == "" {
		return false
	}
	locPort := location.Port()
	tgtPort := target.Port()
	return (locPort == "" || locPort == locDef) && (tgtPort == "" || tgtPort == tgtDef)
}

func sanitizeHeaderToken(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) > 32 {
		s = s[:32]
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return ""
		}
	}
	return s
}

type bytesBufferPool struct {
	pool sync.Pool
}

func (p *bytesBufferPool) Get() []byte {
	if v := p.pool.Get(); v != nil {
		return *v.(*[]byte)
	}
	return make([]byte, 32<<10)
}

func (p *bytesBufferPool) Put(b []byte) {
	if cap(b) < 32<<10 {
		return
	}
	b = b[:cap(b)]
	p.pool.Put(&b)
}

var proxyBufferPool = &bytesBufferPool{}

type proxyRouteKey struct{}

type proxyRoute struct {
	target     *url.URL
	publicHost string
}

func newTunnelProxy(tunnel *deviceTunnel, audit *auditStore) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Transport:     tunnel.transport,
		FlushInterval: 100 * time.Millisecond,
		BufferPool:    proxyBufferPool,
		Rewrite: func(req *httputil.ProxyRequest) {
			info := req.In.Context().Value(proxyRouteKey{}).(proxyRoute)
			req.SetURL(info.target)
			req.Out.Header.Set("X-Forwarded-Host", info.publicHost)
			req.Out.Header.Set("X-Forwarded-Proto", "https")
			req.Out.Header.Del("Cookie")
			for _, cookie := range req.In.Cookies() {
				if cookie.Name != sessionCookie {
					req.Out.AddCookie(cookie)
				}
			}
		},
		ModifyResponse: func(response *http.Response) error {
			info := response.Request.Context().Value(proxyRouteKey{}).(proxyRoute)
			response.Header.Set("Cache-Control", privateCacheControl(response.Header.Get("Cache-Control"), isCacheableStaticResponse(response)))
			cookies := response.Cookies()
			response.Header.Del("Set-Cookie")
			for _, cookie := range cookies {
				if cookie.Name != sessionCookie {
					cookie.Domain = ""
					if serialized := cookie.String(); serialized != "" {
						response.Header.Add("Set-Cookie", serialized)
					}
				}
			}
			location, err := response.Location()
			if err == nil && sameTargetHost(location, info.target) {
				location.Scheme, location.Host = "https", info.publicHost
				response.Header.Set("Location", location.String())
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if r.Context().Err() != nil && errors.Is(err, context.Canceled) {
				return
			}
			info := r.Context().Value(proxyRouteKey{}).(proxyRoute)
			log.Printf("proxy %s: %v", info.publicHost, err)
			audit.recordProxyError(info.publicHost, clientIP(r), err.Error())
			status := http.StatusBadGateway
			if tunnel.session.IsClosed() {
				status = http.StatusServiceUnavailable
			}
			writeBrowserError(w, r, fmt.Sprintf("转发失败 (%d)", status), status)
		},
	}
}

func (a *app) forward(tunnel *deviceTunnel, mapping route, target *url.URL, publicHost string, w http.ResponseWriter, r *http.Request) {
	if target == nil {
		var err error
		target, err = targetURL(mapping.Target)
		if err != nil {
			writeBrowserError(w, r, "映射目标无效", http.StatusBadGateway)
			return
		}
	}
	proxy := tunnel.proxy
	if proxy == nil {
		proxy = newTunnelProxy(tunnel, a.audit)
	}
	ctx := context.WithValue(r.Context(), proxyRouteKey{}, proxyRoute{target: target, publicHost: publicHost})
	proxy.ServeHTTP(w, r.WithContext(ctx))
}

type deviceRouteItem struct {
	Hostname string `json:"hostname"`
	URL      string `json:"url"`
	Target   string `json:"target,omitempty"`
}

type deviceRoutesResponse struct {
	Routes []deviceRouteItem `json:"routes"`
}

func (a *app) deviceRoutesEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.enrollLimiter.allow(r) {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "too many route requests", http.StatusTooManyRequests)
		return
	}
	id := r.Header.Get("X-Lanrelay-Device")
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")

	a.mu.RLock()
	current, exists := a.data.Devices[id]
	valid := ok && exists && current.Review == "" && subtle.ConstantTimeCompare([]byte(current.Hash), []byte(digest(token))) == 1
	var routes []deviceRouteItem
	if valid {
		routes = make([]deviceRouteItem, 0)
		for host, mapping := range a.data.Routes {
			if mapping.Device == id && !mapping.Paused && !strings.HasPrefix(mapping.Target, "tcp://") {
				routes = append(routes, deviceRouteItem{
					Hostname: host,
					URL:      "https://" + host,
					Target:   mapping.Target,
				})
			}
		}
	}
	a.mu.RUnlock()

	if !valid {
		http.Error(w, "设备凭据无效", http.StatusUnauthorized)
		return
	}
	sort.Slice(routes, func(i, j int) bool {
		return routes[i].Hostname < routes[j].Hostname
	})
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(deviceRoutesResponse{Routes: routes})
}

func (a *app) pushDeviceRoutes(deviceID string) {
	a.mu.RLock()
	tunnel := a.tunnels[deviceID]
	a.mu.RUnlock()
	if tunnel == nil || tunnel.session == nil || tunnel.session.IsClosed() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := tunnel.session.OpenStream()
	if err != nil {
		return
	}
	defer stream.Close()
	stop := context.AfterFunc(ctx, func() { _ = stream.SetDeadline(time.Now()) })
	defer stop()
	_ = exchangeTarget(stream, controlRoutesCommand)
}
