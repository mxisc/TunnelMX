package main

import (
	"bytes"
	"crypto/subtle"
	"errors"
	"html/template"
	"log"
	"maps"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

type deviceRow struct {
	ID, Name, Review, Version, Platform, UpdateStatus string
	PeerIP, Uptime, LastOffline                       string
	ActiveConns                                       int
	Online, Paused                                    bool
	Routes                                            []routeRow
}

type routeRow struct {
	Name, DisplayName, Hostname, Device, DeviceID, Target, Token string
	Online, Paused, RoutePaused, DevicePaused, IsTCP             bool
}

type page struct {
	PanelError, ErrorSection                            string
	LegacyPassword, AdminLegacyPassword                 bool
	AuthSalt, AuthNonce, ViewerAuthNonce                string
	RestoreAuthNonce                                    string
	AdminAuthSalt, AdminAuthNonce                       string
	LoginError, AdminLoginError                        string
	AdminLoginOpen                                     bool
	ClientCallback, ClientState                        string
	GuestPassword                                      bool
	GuestMethods                                       []socialOption
	Guests                                             []guestRow
	GuestNext, GuestRetry, GuestReference              string
	SetupAdmin, SetupDomain, SetupError, SetupLoginURL string
	BuildReady                                         bool
	PasswordUpdated                                    string
	BuildRepo, BuildRef, BuildAccelerator              string
	Builds                                             []buildRow
	CurrentVersion, CurrentPlatform                    string
	UpdateEnabled, UpdateAutoCheck, UpdateAllowServer  bool
	UpdateInterval                                     int
	UpdateChannel, UpdatePublicKey                     string
	UpdateProxy, UpdateNotice, SecurityNotice, AccessNotice string
	BruteEnabled, BruteProtectGuest                     bool
	BruteMaxFailures, BruteWindowMins, BruteLockMinutes int
	BlockedIPs                                          []bruteBlockedRow
	NotifyEnabled, NotifyDeviceOffline                  bool
	NotifyPendingReview, NotifyBruteBan                 bool
	NotifyChannel, NotifyURLMasked                      string
	NotifyHasURL                                        bool
	NotifyOfflineDelay                                  int
	UpdateLatestVersion, UpdateLatestNotes             string
	UpdateCheckedAt, UpdateLastError                   string
	UpdatePlatforms                                    []string
	UpdateServerReady                                  bool
	UpdateAvailable                                    bool
	Online, Pending, Approved, Rejected                int
	Paused, Connected, TCPRoutes, WebRoutes            int
	PendingGuests, EnabledMethods, OutdatedDevices     int
	Hostname, CSRF, Domain, PreconnectOrigin           string
	Devices                                            []deviceRow
	Routes                                             []routeRow
	AuditLogs                                          []auditRow
}

func (a *app) panel(w http.ResponseWriter, r *http.Request) {
	failure, _ := r.Context().Value(browserErrorKey{}).(browserError)
	id := readSession(r)
	a.mu.RLock()
	signedIn := a.valid(id, "admin", false)
	adminHash := a.data.AdminHash
	a.mu.RUnlock()

	if r.Method == http.MethodGet && r.URL.Query().Get("fragment") == "package-jobs" {
		if !signedIn {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		a.mu.RLock()
		jobs, service := maps.Clone(a.data.Builds), a.build
		a.mu.RUnlock()
		render(w, "package-jobs", page{CSRF: digest(id), Builds: buildRows(r.Context(), jobs, service)})
		return
	}

	if r.Method == http.MethodGet && !signedIn {
		nonce, salt := a.issueChallenge("login:admin", adminHash, loginChallengeLifetime)
		renderStatus(w, "login", page{LoginError: failure.message, LegacyPassword: legacyPassword(adminHash), AuthSalt: salt, AuthNonce: nonce}, failure.status)
		return
	}
	if r.Method == http.MethodGet {
		a.ensureUpdateCheckAsync()
		a.mu.Lock()
		changeNonce, changeSalt := a.issueChallengeLocked("change:admin", adminHash, loginLifetime)
		viewerNonce, _ := a.issueChallengeLocked("change:admin", adminHash, loginLifetime)
		restoreNonce, _ := a.issueChallengeLocked("change:admin", adminHash, loginLifetime)
		view := page{
			PanelError: failure.message, ErrorSection: failure.section,
			LegacyPassword:   legacyPassword(adminHash),
			AuthSalt:         changeSalt,
			AuthNonce:        changeNonce,
			ViewerAuthNonce:  viewerNonce,
			RestoreAuthNonce: restoreNonce,
			CSRF:             digest(id),
			Domain:           a.domain,
			PasswordUpdated:  r.URL.Query().Get("password"),
			CurrentVersion:   appVersion,
			CurrentPlatform:  currentPlatformKey(),
			UpdateNotice:     r.URL.Query().Get("update"),
			SecurityNotice:   r.URL.Query().Get("sec"),
			AccessNotice:     r.URL.Query().Get("access"),
		}
		now := time.Now()
		for key, value := range a.data.Devices {
			tunnel := a.tunnels[key]
			online := tunnel != nil && tunnel.session != nil && !tunnel.session.IsClosed()
			var ver, plat, upStatus, peerIP, uptime, lastOffline string
			var activeConns int
			if online {
				ver, plat, upStatus = tunnel.version, tunnel.platform, tunnel.lastUpdateNotice
				peerIP = tunnel.peerIP
				activeConns = tunnel.activeConnCount()
				if !tunnel.connectedAt.IsZero() {
					uptime = formatCompactDuration(now.Sub(tunnel.connectedAt))
				}
			} else if lastSeen, ok := a.deviceLastSeen[key]; ok && !lastSeen.IsZero() {
				lastOffline = formatLastOffline(now, lastSeen)
			}
			view.Devices = append(view.Devices, deviceRow{
				ID: key, Name: value.Name, Review: value.Review,
				Version: ver, Platform: plat, UpdateStatus: upStatus,
				PeerIP: peerIP, Uptime: uptime, LastOffline: lastOffline,
				ActiveConns: activeConns,
				Online: online, Paused: value.Paused,
			})
			if online {
				view.Connected++
				if !value.Paused {
					view.Online++
				}
			}
			switch value.Review {
			case "":
				view.Approved++
				if value.Paused {
					view.Paused++
				}
			case "pending":
				view.Pending++
			case "rejected":
				view.Rejected++
			}
		}
		for key, value := range a.data.Routes {
			dev := a.data.Devices[value.Device]
			tunnel := a.tunnels[value.Device]
			online := tunnel != nil && tunnel.session != nil && !tunnel.session.IsClosed()
			isTCP := strings.HasPrefix(value.Target, "tcp://")
			if isTCP {
				view.TCPRoutes++
			} else {
				view.WebRoutes++
			}
			displayName := value.Name
			if displayName == "" {
				displayName, _, _ = strings.Cut(key, ".")
			}
			view.Routes = append(view.Routes, routeRow{
				Name:         value.Name,
				DisplayName:  displayName,
				Hostname:     key,
				Device:       dev.Name,
				DeviceID:     value.Device,
				Target:       value.Target,
				Token:        value.Token,
				Online:       online,
				Paused:       value.Paused || dev.Paused,
				RoutePaused:  value.Paused,
				DevicePaused: dev.Paused,
				IsTCP:        isTCP,
			})
		}
		view.GuestPassword = !a.data.DisableGuestPassword
		if view.GuestPassword {
			view.EnabledMethods++
		}
		view.GuestMethods = a.guestMethods(true)
		for _, method := range view.GuestMethods {
			if method.Enabled {
				view.EnabledMethods++
			}
		}
		for key, account := range a.data.Guests {
			if provider, ok := findSocialProvider(account.Provider); ok {
				view.Guests = append(view.Guests, guestRow{key, provider.Name, account.Name, account.Status})
				if account.Status == "pending" {
					view.PendingGuests++
				}
			}
		}
		jobs := maps.Clone(a.data.Builds)
		service := a.build
		uCfg := a.effectiveUpdateSettings()
		uCache := a.updateState
		bfCfg := a.effectiveBruteForceSettings()
		nCfg := a.effectiveNotifySettings()
		a.mu.Unlock()
		view.BruteEnabled = bfCfg.Enabled
		view.BruteProtectGuest = bfCfg.ProtectGuest
		view.BruteMaxFailures = bfCfg.MaxFailures
		view.BruteWindowMins = bfCfg.WindowMins
		view.BruteLockMinutes = bfCfg.LockMinutes
		view.BlockedIPs = a.brute.snapshotBlocked()
		view.NotifyEnabled = nCfg.Enabled
		view.NotifyChannel = nCfg.Channel
		view.NotifyHasURL = nCfg.URL != ""
		view.NotifyURLMasked = maskNotifyURL(nCfg.URL)
		view.NotifyDeviceOffline = nCfg.OnDeviceOffline
		view.NotifyOfflineDelay = nCfg.OfflineDelayMins
		view.NotifyPendingReview = nCfg.OnPendingReview
		view.NotifyBruteBan = nCfg.OnBruteBan
		view.UpdateEnabled = uCfg.Enabled
		view.AuditLogs = a.audit.snapshotRows()
		view.UpdateAutoCheck = uCfg.AutoCheck
		view.UpdateAllowServer = uCfg.AllowServerUpdate
		view.UpdateInterval = uCfg.CheckIntervalMins
		view.UpdateChannel = uCfg.Channel
		view.UpdatePublicKey = uCfg.PublicKey
		view.UpdateProxy = acceleratorBaseURL(uCfg.DownloadProxy)
		if !uCache.CheckedAt.IsZero() {
			view.UpdateCheckedAt = uCache.CheckedAt.UTC().Format("2006-01-02 15:04 UTC")
		}
		view.UpdateLastError = uCache.LastError
		if uCache.Manifest != nil {
			view.UpdateLatestVersion = uCache.Manifest.Version
			view.UpdateLatestNotes = uCache.Manifest.Notes
			view.UpdateAvailable = view.UpdateLatestVersion != "" && view.UpdateLatestVersion != appVersion
			for plat := range uCache.Manifest.Artifacts {
				view.UpdatePlatforms = append(view.UpdatePlatforms, plat)
			}
			sort.Strings(view.UpdatePlatforms)
			_, hasServerArt := uCache.Manifest.Artifacts[currentPlatformKey()]
			view.UpdateServerReady = uCfg.Enabled && uCfg.AllowServerUpdate && hasServerArt && uCache.Manifest.Version != "" && uCache.Manifest.Version != appVersion
		}
		if view.UpdateLatestVersion != "" {
			for _, d := range view.Devices {
				if d.Review == "" && d.Online && d.Version != "" && d.Version != view.UpdateLatestVersion {
					view.OutdatedDevices++
				}
			}
		}
		view.BuildRef = "main"
		if service != nil {
			view.BuildReady, view.BuildRepo, view.BuildRef, view.BuildAccelerator = true, service.repo, service.ref, service.accelerator
		}
		if r.URL.Query().Get("sync") == "packages" {
			view.Builds = buildRows(r.Context(), jobs, service)
		} else {
			view.Builds = cachedBuildRows(jobs, service)
		}
		guestRank := func(status string) int {
			switch status {
			case "pending":
				return 0
			case "approved":
				return 1
			default:
				return 2
			}
		}
		sort.Slice(view.Guests, func(i, j int) bool {
			ri, rj := guestRank(view.Guests[i].Status), guestRank(view.Guests[j].Status)
			if ri != rj {
				return ri < rj
			}
			if view.Guests[i].Name != view.Guests[j].Name {
				return view.Guests[i].Name < view.Guests[j].Name
			}
			return view.Guests[i].ID < view.Guests[j].ID
		})
		deviceRank := func(d deviceRow) int {
			switch {
			case d.Review == "pending":
				return 0
			case d.Review == "" && d.Online && !d.Paused:
				return 1
			case d.Review == "" && d.Paused:
				return 2
			case d.Review == "":
				return 3
			default:
				return 4
			}
		}
		sort.Slice(view.Devices, func(i, j int) bool {
			ri, rj := deviceRank(view.Devices[i]), deviceRank(view.Devices[j])
			if ri != rj {
				return ri < rj
			}
			if view.Devices[i].Name != view.Devices[j].Name {
				return view.Devices[i].Name < view.Devices[j].Name
			}
			return view.Devices[i].ID < view.Devices[j].ID
		})
		sort.Slice(view.Routes, func(i, j int) bool { return view.Routes[i].Hostname < view.Routes[j].Hostname })
		routesByDevice := make(map[string][]routeRow, len(view.Devices))
		for _, rt := range view.Routes {
			routesByDevice[rt.DeviceID] = append(routesByDevice[rt.DeviceID], rt)
		}
		for i := range view.Devices {
			view.Devices[i].Routes = routesByDevice[view.Devices[i].ID]
		}
		if failure.section == "packages" && r.PostForm.Get("action") == "pipeline-save" {
			view.BuildRepo = r.PostForm.Get("repo")
			view.BuildRef = r.PostForm.Get("ref")
			view.BuildAccelerator = r.PostForm.Get("accelerator")
		}
		renderStatus(w, "panel", view, failure.status)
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
		if r.PostForm.Get("action") == "logout" {
			http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/", MaxAge: -1, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if !r.PostForm.Has("password") && (r.PostForm.Has("action") || r.PostForm.Has("csrf")) {
			nonce, salt := a.issueChallenge("login:admin", adminHash, loginChallengeLifetime)
			renderStatus(w, "login", page{LoginError: "会话已失效，请重新登录", LegacyPassword: legacyPassword(adminHash), AuthSalt: salt, AuthNonce: nonce}, http.StatusUnauthorized)
			return
		}
		status, result := a.checkLoginPassword(r, "login:admin", "管理后台", adminHash, r.PostForm.Get("password"))
		if status != 0 {
			if status == http.StatusUnauthorized {
				a.recordAudit("auth", "warn", "登录失败", "管理员", "", clientIP(r), "登录管理后台失败："+result)
			}
			nonce, salt := a.issueChallenge("login:admin", adminHash, loginChallengeLifetime)
			renderStatus(w, "login", page{LoginError: result, LegacyPassword: legacyPassword(adminHash), AuthSalt: salt, AuthNonce: nonce}, status)
			return
		}
		upgraded := result
		a.saveMu.Lock()
		a.mu.Lock()
		if adminHash != a.data.AdminHash {
			latestHash := a.data.AdminHash
			nonce, salt := a.issueChallengeLocked("login:admin", latestHash, loginChallengeLifetime)
			a.mu.Unlock()
			a.saveMu.Unlock()
			renderStatus(w, "login", page{LoginError: "密码已变更，请重新登录", LegacyPassword: legacyPassword(latestHash), AuthSalt: salt, AuthNonce: nonce}, http.StatusUnauthorized)
			return
		}
		now := time.Now()
		if len(a.tickets) >= 512 {
			for key, value := range a.tickets {
				if !now.Before(value.Expires) {
					delete(a.tickets, key)
				}
			}
		}
		if len(a.tickets) >= 4096 {
			a.mu.Unlock()
			a.saveMu.Unlock()
			nonce, salt := a.issueChallenge("login:admin", adminHash, loginChallengeLifetime)
			renderStatus(w, "login", page{LoginError: "请稍后重试", LegacyPassword: legacyPassword(adminHash), AuthSalt: salt, AuthNonce: nonce}, http.StatusServiceUnavailable)
			return
		}
		id = secret()
		a.tickets[digest(id)] = ticket{Scope: "admin", Expires: now.Add(loginLifetime)}
		data := a.data
		if upgraded != "" {
			data.AdminHash = upgraded
		}
		data.Sessions = a.snapshotSessionsLocked(now)
		a.mu.Unlock()
		if err := a.commitState(data); err != nil {
			log.Printf("persist login state: %v", err)
		}
		a.saveMu.Unlock()
		a.recordAudit("auth", "info", "登录后台", "管理员", "", clientIP(r), "登录管理后台成功")
		setSession(w, id)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("csrf")), []byte(digest(id))) != 1 {
		http.Error(w, "表单已失效", http.StatusForbidden)
		return
	}
	switch r.PostForm.Get("action") {
	case "password-change":
		a.changePassword(w, r, id)
		return
	case "security-save":
		a.saveSecuritySettings(w, r, id)
		return
	case "access-save":
		a.saveAccessSettings(w, r, id)
		return
	case "notify-test":
		a.testNotifySettings(w, r)
		return
	case "state-export":
		a.exportStateHTTP(w, r)
		return
	case "update-check", "update-push-device", "update-push-all", "update-server":
		a.handleUpdateAction(w, r, id)
		return
	}
	a.mutate(w, r, id)
}

func (a *app) mutate(w http.ResponseWriter, r *http.Request, sessionID string) {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	a.mu.RLock()
	validSession := a.valid(sessionID, "admin", false)
	data := a.data
	a.mu.RUnlock()
	if !validSession {
		http.Error(w, "会话已失效", http.StatusForbidden)
		return
	}
	data.Devices = maps.Clone(data.Devices)
	data.Routes = maps.Clone(data.Routes)
	deviceID, hostname := r.PostForm.Get("device"), strings.ToLower(strings.TrimSpace(r.PostForm.Get("host")))
	var revoke, pauseDevice string
	var closeRouteHost, closeRouteDevice string
	var notifyRoutes []string
	var auditEvent, auditLevel, auditTarget, auditDetail string
	auditCat := "device"
	location := "/"
	var err error

	switch r.PostForm.Get("action") {
	case "guest-password", "guest-provider", "guest-approve", "guest-deny", "guest-delete":
		a.updateGuestSettings(w, r)
		return
	case "pipeline-save":
		a.savePipeline(w, r)
		return
	case "update-save":
		a.saveUpdateSettings(w, r)
		return
	case "bruteforce-save":
		a.saveBruteForceSettings(w, r)
		return
	case "bruteforce-unblock":
		a.unblockBruteIP(w, r)
		return
	case "bruteforce-clear":
		a.clearBruteBans(w, r)
		return
	case "refresh-devices":
		http.Redirect(w, r, "/#devices", http.StatusSeeOther)
		return
	case "refresh-packages":
		http.Redirect(w, r, "/?sync=packages#packages", http.StatusSeeOther)
		return
	case "audit-clear":
		a.audit.clear(clientIP(r))
		http.Redirect(w, r, "/#audit", http.StatusSeeOther)
		return
	case "logout":
		a.revokeSession(sessionID)
		a.recordAudit("auth", "info", "退出登录", "管理员", "", clientIP(r), "退出管理后台会话")
		http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/", MaxAge: -1, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	case "device-rename":
		entry, exists := data.Devices[deviceID]
		if !exists || entry.Review == "rejected" {
			err = errors.New("设备不存在或已吊销")
			break
		}
		name := strings.TrimSpace(r.PostForm.Get("name"))
		if name == "" || utf8.RuneCountInString(name) > 100 || !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
			err = errors.New("请输入 1–100 个字符的设备名称")
			break
		}
		oldName := entry.Name
		entry.Name = name
		data.Devices[deviceID] = entry
		auditEvent, auditLevel, auditTarget, auditDetail = "重命名设备", "info", name, "将设备「"+oldName+"」重命名为「"+name+"」"
		location = "/#devices"
	case "device-approve", "device-reject":
		entry, exists := data.Devices[deviceID]
		if !exists || entry.Review != "pending" {
			err = errors.New("设备不在待审核状态")
			break
		}
		entry.Review = ""
		auditEvent, auditLevel, auditTarget, auditDetail = "批准设备", "info", entry.Name, "批准设备「"+entry.Name+"」接入网关"
		if r.PostForm.Get("action") == "device-reject" {
			entry.Review = "rejected"
			auditEvent, auditLevel, auditDetail = "拒绝设备", "warn", "拒绝设备「"+entry.Name+"」的接入申请"
		}
		data.Devices[deviceID] = entry
		location = "/#devices"
	case "device-pause":
		entry, exists := data.Devices[deviceID]
		if !exists || entry.Review != "" {
			err = errors.New("仅可暂停已批准的设备")
			break
		}
		if !entry.Paused {
			entry.Paused = true
			data.Devices[deviceID] = entry
			pauseDevice = deviceID
			auditEvent, auditLevel, auditTarget, auditDetail = "暂停穿透", "warn", entry.Name, "暂停设备「"+entry.Name+"」的全部穿透转发"
		}
		location = "/#devices"
	case "device-resume":
		entry, exists := data.Devices[deviceID]
		if !exists || entry.Review != "" {
			err = errors.New("仅可恢复已批准的设备")
			break
		}
		if entry.Paused {
			entry.Paused = false
			data.Devices[deviceID] = entry
			auditEvent, auditLevel, auditTarget, auditDetail = "恢复穿透", "info", entry.Name, "恢复设备「"+entry.Name+"」的穿透转发"
		}
		location = "/#devices"
	case "device-delete":
		if entry, exists := data.Devices[deviceID]; exists {
			auditTarget = entry.Name
			entry.Review = "rejected"
			entry.Paused = false
			data.Devices[deviceID] = entry
		} else {
			auditTarget = deviceID
		}
		removedRoutes := 0
		for host, mapping := range data.Routes {
			if mapping.Device == deviceID {
				delete(data.Routes, host)
				removedRoutes++
			}
		}
		auditEvent, auditLevel = "吊销设备", "warn"
		if removedRoutes > 0 {
			auditDetail = "吊销设备「" + auditTarget + "」并移除 " + strconv.Itoa(removedRoutes) + " 条关联映射"
		} else {
			auditDetail = "吊销设备「" + auditTarget + "」"
		}
		revoke = deviceID
		location = "/#devices"
	case "device-purge":
		entry, exists := data.Devices[deviceID]
		if !exists || entry.Review != "rejected" {
			err = errors.New("仅可移除已拒绝或已吊销的设备")
			break
		}
		auditEvent, auditLevel, auditTarget, auditDetail = "移除设备", "warn", entry.Name, "彻底移除已吊销设备「"+entry.Name+"」"
		delete(data.Devices, deviceID)
		location = "/#devices"
	case "build-delete":
		jobID := r.PostForm.Get("build")
		label := jobID
		if job, ok := data.Builds[jobID]; ok {
			label = buildLabel(job.Version, job.Target)
		}
		data.Builds = maps.Clone(data.Builds)
		delete(data.Builds, jobID)
		auditCat, auditEvent, auditLevel, auditTarget, auditDetail = "system", "移除构建", "info", label, "移除打包记录「"+label+"」"
		location = "/#packages"
	case "route-save":
		if !labelRE.MatchString(hostname) {
			err = errors.New("请输入一个有效的子域名标签")
			break
		}
		routeName := strings.TrimSpace(r.PostForm.Get("name"))
		if utf8.RuneCountInString(routeName) > 64 || !utf8.ValidString(routeName) || strings.IndexFunc(routeName, unicode.IsControl) >= 0 {
			err = errors.New("服务名称不能超过 64 个字符")
			break
		}
		entry, exists := data.Devices[deviceID]
		if !exists || entry.Review != "" {
			err = errors.New("设备不存在或未获批准")
			break
		}
		scheme := strings.ToLower(strings.TrimSpace(r.PostForm.Get("scheme")))
		rawTarget := strings.TrimSpace(r.PostForm.Get("target"))
		if scheme != "http" && scheme != "https" && scheme != "tcp" {
			err = errors.New("不支持的协议类型")
			break
		}
		if strings.Contains(rawTarget, "://") {
			err = errors.New("地址无需包含协议前缀，请通过左侧下拉框选择协议")
			break
		}
		target := scheme + "://" + rawTarget
		parsedTarget, parseErr := targetURL(target)
		if parseErr != nil {
			err = parseErr
			break
		}
		fullHost := hostname + "." + a.domain
		if !validDomain(fullHost) {
			err = errors.New("域名过长")
			break
		}
		var routeToken string
		var routePaused bool
		routeAction := "新建映射"
		if prev, existed := data.Routes[fullHost]; existed {
			routeAction = "更新映射"
			routePaused = prev.Paused
			if prev.Device != "" && prev.Device != deviceID {
				notifyRoutes = append(notifyRoutes, prev.Device)
			}
			if prev.Device != deviceID || prev.Target != target {
				closeRouteHost = fullHost
				closeRouteDevice = prev.Device
			}
			if parsedTarget.Scheme == "tcp" {
				routeToken = prev.Token
			}
		}
		if parsedTarget.Scheme == "tcp" && routeToken == "" {
			routeToken = secret()
		}
		data.Routes[fullHost] = route{Name: routeName, Device: deviceID, Target: target, Revision: secret(), Token: routeToken, Paused: routePaused}
		notifyRoutes = append(notifyRoutes, deviceID)
		routeLabel := fullHost
		if routeName != "" {
			routeLabel = "「" + routeName + "」（" + fullHost + "）"
		}
		auditCat, auditEvent, auditLevel, auditTarget, auditDetail = "route", "保存映射", "info", fullHost, routeAction+routeLabel+" → "+entry.Name+" "+target
		location = "/#routes"
	case "route-pause":
		prev, existed := data.Routes[hostname]
		if !existed {
			err = errors.New("映射不存在")
			break
		}
		if !prev.Paused {
			prev.Paused = true
			data.Routes[hostname] = prev
			closeRouteHost = hostname
			closeRouteDevice = prev.Device
			notifyRoutes = append(notifyRoutes, prev.Device)
			auditCat, auditEvent, auditLevel, auditTarget, auditDetail = "route", "暂停映射", "warn", hostname, "暂停映射 "+hostname+" 的转发访问"
		}
		location = "/#routes"
	case "route-resume":
		prev, existed := data.Routes[hostname]
		if !existed {
			err = errors.New("映射不存在")
			break
		}
		if prev.Paused {
			prev.Paused = false
			data.Routes[hostname] = prev
			notifyRoutes = append(notifyRoutes, prev.Device)
			auditCat, auditEvent, auditLevel, auditTarget, auditDetail = "route", "恢复映射", "info", hostname, "恢复映射 "+hostname+" 的转发访问"
		}
		location = "/#routes"
	case "route-reset-token":
		prev, existed := data.Routes[hostname]
		if !existed || !strings.HasPrefix(prev.Target, "tcp://") {
			err = errors.New("仅 TCP 映射支持重置令牌")
			break
		}
		prev.Token = secret()
		data.Routes[hostname] = prev
		closeRouteHost = hostname
		closeRouteDevice = prev.Device
		auditCat, auditEvent, auditLevel, auditTarget, auditDetail = "route", "重置令牌", "warn", hostname, "重置 TCP 映射 "+hostname+" 的访问令牌并断开现有连接"
		location = "/#routes"
	case "route-delete":
		var prevTarget, prevDevName string
		if prev, existed := data.Routes[hostname]; existed && prev.Device != "" {
			notifyRoutes = append(notifyRoutes, prev.Device)
			closeRouteHost = hostname
			closeRouteDevice = prev.Device
			prevTarget = prev.Target
			prevDevName = data.Devices[prev.Device].Name
		}
		delete(data.Routes, hostname)
		delDetail := "删除映射 " + hostname
		if prevTarget != "" {
			if prevDevName != "" {
				delDetail += "（原指向 " + prevDevName + " " + prevTarget + "）"
			} else {
				delDetail += "（原指向 " + prevTarget + "）"
			}
		}
		auditCat, auditEvent, auditLevel, auditTarget, auditDetail = "route", "删除映射", "warn", hostname, delDetail
		location = "/#routes"
	default:
		err = errors.New("未知操作")
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := a.commitState(data); err != nil {
		log.Printf("save state: %v", err)
		http.Error(w, "无法保存配置", http.StatusInternalServerError)
		return
	}
	if revoke != "" {
		a.mu.Lock()
		tunnel := a.tunnels[revoke]
		if tunnel != nil {
			delete(a.tunnels, revoke)
		}
		a.mu.Unlock()
		if tunnel != nil {
			go tunnel.close()
		}
	}
	if pauseDevice != "" {
		a.mu.RLock()
		tunnel := a.tunnels[pauseDevice]
		a.mu.RUnlock()
		if tunnel != nil {
			go tunnel.closeActiveStreams()
		}
	}
	if closeRouteHost != "" && closeRouteDevice != "" {
		a.mu.RLock()
		tunnel := a.tunnels[closeRouteDevice]
		a.mu.RUnlock()
		if tunnel != nil {
			go tunnel.closeRouteStreams(closeRouteHost)
		}
	}
	for _, targetDevice := range notifyRoutes {
		go a.pushDeviceRoutes(targetDevice)
	}
	if auditEvent != "" {
		a.recordAudit(auditCat, auditLevel, auditEvent, "管理员", auditTarget, clientIP(r), auditDetail)
	}
	http.Redirect(w, r, location, http.StatusSeeOther)
}

func initial(value string) string {
	for _, r := range strings.TrimSpace(value) {
		return string(r)
	}
	return "?"
}

func formatCompactDuration(d time.Duration) string {
	if d < time.Minute {
		return "< 1分钟"
	}
	totalMins := int(d / time.Minute)
	days := totalMins / (24 * 60)
	hours := (totalMins % (24 * 60)) / 60
	mins := totalMins % 60
	switch {
	case days > 0 && hours > 0:
		return strconv.Itoa(days) + "天 " + strconv.Itoa(hours) + "小时"
	case days > 0:
		return strconv.Itoa(days) + "天"
	case hours > 0 && mins > 0:
		return strconv.Itoa(hours) + "小时 " + strconv.Itoa(mins) + "分"
	case hours > 0:
		return strconv.Itoa(hours) + "小时"
	default:
		return strconv.Itoa(mins) + "分钟"
	}
}

func formatLastOffline(now, lastSeen time.Time) string {
	diff := now.Sub(lastSeen)
	if diff < time.Minute {
		return "刚刚离线"
	}
	if diff < 24*time.Hour {
		return "离线于 " + lastSeen.Local().Format("15:04")
	}
	return "离线于 " + lastSeen.Local().Format("01-02 15:04")
}

var views = template.Must(template.New("pages").Funcs(template.FuncMap{
	"packageTargets":     packageTargets,
	"buildLabel":         buildLabel,
	"initial":            initial,
	"hasPrefix":          strings.HasPrefix,
	"packageSelectorURL": func() string { return internal + "package-selector.js?v=" + packageSelectorVersion },
	"passwordScriptURL":  func() string { return internal + "password.js?v=" + passwordScriptVersion },
	"paneScriptURL":      func() string { return internal + "pane.js?v=" + paneScriptVersion },
	"styleURL":           func() string { return internal + "app.css?v=" + appStyleVersion },
	"iconURL":            func() string { return internal + "icon.png?v=" + appIconVersion },
}).Parse(viewsHTML))

var renderBufPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

func render(w http.ResponseWriter, name string, value page) {
	renderStatus(w, name, value, 0)
}

func renderStatus(w http.ResponseWriter, name string, value page, status int) {
	buf := renderBufPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer func() {
		if buf.Cap() <= 256<<10 {
			buf.Reset()
			renderBufPool.Put(buf)
		}
	}()
	if err := views.ExecuteTemplate(buf, name, value); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Same-origin form submissions must retain their Origin header.
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	if status != 0 {
		w.WriteHeader(status)
	}
	_, _ = w.Write(buf.Bytes())
}

// savePipeline runs under a.saveMu (with a.mu unlocked) after the admin session and CSRF checks.
func (a *app) savePipeline(w http.ResponseWriter, r *http.Request) {
	config := pipelineSettings{
		Repo:        strings.TrimSpace(r.PostForm.Get("repo")),
		Ref:         strings.TrimSpace(r.PostForm.Get("ref")),
		Token:       strings.TrimSpace(r.PostForm.Get("token")),
		Accelerator: normalizeAccelerator(strings.TrimSpace(r.PostForm.Get("accelerator"))),
	}
	if config.Ref == "" {
		config.Ref = "main"
	}
	a.mu.RLock()
	currentBuild := a.build
	data := a.data
	a.mu.RUnlock()
	if config.Token == "" && currentBuild != nil && strings.EqualFold(config.Repo, currentBuild.repo) {
		config.Token = currentBuild.token
	}
	if !repoPattern.MatchString(config.Repo) || config.Token == "" || len(config.Token) > 512 ||
		len(config.Ref) > 255 || strings.ContainsAny(config.Token, " \t\r\n") ||
		strings.ContainsAny(config.Ref, " \t\r\n") {
		http.Error(w, "请填写有效的 GitHub 仓库、构建分支和令牌。更换仓库时需要重新填写令牌。", http.StatusBadRequest)
		return
	}
	if !validAccelerator(config.Accelerator) {
		http.Error(w, "GitHub 加速链接仅支持 HTTPS 域名，例如 https://proxy.example。", http.StatusBadRequest)
		return
	}
	data.Pipeline = &config
	if err := a.commitState(data); err != nil {
		log.Printf("save pipeline settings: %v", err)
		http.Error(w, "无法保存流水线设置", http.StatusInternalServerError)
		return
	}
	nextBuild := configuredBuildService(data.Pipeline)
	a.mu.Lock()
	a.build = nextBuild
	a.mu.Unlock()
	a.recordAudit("system", "info", "配置流水线", "管理员", config.Repo, clientIP(r), "更新构建仓库为 "+config.Repo+"（分支 "+config.Ref+"）")
	http.Redirect(w, r, "/#packages", http.StatusSeeOther)
}
