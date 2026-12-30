package main

import (
	"log"
	"maps"
	"net/http"
	"strings"
	"time"
	"unicode"
)

// updateGuestSettings runs under a.saveMu (with a.mu unlocked) after the admin session and CSRF checks.
func (a *app) updateGuestSettings(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	data := a.data
	a.mu.RUnlock()
	revokePassword := false
	var revokeProvider string
	var revokeGuest string
	var deletedGuestName string
	switch r.PostForm.Get("action") {
	case "guest-password":
		data.DisableGuestPassword = r.PostForm.Get("enabled") != "on"
		revokePassword = data.DisableGuestPassword && !a.data.DisableGuestPassword
	case "guest-provider":
		id := r.PostForm.Get("provider")
		if _, exists := findSocialProvider(id); !exists {
			http.Error(w, "未知的登录平台", http.StatusBadRequest)
			return
		}
		old := data.Social[id]
		current := socialConfig{
			Enabled:  r.PostForm.Get("enabled") == "on",
			ClientID: strings.TrimSpace(r.PostForm.Get("client_id")), Secret: strings.TrimSpace(r.PostForm.Get("secret")),
		}
		if current.Secret == "" && current.ClientID == old.ClientID {
			current.Secret = old.Secret
		}
		if len(current.ClientID) > 512 || len(current.Secret) > 2048 ||
			strings.IndexFunc(current.ClientID, unicode.IsControl) >= 0 || strings.IndexFunc(current.Secret, unicode.IsControl) >= 0 ||
			(current.Enabled && (current.ClientID == "" || current.Secret == "")) {
			http.Error(w, "启用前请填写有效的应用 ID 和密钥", http.StatusBadRequest)
			return
		}
		data.Social = maps.Clone(data.Social)
		if data.Social == nil {
			data.Social = make(map[string]socialConfig)
		}
		data.Social[id] = current
		if old != current {
			revokeProvider = id
		}
	case "guest-approve", "guest-deny":
		id := r.PostForm.Get("guest")
		account, exists := data.Guests[id]
		if !exists {
			http.NotFound(w, r)
			return
		}
		account.Status = "approved"
		if r.PostForm.Get("action") == "guest-deny" {
			account.Status = "denied"
			revokeGuest = id
		}
		data.Guests = maps.Clone(data.Guests)
		data.Guests[id] = account
	case "guest-delete":
		id := r.PostForm.Get("guest")
		account, exists := data.Guests[id]
		if !exists {
			http.NotFound(w, r)
			return
		}
		deletedGuestName = account.Name
		data.Guests = maps.Clone(data.Guests)
		delete(data.Guests, id)
		revokeGuest = id
	}
	if data.DisableGuestPassword {
		available := false
		for _, config := range data.Social {
			available = available || config.Enabled
		}
		if !available {
			http.Error(w, "请至少保留一种访客登录方式", http.StatusBadRequest)
			return
		}
	}
	if err := a.commitState(data); err != nil {
		log.Printf("save guest authentication settings: %v", err)
		http.Error(w, "无法保存访客认证设置", http.StatusInternalServerError)
		return
	}
	switch r.PostForm.Get("action") {
	case "guest-password":
		detail := "已开启访客共享密码登录"
		if data.DisableGuestPassword {
			detail = "已关闭访客共享密码登录"
		}
		a.recordAudit("auth", "info", "更新访客策略", "管理员", "", clientIP(r), detail)
	case "guest-provider":
		id := r.PostForm.Get("provider")
		name := id
		if p, ok := findSocialProvider(id); ok {
			name = p.Name
		}
		detail := "已关闭 " + name + " 第三方登录"
		if data.Social[id].Enabled {
			detail = "已启用 " + name + " 第三方登录"
		}
		a.recordAudit("auth", "info", "配置第三方登录", "管理员", name, clientIP(r), detail)
	case "guest-approve":
		id := r.PostForm.Get("guest")
		acc := data.Guests[id]
		pName := acc.Provider
		if p, ok := findSocialProvider(acc.Provider); ok {
			pName = p.Name
		}
		a.recordAudit("auth", "info", "批准访客", "管理员", acc.Name, clientIP(r), "批准 "+pName+" 访客「"+acc.Name+"」的访问权限")
	case "guest-deny":
		id := r.PostForm.Get("guest")
		acc := data.Guests[id]
		pName := acc.Provider
		if p, ok := findSocialProvider(acc.Provider); ok {
			pName = p.Name
		}
		a.recordAudit("auth", "warn", "撤销访客", "管理员", acc.Name, clientIP(r), "拒绝或撤销 "+pName+" 访客「"+acc.Name+"」的访问权限")
	case "guest-delete":
		name := deletedGuestName
		if name == "" {
			name = r.PostForm.Get("guest")
		}
		a.recordAudit("auth", "warn", "移除访客", "管理员", name, clientIP(r), "移除访客账号「"+name+"」")
	}
	var next state
	revoked := false
	a.mu.Lock()
	if revokeProvider != "" {
		for flowID, flow := range a.socialFlows {
			if flow.Provider == revokeProvider {
				delete(a.socialFlows, flowID)
			}
		}
	}
	revokedKeys := make(map[string]struct{})
	for id, value := range a.tickets {
		if value.Scope == "admin" || value.Scope == "client:admin" {
			continue
		}
		switch {
		case revokePassword && value.GuestID == "":
			delete(a.tickets, id)
			revokedKeys[id] = struct{}{}
			revoked = true
		case revokeGuest != "" && value.GuestID == revokeGuest:
			delete(a.tickets, id)
			revokedKeys[id] = struct{}{}
			revoked = true
		case revokeProvider != "" && value.GuestID != "" && a.data.Guests[value.GuestID].Provider == revokeProvider:
			delete(a.tickets, id)
			revokedKeys[id] = struct{}{}
			revoked = true
		}
	}
	if revoked {
		next = a.data
		next.Sessions = a.snapshotSessionsLocked(time.Now())
	}
	a.mu.Unlock()
	if len(revokedKeys) > 0 {
		go a.closeSessionStreams(revokedKeys)
	}
	if revoked {
		if err := a.commitState(next); err != nil {
			log.Printf("persist sessions: %v", err)
		}
	}
	http.Redirect(w, r, "/#access", http.StatusSeeOther)
}
