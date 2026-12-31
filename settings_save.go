package main

import (
	"fmt"
	"log"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func (a *app) validateOptionalPasswordChange(w http.ResponseWriter, r *http.Request, sessionID, target string) (newHash, prevAdminHash, prevViewerHash string, changed, ok bool) {
	current := r.PostForm.Get("current_password")
	replacement := r.PostForm.Get("new_password")
	confirm := r.PostForm.Get("confirm_password")
	if current == "" && replacement == "" && confirm == "" {
		return "", "", "", false, true
	}
	if current == "" || replacement == "" || confirm == "" {
		http.Error(w, "修改密码时请完整填写当前密码与新密码", http.StatusBadRequest)
		return "", "", "", false, false
	}
	replacementDigest, valid := passwordDigest(replacement)
	confirmation, confirmed := passwordDigest(confirm)
	if !valid || !confirmed || replacementDigest != confirmation {
		http.Error(w, "两次输入的新密码需一致，且长度为 10–32 字节", http.StatusBadRequest)
		return "", "", "", false, false
	}
	select {
	case a.loginSlots <- struct{}{}:
		defer func() { <-a.loginSlots }()
	default:
		http.Error(w, "请稍后重试", http.StatusTooManyRequests)
		return "", "", "", false, false
	}
	a.mu.RLock()
	adminHash, viewerHash := a.data.AdminHash, a.data.ViewerHash
	signedIn := a.valid(sessionID, "admin", false)
	a.mu.RUnlock()
	if !signedIn {
		http.Error(w, "当前管理员密码不正确或会话已失效", http.StatusUnauthorized)
		return "", "", "", false, false
	}
	verified, _ := a.verifyAuthCredential("change:admin", adminHash, current)
	if !verified {
		pwLabel := "管理员"
		if target == "viewer" {
			pwLabel = "访客"
		}
		a.recordAudit("auth", "warn", "改密失败", "管理员", "", clientIP(r), "修改"+pwLabel+"密码失败：当前密码校验未通过")
		http.Error(w, "当前管理员密码不正确或会话已失效", http.StatusUnauthorized)
		return "", "", "", false, false
	}
	previousHash := viewerHash
	if target == "admin" {
		previousHash = adminHash
	}
	if passwordHashDigest(previousHash, replacementDigest) || (legacyPassword(previousHash) && verifyPassword(previousHash, replacement)) {
		http.Error(w, "新密码需与此账号的当前密码不同", http.StatusBadRequest)
		return "", "", "", false, false
	}
	return hashPassword(replacementDigest), adminHash, viewerHash, true, true
}

func parseBruteForceForm(r *http.Request) (bruteForceSettings, string) {
	maxFailures, err := strconv.Atoi(strings.TrimSpace(r.PostForm.Get("max_failures")))
	if err != nil || maxFailures < 3 || maxFailures > 50 {
		return bruteForceSettings{}, "失败次数阈值需为 3–50 次"
	}
	windowMins, err := strconv.Atoi(strings.TrimSpace(r.PostForm.Get("window_mins")))
	if err != nil || windowMins < 1 || windowMins > 1440 {
		return bruteForceSettings{}, "统计窗口需为 1–1440 分钟"
	}
	lockMins, err := strconv.Atoi(strings.TrimSpace(r.PostForm.Get("lock_minutes")))
	if err != nil || lockMins < 1 || lockMins > 10080 {
		return bruteForceSettings{}, "封禁时长需为 1–10080 分钟"
	}
	return bruteForceSettings{
		Enabled:      r.PostForm.Get("enabled") == "on",
		MaxFailures:  maxFailures,
		WindowMins:   windowMins,
		LockMinutes:  lockMins,
		ProtectGuest: r.PostForm.Get("protect_guest") == "on",
	}, ""
}

func (a *app) saveSecuritySettings(w http.ResponseWriter, r *http.Request, sessionID string) {
	cfg, errMsg := parseBruteForceForm(r)
	if errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	}
	a.mu.RLock()
	previewNotify := a.effectiveNotifySettings()
	a.mu.RUnlock()
	if _, errMsg := parseNotifyForm(r, previewNotify); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	}
	newHash, adminHash, viewerHash, pwChanged, ok := a.validateOptionalPasswordChange(w, r, sessionID, "admin")
	if !ok {
		return
	}

	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	a.mu.RLock()
	validSession := a.valid(sessionID, "admin", false)
	if pwChanged {
		validSession = validSession && adminHash == a.data.AdminHash && viewerHash == a.data.ViewerHash
	}
	prevCfg := a.effectiveBruteForceSettings()
	prevNotify := a.effectiveNotifySettings()
	data := a.data
	a.mu.RUnlock()
	if !validSession {
		if pwChanged {
			http.Error(w, "密码已变更，请重新登录", http.StatusConflict)
		} else {
			http.Error(w, "会话已失效", http.StatusForbidden)
		}
		return
	}

	nextNotify, errMsg := parseNotifyForm(r, prevNotify)
	if errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	}

	data.BruteForce = &cfg
	data.Notify = &nextNotify
	if pwChanged {
		data.Sessions = nil
		data.AdminHash = newHash
		if err := a.writeStateFile(data); err != nil {
			log.Printf("save security settings: %v", err)
			http.Error(w, "无法保存安全设置", http.StatusInternalServerError)
			return
		}
		a.mu.Lock()
		a.data = data
		clear(a.tickets)
		clear(a.authChallenges)
		a.mu.Unlock()
		go a.closeAllClientSessionStreams()
		id := a.issueSession("admin", loginLifetime, "")
		setSession(w, id)
	} else {
		if err := a.commitState(data); err != nil {
			log.Printf("save security settings: %v", err)
			http.Error(w, "无法保存安全设置", http.StatusInternalServerError)
			return
		}
	}

	if !cfg.Enabled {
		a.brute.clearAll()
	}
	if cfg != prevCfg {
		detail := "已关闭登录防爆破"
		if cfg.Enabled {
			detail = fmt.Sprintf("已开启登录防爆破（%d 分钟内失败 %d 次封禁 %d 分钟）", cfg.WindowMins, cfg.MaxFailures, cfg.LockMinutes)
		}
		a.recordAudit("system", "info", "更新防爆破", "管理员", "", clientIP(r), detail)
	}
	if nextNotify != prevNotify {
		detail := "已关闭事件通知"
		if nextNotify.Enabled {
			ch := "Bark"
			if nextNotify.Channel == "webhook" {
				ch = "Webhook"
			}
			detail = fmt.Sprintf("已开启 %s 事件通知（%s，离线延迟 %d 分钟）", ch, maskNotifyURL(nextNotify.URL), nextNotify.OfflineDelayMins)
		}
		a.recordAudit("system", "info", "更新通知", "管理员", maskNotifyURL(nextNotify.URL), clientIP(r), detail)
	}
	if pwChanged {
		a.recordAudit("auth", "info", "修改密码", "管理员", "", clientIP(r), "已更新管理员密码，并吊销原有会话")
		http.Redirect(w, r, "/?sec=saved_password#security", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/?sec=saved#security", http.StatusSeeOther)
}

func buildAccessSocialMap(r *http.Request, existing map[string]socialConfig) (map[string]socialConfig, []string, bool, string) {
	disableGuestPassword := r.PostForm.Get("guest_password_enabled") != "on"
	next := maps.Clone(existing)
	if next == nil {
		next = make(map[string]socialConfig)
	}
	var changedProviders []string
	anySocialEnabled := false
	for _, provider := range socialProviders {
		id := provider.ID
		old := existing[id]
		current := socialConfig{
			Enabled:  r.PostForm.Get("provider_"+id+"_enabled") == "on",
			ClientID: strings.TrimSpace(r.PostForm.Get("provider_" + id + "_client_id")),
			Secret:   strings.TrimSpace(r.PostForm.Get("provider_" + id + "_secret")),
		}
		if current.Secret == "" && current.ClientID == old.ClientID {
			current.Secret = old.Secret
		}
		if len(current.ClientID) > 512 || len(current.Secret) > 2048 ||
			strings.IndexFunc(current.ClientID, unicode.IsControl) >= 0 || strings.IndexFunc(current.Secret, unicode.IsControl) >= 0 ||
			(current.Enabled && (current.ClientID == "" || current.Secret == "")) {
			return nil, nil, false, provider.Name + " 启用前请填写有效的应用 ID 和密钥"
		}
		if current.Enabled {
			anySocialEnabled = true
		}
		next[id] = current
		if old != current {
			changedProviders = append(changedProviders, id)
		}
	}
	if disableGuestPassword && !anySocialEnabled {
		return nil, nil, false, "请至少保留一种访客登录方式"
	}
	return next, changedProviders, disableGuestPassword, ""
}

func (a *app) saveAccessSettings(w http.ResponseWriter, r *http.Request, sessionID string) {
	a.mu.RLock()
	previewSocial := maps.Clone(a.data.Social)
	a.mu.RUnlock()
	if _, _, _, errMsg := buildAccessSocialMap(r, previewSocial); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	}
	newHash, adminHash, viewerHash, pwChanged, ok := a.validateOptionalPasswordChange(w, r, sessionID, "viewer")
	if !ok {
		return
	}

	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	a.mu.RLock()
	validSession := a.valid(sessionID, "admin", false)
	if pwChanged {
		validSession = validSession && adminHash == a.data.AdminHash && viewerHash == a.data.ViewerHash
	}
	data := a.data
	a.mu.RUnlock()
	if !validSession {
		if pwChanged {
			http.Error(w, "密码已变更，请重新登录", http.StatusConflict)
		} else {
			http.Error(w, "会话已失效", http.StatusForbidden)
		}
		return
	}

	nextSocial, changedProviders, disableGuestPassword, errMsg := buildAccessSocialMap(r, data.Social)
	if errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	}
	prevDisableGuestPassword := data.DisableGuestPassword
	revokePassword := disableGuestPassword && !prevDisableGuestPassword
	data.DisableGuestPassword = disableGuestPassword
	data.Social = nextSocial

	changedProviderSet := make(map[string]struct{}, len(changedProviders))
	for _, id := range changedProviders {
		changedProviderSet[id] = struct{}{}
	}

	if pwChanged {
		data.Sessions = nil
		data.ViewerHash = newHash
		if err := a.writeStateFile(data); err != nil {
			log.Printf("save access settings: %v", err)
			http.Error(w, "无法保存访客认证设置", http.StatusInternalServerError)
			return
		}
		a.mu.Lock()
		a.data = data
		clear(a.tickets)
		clear(a.authChallenges)
		if len(changedProviderSet) > 0 {
			for flowID, flow := range a.socialFlows {
				if _, ok := changedProviderSet[flow.Provider]; ok {
					delete(a.socialFlows, flowID)
				}
			}
		}
		a.mu.Unlock()
		go a.closeAllClientSessionStreams()
		id := a.issueSession("admin", loginLifetime, "")
		setSession(w, id)
	} else {
		if err := a.commitState(data); err != nil {
			log.Printf("save access settings: %v", err)
			http.Error(w, "无法保存访客认证设置", http.StatusInternalServerError)
			return
		}
		var next state
		revoked := false
		revokedKeys := make(map[string]struct{})
		a.mu.Lock()
		if len(changedProviderSet) > 0 {
			for flowID, flow := range a.socialFlows {
				if _, ok := changedProviderSet[flow.Provider]; ok {
					delete(a.socialFlows, flowID)
				}
			}
		}
		if revokePassword || len(changedProviderSet) > 0 {
			for id, value := range a.tickets {
				if value.Scope == "admin" || value.Scope == "client:admin" {
					continue
				}
				if revokePassword && value.GuestID == "" {
					delete(a.tickets, id)
					revokedKeys[id] = struct{}{}
					revoked = true
					continue
				}
				if value.GuestID != "" {
					if _, hit := changedProviderSet[a.data.Guests[value.GuestID].Provider]; hit {
						delete(a.tickets, id)
						revokedKeys[id] = struct{}{}
						revoked = true
					}
				}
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
	}

	if disableGuestPassword != prevDisableGuestPassword {
		detail := "已开启访客共享密码登录"
		if disableGuestPassword {
			detail = "已关闭访客共享密码登录"
		}
		a.recordAudit("auth", "info", "更新访客策略", "管理员", "", clientIP(r), detail)
	}
	for _, id := range changedProviders {
		name := id
		if p, found := findSocialProvider(id); found {
			name = p.Name
		}
		detail := "已关闭 " + name + " 第三方登录"
		if nextSocial[id].Enabled {
			detail = "已启用 " + name + " 第三方登录"
		}
		a.recordAudit("auth", "info", "配置第三方登录", "管理员", name, clientIP(r), detail)
	}
	if pwChanged {
		a.recordAudit("auth", "info", "修改密码", "管理员", "", clientIP(r), "已更新访客密码，并吊销原有会话")
		http.Redirect(w, r, "/?access=saved_password#access", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/?access=saved#access", http.StatusSeeOther)
}
