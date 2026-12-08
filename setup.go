package main

import (
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
)

func initialState(admin, domain, adminPassword, viewerPassword string) (state, error) {
	admin = strings.ToLower(strings.TrimSpace(admin))
	domain = strings.ToLower(strings.TrimSpace(domain))
	if !validDomain(admin) || !validDomain(domain) || strings.HasSuffix(admin, "."+domain) {
		return state{}, errors.New("请填写有效的域名，后台域名可与泛域名后缀相同，或位于泛域名范围外")
	}
	adminDigest, adminValid := passwordDigest(adminPassword)
	viewerDigest, viewerValid := passwordDigest(viewerPassword)
	if !adminValid || !viewerValid {
		return state{}, errors.New("管理员密码和访客密码长度均需为 10–32 字节")
	}
	return state{
		Admin: admin, Domain: domain, AdminHash: hashPassword(adminDigest), ViewerHash: hashPassword(viewerDigest),
		Devices: map[string]device{}, Routes: map[string]route{},
	}, nil
}

type firstRunGateway struct {
	mu      sync.Mutex
	active  *app
	path    string
	closing bool
}

func openGateway(path string) (*firstRunGateway, error) {
	active, err := loadApp(path)
	if err == nil {
		active.ensureUpdateCheckAsync()
		return &firstRunGateway{active: active, path: path}, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	return &firstRunGateway{path: path}, nil
}

func (g *firstRunGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	active := g.active
	g.mu.Unlock()
	if active != nil {
		active.ServeHTTP(w, r)
		return
	}
	if r.URL.Path == internal+"app.css" {
		serveAppStyle(w, r)
		return
	}
	if r.URL.Path == internal+"package-selector.js" {
		servePackageSelector(w, r)
		return
	}
	if r.URL.Path == internal+"password.js" {
		servePasswordScript(w, r)
		return
	}
	if r.URL.Path == internal+"icon.png" || r.URL.Path == "/favicon.ico" {
		serveAppIcon(w, r)
		return
	}
	if r.URL.Path != "/" {
		writeBrowserError(w, r, "404 page not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; form-action 'self'; script-src 'self'; connect-src 'self'")
	switch r.Method {
	case http.MethodGet:
		render(w, "setup", page{})
	case http.MethodPost:
		serveBrowserPage(w, r, g.complete, nil)
	default:
		w.Header().Set("Allow", "GET, POST")
		writeBrowserError(w, r, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func sameHostOrigin(r *http.Request) bool {
	if fetchSite := r.Header.Get("Sec-Fetch-Site"); fetchSite != "" && fetchSite != "same-origin" && fetchSite != "none" {
		return false
	}
	raw := r.Header.Get("Origin")
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || !strings.EqualFold(u.Host, r.Host) {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	if u.Scheme == "http" {
		host := u.Hostname()
		if strings.EqualFold(host, "localhost") {
			return true
		}
		if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
			return true
		}
	}
	return false
}

func (g *firstRunGateway) complete(w http.ResponseWriter, r *http.Request) {
	if !sameHostOrigin(r) {
		http.Error(w, "请求来源无效", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "表单无效", http.StatusBadRequest)
		return
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active != nil || g.closing {
		http.Error(w, "初始化已结束", http.StatusConflict)
		return
	}
	view := page{SetupAdmin: r.PostForm.Get("admin"), SetupDomain: r.PostForm.Get("domain")}
	data, err := initialState(view.SetupAdmin, view.SetupDomain, r.PostForm.Get("admin_password"), r.PostForm.Get("viewer_password"))
	if err != nil {
		view.SetupError = err.Error()
		renderStatus(w, "setup", view, http.StatusBadRequest)
		return
	}
	if err := createState(g.path, data); err != nil {
		if errors.Is(err, os.ErrExist) {
			active, loadErr := loadApp(g.path)
			if loadErr == nil {
				g.active = active
			}
			http.Error(w, "状态文件已存在，请重新打开后台", http.StatusConflict)
			return
		}
		log.Printf("save initial state: %v", err)
		view.SetupError = "无法保存设置，请检查状态文件目录权限"
		renderStatus(w, "setup", view, http.StatusInternalServerError)
		return
	}
	g.active = newApp(g.path, data)
	g.active.ensureUpdateCheckAsync()
	render(w, "setup-complete", page{Hostname: data.Admin, Domain: data.Domain, SetupLoginURL: setupLoginURL(r.Host, data.Admin)})
}

func (g *firstRunGateway) closeTunnels() {
	g.mu.Lock()
	g.closing = true
	active := g.active
	g.mu.Unlock()
	if active != nil {
		active.closeTunnels()
	}
}

func setupLoginURL(requestHost, adminHost string) string {
	if host, _, err := net.SplitHostPort(requestHost); err == nil {
		requestHost = host
	}
	if strings.EqualFold(requestHost, adminHost) {
		return "/"
	}
	return "https://" + adminHost + "/"
}
