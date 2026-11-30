package main

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"maps"
	"net/http"
	"sort"
	"strings"
)

type deviceRow struct {
	ID, Name, Review string
	Online           bool
}

type routeRow struct {
	Hostname, Device, Target string
}

type page struct {
	BuildReady                bool
	BuildRepo, BuildRef       string
	Builds                    []buildRow
	Online, Pending, Approved int
	Hostname, CSRF, Domain    string
	Devices                   []deviceRow
	Routes                    []routeRow
}

func (a *app) panel(w http.ResponseWriter, r *http.Request) {
	id := readSession(r)
	a.mu.Lock()
	signedIn := a.valid(id, "admin", false)
	adminHash := a.data.AdminHash
	a.mu.Unlock()

	if r.Method == http.MethodGet && !signedIn {
		render(w, "login", page{})
		return
	}
	if r.Method == http.MethodGet {
		a.mu.Lock()
		view := page{CSRF: digest(id), Domain: a.domain}
		for key, value := range a.data.Devices {
			session := a.tunnels[key]
			online := session != nil && !session.IsClosed()
			view.Devices = append(view.Devices, deviceRow{key, value.Name, value.Review, online})
			if online {
				view.Online++
			}
			if value.Review == "" {
				view.Approved++
			}
			if value.Review == "pending" {
				view.Pending++
			}
		}
		for key, value := range a.data.Routes {
			view.Routes = append(view.Routes, routeRow{key, a.data.Devices[value.Device].Name, value.Target})
		}
		jobs := maps.Clone(a.data.Builds)
		service := a.build
		a.mu.Unlock()
		view.BuildRef = "main"
		if service != nil {
			view.BuildReady, view.BuildRepo, view.BuildRef = true, service.repo, service.ref
		}
		view.Builds = buildRows(r.Context(), jobs, service)
		sort.Slice(view.Devices, func(i, j int) bool { return view.Devices[i].Name < view.Devices[j].Name })
		sort.Slice(view.Routes, func(i, j int) bool { return view.Routes[i].Hostname < view.Routes[j].Hostname })
		render(w, "panel", view)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !parseForm(w, r, a.admin) {
		return
	}
	if !signedIn {
		if !a.password(w, adminHash, r.PostForm.Get("password")) {
			return
		}
		a.mu.Lock()
		id = a.issue("admin", loginLifetime)
		a.mu.Unlock()
		if id == "" {
			http.Error(w, "请稍后重试", http.StatusServiceUnavailable)
			return
		}
		setSession(w, id)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("csrf")), []byte(digest(id))) != 1 {
		http.Error(w, "表单已失效", http.StatusForbidden)
		return
	}
	a.mutate(w, r, id)
}

func (a *app) mutate(w http.ResponseWriter, r *http.Request, sessionID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.valid(sessionID, "admin", false) {
		http.Error(w, "会话已失效", http.StatusForbidden)
		return
	}
	data := a.data
	data.Devices = maps.Clone(data.Devices)
	data.Routes = maps.Clone(data.Routes)
	deviceID, hostname := r.PostForm.Get("device"), strings.ToLower(strings.TrimSpace(r.PostForm.Get("host")))
	var config *agentConfig
	var revoke string
	var err error

	switch r.PostForm.Get("action") {
	case "pipeline-save":
		a.savePipeline(w, r)
		return
	case "refresh-devices":
		http.Redirect(w, r, "/#devices", http.StatusSeeOther)
		return
	case "refresh-packages":
		http.Redirect(w, r, "/#packages", http.StatusSeeOther)
		return
	case "logout":
		delete(a.tickets, sessionID)
		http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/", MaxAge: -1, Secure: true, HttpOnly: true})
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	case "device-add":
		name := strings.TrimSpace(r.PostForm.Get("name"))
		if name == "" || len(name) > 100 {
			err = errors.New("请输入有效的设备名称")
			break
		}
		deviceID, token := secret()[:24], secret()
		data.Devices[deviceID] = device{Name: name, Hash: digest(token)}
		config = &agentConfig{Server: "https://" + a.admin, Device: deviceID, Token: token}
	case "device-approve", "device-reject":
		entry, exists := data.Devices[deviceID]
		if !exists || entry.Review != "pending" {
			err = errors.New("设备不在待审核状态")
			break
		}
		entry.Review = ""
		if r.PostForm.Get("action") == "device-reject" {
			entry.Review = "rejected"
		}
		data.Devices[deviceID] = entry
	case "device-delete":
		if entry, exists := data.Devices[deviceID]; exists {
			entry.Review = "rejected"
			data.Devices[deviceID] = entry
		}
		for host, mapping := range data.Routes {
			if mapping.Device == deviceID {
				delete(data.Routes, host)
			}
		}
		revoke = deviceID
	case "route-save":
		if !labelRE.MatchString(hostname) {
			err = errors.New("请输入一个有效的子域名标签")
			break
		}
		if entry, exists := data.Devices[deviceID]; !exists || entry.Review != "" {
			err = errors.New("设备不存在或未获批准")
			break
		}
		target := strings.TrimSpace(r.PostForm.Get("target"))
		if _, err = targetURL(target); err != nil {
			break
		}
		fullHost := hostname + "." + a.domain
		if !validDomain(fullHost) {
			err = errors.New("域名过长")
			break
		}
		data.Routes[fullHost] = route{Device: deviceID, Target: target, Revision: secret()}
	case "route-delete":
		delete(data.Routes, hostname)
	default:
		err = errors.New("未知操作")
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := a.save(data); err != nil {
		log.Printf("save state: %v", err)
		http.Error(w, "无法保存配置", http.StatusInternalServerError)
		return
	}
	if tunnel := a.tunnels[revoke]; tunnel != nil {
		delete(a.tunnels, revoke)
		go tunnel.Close()
	}
	if config != nil {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", "attachment; filename=agent.json")
		_ = json.NewEncoder(w).Encode(config)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

var views = template.Must(template.New("pages").Funcs(template.FuncMap{"packageTargets": packageTargets, "buildLabel": buildLabel}).Parse(viewsHTML))

func render(w http.ResponseWriter, name string, value page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Same-origin form submissions must retain their Origin header.
	w.Header().Set("Referrer-Policy", "same-origin")
	if err := views.ExecuteTemplate(w, name, value); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

// savePipeline runs under a.mu after the admin session and CSRF checks.
func (a *app) savePipeline(w http.ResponseWriter, r *http.Request) {
	config := pipelineSettings{
		Repo:  strings.TrimSpace(r.PostForm.Get("repo")),
		Ref:   strings.TrimSpace(r.PostForm.Get("ref")),
		Token: strings.TrimSpace(r.PostForm.Get("token")),
	}
	if config.Ref == "" {
		config.Ref = "main"
	}
	if config.Token == "" && a.build != nil && strings.EqualFold(config.Repo, a.build.repo) {
		config.Token = a.build.token
	}
	if !repoPattern.MatchString(config.Repo) || config.Token == "" || len(config.Token) > 512 ||
		len(config.Ref) > 255 || strings.ContainsAny(config.Token, " \t\r\n") ||
		strings.ContainsAny(config.Ref, " \t\r\n") {
		http.Error(w, "请填写有效的 GitHub 仓库、构建分支和令牌。更换仓库时需要重新填写令牌。", http.StatusBadRequest)
		return
	}
	data := a.data
	data.Pipeline = &config
	if err := a.save(data); err != nil {
		log.Printf("save pipeline settings: %v", err)
		http.Error(w, "无法保存流水线设置", http.StatusInternalServerError)
		return
	}
	a.build = configuredBuildService(data.Pipeline)
	http.Redirect(w, r, "/#pipeline", http.StatusSeeOther)
}
