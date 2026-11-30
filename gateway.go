package main

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/hashicorp/yamux"
	"golang.org/x/crypto/bcrypt"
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
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; form-action 'self'")
		switch r.URL.Path {
		case internal + "enroll":
			a.enroll(w, r)
		case internal + "build":
			a.buildHTTP(w, r)
		case internal + "connect":
			a.connect(w, r)
		case internal + "visit":
			a.visit(w, r)
		case "/":
			a.panel(w, r)
		default:
			http.NotFound(w, r)
		}
		return
	}

	a.mu.Lock()
	mapping, exists := a.data.Routes[hostname]
	if !exists {
		a.mu.Unlock()
		http.NotFound(w, r)
		return
	}
	if r.URL.Path == internal+"grant" && r.Method == http.MethodGet {
		code := r.URL.Query().Get("code")
		valid := a.valid(code, "grant:"+mapping.Revision, true)
		var id string
		if valid {
			id = a.issue(mapping.Revision, loginLifetime)
		}
		a.mu.Unlock()
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if id == "" {
			http.Error(w, "访问链接已失效", http.StatusForbidden)
			return
		}
		setSession(w, id)
		http.Redirect(w, r, returnPath(r.URL.Query().Get("next")), http.StatusSeeOther)
		return
	}
	if strings.HasPrefix(r.URL.Path, internal) {
		a.mu.Unlock()
		http.NotFound(w, r)
		return
	}
	allowed := a.valid(readSession(r), mapping.Revision, false)
	session := a.tunnels[mapping.Device]
	a.mu.Unlock()

	if !allowed {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "请先在浏览器中登录", http.StatusUnauthorized)
			return
		}
		query := url.Values{"host": {hostname}, "next": {r.URL.RequestURI()}}
		http.Redirect(w, r, "https://"+a.admin+internal+"visit?"+query.Encode(), http.StatusSeeOther)
		return
	}
	if session == nil || session.IsClosed() {
		http.Error(w, "设备离线", http.StatusServiceUnavailable)
		return
	}
	a.forward(session, mapping, hostname, w, r)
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
	if r.Header.Get("Origin") != "https://"+admin {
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

func (a *app) password(w http.ResponseWriter, hash, password string) bool {
	w.Header().Set("Cache-Control", "no-store")
	select {
	case a.loginSlots <- struct{}{}:
		defer func() { <-a.loginSlots }()
	default:
		http.Error(w, "请稍后重试", http.StatusTooManyRequests)
		return false
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		http.Error(w, "密码不正确", http.StatusUnauthorized)
		return false
	}
	return true
}

func (a *app) visit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	hostname, next := r.URL.Query().Get("host"), returnPath(r.URL.Query().Get("next"))
	a.mu.Lock()
	mapping, ok := a.data.Routes[hostname]
	viewerHash := a.data.ViewerHash
	a.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodGet {
		render(w, "visit", page{Hostname: hostname})
		return
	}
	if !parseForm(w, r, a.admin) || !a.password(w, viewerHash, r.PostForm.Get("password")) {
		return
	}
	a.mu.Lock()
	code := a.issue("grant:"+mapping.Revision, 45*time.Second)
	a.mu.Unlock()
	if code == "" {
		http.Error(w, "请稍后重试", http.StatusServiceUnavailable)
		return
	}
	query := url.Values{"code": {code}, "next": {next}}
	http.Redirect(w, r, "https://"+hostname+internal+"grant?"+query.Encode(), http.StatusSeeOther)
}

func (a *app) connect(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("X-Lanrelay-Device")
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	a.mu.Lock()
	current, exists := a.data.Devices[id]
	a.mu.Unlock()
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
	defer session.Close()

	a.mu.Lock()
	if a.closing || a.data.Devices[id] != current {
		a.mu.Unlock()
		return
	}
	old := a.tunnels[id]
	a.tunnels[id] = session
	a.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	log.Printf("device %s connected", id)
	<-session.CloseChan()
	a.mu.Lock()
	if a.tunnels[id] == session {
		delete(a.tunnels, id)
	}
	a.mu.Unlock()
	log.Printf("device %s disconnected", id)
}

func (a *app) forward(session *yamux.Session, mapping route, hostname string, w http.ResponseWriter, r *http.Request) {
	target, err := targetURL(mapping.Target)
	if err != nil {
		http.Error(w, "映射目标无效", http.StatusBadGateway)
		return
	}
	transport := &http.Transport{
		DisableKeepAlives: true, ResponseHeaderTimeout: 30 * time.Second, TLSHandshakeTimeout: 10 * time.Second,
		DialContext: func(ctx context.Context, _, address string) (net.Conn, error) {
			return openTarget(ctx, session, address)
		},
	}
	proxy := &httputil.ReverseProxy{
		Transport:     transport,
		FlushInterval: -1,
		Rewrite: func(req *httputil.ProxyRequest) {
			req.SetURL(target)
			req.Out.Header.Set("X-Forwarded-Host", hostname)
			req.Out.Header.Set("X-Forwarded-Proto", "https")
			req.Out.Header.Del("Cookie")
			for _, cookie := range req.In.Cookies() {
				if cookie.Name != sessionCookie {
					req.Out.AddCookie(cookie)
				}
			}
		},
		ModifyResponse: func(response *http.Response) error {
			response.Header.Set("Cache-Control", "private, no-store")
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
			if err == nil && strings.EqualFold(location.Host, target.Host) {
				location.Scheme, location.Host = "https", hostname
				response.Header.Set("Location", location.String())
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			log.Printf("proxy %s: %v", hostname, err)
			status := http.StatusBadGateway
			if session.IsClosed() {
				status = http.StatusServiceUnavailable
			}
			http.Error(w, fmt.Sprintf("转发失败 (%d)", status), status)
		},
	}
	proxy.ServeHTTP(w, r)
}
