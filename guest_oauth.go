package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"log"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const socialCookie = "__Host-tunnelmx-oauth"
const socialLifetime = 10 * time.Minute

type socialConfig struct {
	Enabled          bool
	ClientID, Secret string
}

type guestAccount struct {
	Provider, ClientID, Name, Status string
}

type socialFlow struct {
	Provider, BrowserHash, Host, Next, Revision, Verifier string
	ClientCallback, ClientState                           string
	Config                                                socialConfig
	Expires                                               time.Time
}

type socialOption struct {
	ID, Name, Callback, ClientID, DocURL string
	Enabled, HasSecret                   bool
}

type guestRow struct {
	ID, Provider, Name, Status string
}

func callbackPath(id string) string {
	return internal + "oauth/" + id + "/callback"
}

func (a *app) guestMethods(includeDisabled bool) []socialOption {
	var methods []socialOption
	for _, provider := range socialProviders {
		value := a.data.Social[provider.ID]
		if includeDisabled || value.Enabled {
			methods = append(methods, socialOption{
				ID: provider.ID, Name: provider.Name, Callback: "https://" + a.admin + callbackPath(provider.ID),
				ClientID: value.ClientID, DocURL: provider.DocURL, Enabled: value.Enabled, HasSecret: value.Secret != "",
			})
		}
	}
	return methods
}

func (a *app) guestAllowed(id string) bool {
	account, ok := a.data.Guests[id]
	if !ok || account.Status != "approved" {
		return false
	}
	config := a.data.Social[account.Provider]
	return config.Enabled && config.ClientID == account.ClientID
}

func (a *app) oauth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, action, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, internal+"oauth/"), "/")
	provider, exists := findSocialProvider(id)
	if !ok || !exists {
		http.NotFound(w, r)
		return
	}
	switch action {
	case "start":
		a.oauthStart(w, r, provider)
	case "callback":
		a.oauthCallback(w, r, provider)
	default:
		http.NotFound(w, r)
	}
}

func (a *app) oauthStart(w http.ResponseWriter, r *http.Request, provider socialProvider) {
	if !a.oauthLimiter.allow(r) {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "登录请求过多，请稍后重试", http.StatusTooManyRequests)
		return
	}
	host := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("host")))
	next := returnPath(r.URL.Query().Get("next"))
	clientCallback := strings.TrimSpace(r.URL.Query().Get("client_callback"))
	clientState := strings.TrimSpace(r.URL.Query().Get("client_state"))
	isClientAuth := clientCallback != ""
	if isClientAuth {
		if _, ok := validClientCallback(clientCallback); !ok || !validHex(clientState, 64) {
			http.Error(w, "客户端回调参数无效", http.StatusBadRequest)
			return
		}
	}
	browser := secret()
	if cookie, err := r.Cookie(socialCookie); err == nil && validHex(cookie.Value, 64) {
		browser = cookie.Value
	}
	a.mu.Lock()
	mapping, exists := a.data.Routes[host]
	config := a.data.Social[provider.ID]
	if !config.Enabled || (!isClientAuth && !exists) {
		a.mu.Unlock()
		http.NotFound(w, r)
		return
	}
	now := time.Now()
	for id, flow := range a.socialFlows {
		if !now.Before(flow.Expires) {
			delete(a.socialFlows, id)
		}
	}
	for len(a.socialFlows) >= 512 {
		var oldestID string
		var oldestExp time.Time
		for id, flow := range a.socialFlows {
			if oldestID == "" || flow.Expires.Before(oldestExp) {
				oldestID = id
				oldestExp = flow.Expires
			}
		}
		if oldestID == "" {
			break
		}
		delete(a.socialFlows, oldestID)
	}
	id, verifier := secret(), ""
	if provider.PKCE {
		verifier = secret()
	}
	revision := mapping.Revision
	if isClientAuth {
		revision = ""
	}
	a.socialFlows[id] = socialFlow{
		Provider: provider.ID, BrowserHash: digest(browser), Host: host, Next: next, Revision: revision,
		ClientCallback: clientCallback, ClientState: clientState,
		Verifier: verifier, Config: config, Expires: now.Add(socialLifetime),
	}
	a.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: socialCookie, Value: browser, Path: "/", MaxAge: int(socialLifetime.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	query := url.Values{"client_id": {config.ClientID}, "redirect_uri": {"https://" + hostWithPort(a.admin, r.Host) + callbackPath(provider.ID)},
		"response_type": {"code"}, "state": {id}}
	if provider.Scope != "" {
		query.Set("scope", provider.Scope)
	}
	if provider.ID == "wechat" {
		query.Del("client_id")
		query.Set("appid", config.ClientID)
	}
	if provider.PKCE {
		challenge := sha256.Sum256([]byte(verifier))
		query.Set("code_challenge", base64.RawURLEncoding.EncodeToString(challenge[:]))
		query.Set("code_challenge_method", "S256")
	}
	destination := provider.Authorize + "?" + query.Encode()
	if provider.ID == "wechat" {
		destination += "#wechat_redirect"
	}
	http.Redirect(w, r, destination, http.StatusSeeOther)
}

func (a *app) oauthCallback(w http.ResponseWriter, r *http.Request, provider socialProvider) {
	cookie, err := r.Cookie(socialCookie)
	if err != nil {
		http.Error(w, "登录会话已失效，请重新发起", http.StatusForbidden)
		return
	}
	id := r.URL.Query().Get("state")
	a.mu.Lock()
	flow, exists := a.socialFlows[id]
	valid := exists && flow.Provider == provider.ID && time.Now().Before(flow.Expires) &&
		subtle.ConstantTimeCompare([]byte(flow.BrowserHash), []byte(digest(cookie.Value))) == 1 &&
		a.data.Social[provider.ID] == flow.Config
	if valid {
		delete(a.socialFlows, id)
	}
	a.mu.Unlock()
	if !valid {
		http.Error(w, "登录会话已失效，请重新发起", http.StatusForbidden)
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" || len(code) > 4096 || r.URL.Query().Has("error") {
		http.Error(w, "第三方授权未完成", http.StatusBadRequest)
		return
	}
	identity, err := provider.identity(r.Context(), a.oauthClient, flow.Config, "https://"+hostWithPort(a.admin, r.Host)+callbackPath(provider.ID), code, flow.Verifier)
	if err != nil || identity.Subject == "" || len(identity.Subject) > 512 ||
		!utf8.ValidString(identity.Subject) || strings.IndexFunc(identity.Subject, unicode.IsControl) >= 0 {
		log.Printf("oauth %s callback failed: %v", provider.ID, err)
		a.recordAudit("auth", "warn", "授权失败", "访客", flow.Host, clientIP(r), "通过 "+provider.Name+" 身份校验失败（目标 "+flow.Host+"）")
		http.Error(w, "无法验证第三方身份，请重试或联系管理员", http.StatusBadGateway)
		return
	}
	a.finishOAuth(w, r, flow, identity)
}

func (a *app) finishOAuth(w http.ResponseWriter, r *http.Request, flow socialFlow, identity oauthIdentity) {
	key := digest(flow.Provider + "\x00" + flow.Config.ClientID + "\x00" + identity.Subject)
	isClientAuth := flow.ClientCallback != ""
	retryURL := internal + "visit?" + (url.Values{"host": {flow.Host}, "next": {flow.Next}}).Encode()
	if isClientAuth {
		retryURL = internal + "client-auth?" + (url.Values{
			"host": {flow.Host}, "callback": {flow.ClientCallback}, "state": {flow.ClientState},
		}).Encode()
	}
	displayHost := flow.Host
	if displayHost == "" && isClientAuth {
		displayHost = "客户端认证"
	}
	providerLabel := flow.Provider
	if p, ok := findSocialProvider(flow.Provider); ok {
		providerLabel = p.Name
	}
	a.mu.Lock()
	if a.data.Social[flow.Provider] != flow.Config || (!isClientAuth && a.data.Routes[flow.Host].Revision != flow.Revision) {
		a.mu.Unlock()
		http.Error(w, "访问设置已变更，请重新登录", http.StatusForbidden)
		return
	}
	account, exists := a.data.Guests[key]
	if exists {
		if !a.guestAllowed(key) {
			a.mu.Unlock()
			message := "账号等待管理员审批"
			if account.Status == "denied" {
				message = "账号未获访问授权"
				a.recordAudit("auth", "warn", "访问被拒", account.Name, displayHost, clientIP(r), providerLabel+" 账号未获访问授权，拒绝访问 "+displayHost)
			}
			render(w, "guest-status", page{SetupError: message, GuestReference: key[:12], Hostname: displayHost, GuestRetry: retryURL})
			return
		}
		if isClientAuth {
			grant := a.issueGrantWithActorLocked("grant:client", 60*time.Second, key, account.Name)
			a.mu.Unlock()
			a.recordAudit("auth", "info", "客户端登录", account.Name, displayHost, clientIP(r), "通过 "+providerLabel+" 登录 TCP 客户端（目标 "+displayHost+"）")
			redirectClientAuth(w, r, a.admin, flow.ClientCallback, flow.ClientState, grant)
			return
		}
		grant := a.issueGrantLocked("grant:"+flow.Revision, 45*time.Second, key)
		a.mu.Unlock()
		a.recordAudit("auth", "info", "第三方登录", account.Name, flow.Host, clientIP(r), "通过 "+providerLabel+" 登录并访问 "+flow.Host)
		redirectGuest(w, r, flow.Host, flow.Next, grant)
		return
	}
	a.mu.Unlock()

	a.saveMu.Lock()
	a.mu.RLock()
	if a.data.Social[flow.Provider] != flow.Config || (!isClientAuth && a.data.Routes[flow.Host].Revision != flow.Revision) {
		a.mu.RUnlock()
		a.saveMu.Unlock()
		http.Error(w, "访问设置已变更，请重新登录", http.StatusForbidden)
		return
	}
	account, exists = a.data.Guests[key]
	var data state
	if !exists {
		if len(a.data.Guests) >= 1000 {
			a.mu.RUnlock()
			a.saveMu.Unlock()
			http.Error(w, "访客登记已满，请联系管理员", http.StatusTooManyRequests)
			return
		}
		name := strings.TrimSpace(identity.Name)
		if name == "" || len(name) > 160 || !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
			name = "账号 " + key[:12]
		}
		account = guestAccount{Provider: flow.Provider, ClientID: flow.Config.ClientID, Name: name, Status: "pending"}
		data = a.data
		data.Guests = maps.Clone(data.Guests)
		if data.Guests == nil {
			data.Guests = make(map[string]guestAccount)
		}
		data.Guests[key] = account
	}
	a.mu.RUnlock()
	if !exists {
		if err := a.commitState(data); err != nil {
			a.saveMu.Unlock()
			http.Error(w, "无法登记访客，请联系管理员", http.StatusInternalServerError)
			return
		}
		a.recordAudit("auth", "info", "访客登记", account.Name, displayHost, clientIP(r), "通过 "+providerLabel+" 首次登录（目标 "+displayHost+"），等待管理员审批")
		a.notifyEvent("pending_review", "TunnelMX 新访客待审核", providerLabel+" 访客「"+account.Name+"」（来源 "+clientIP(r)+"）申请访问 "+displayHost+"，请前往后台审批")
	}
	a.saveMu.Unlock()

	a.mu.Lock()
	if a.data.Social[flow.Provider] != flow.Config || (!isClientAuth && a.data.Routes[flow.Host].Revision != flow.Revision) {
		a.mu.Unlock()
		http.Error(w, "访问设置已变更，请重新登录", http.StatusForbidden)
		return
	}
	account = a.data.Guests[key]
	if !a.guestAllowed(key) {
		a.mu.Unlock()
		message := "账号等待管理员审批"
		if account.Status == "denied" {
			message = "账号未获访问授权"
		}
		render(w, "guest-status", page{SetupError: message, GuestReference: key[:12], Hostname: displayHost, GuestRetry: retryURL})
		return
	}
	if isClientAuth {
		grant := a.issueGrantWithActorLocked("grant:client", 60*time.Second, key, account.Name)
		a.mu.Unlock()
		a.recordAudit("auth", "info", "客户端登录", account.Name, displayHost, clientIP(r), "通过 "+providerLabel+" 登录 TCP 客户端（目标 "+displayHost+"）")
		redirectClientAuth(w, r, a.admin, flow.ClientCallback, flow.ClientState, grant)
		return
	}
	grant := a.issueGrantLocked("grant:"+flow.Revision, 45*time.Second, key)
	a.mu.Unlock()
	redirectGuest(w, r, flow.Host, flow.Next, grant)
}
