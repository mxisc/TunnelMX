package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type updateCache struct {
	Manifest  *updateManifest
	RawSigned []byte
	CheckedAt time.Time
	LastError string
}

func (a *app) effectiveUpdateSettings() updateSettings {
	cfg := updateSettings{
		Channel:           "stable",
		CheckIntervalMins: 360,
	}
	if a.data.Update != nil {
		cfg = *a.data.Update
		if cfg.Channel == "" {
			cfg.Channel = "stable"
		}
		if cfg.CheckIntervalMins <= 0 {
			cfg.CheckIntervalMins = 360
		}
	}
	cfg.ManifestURL = githubReleaseManifestURL(defaultUpdateRepo)
	return cfg
}

// saveUpdateSettings runs under a.mu after the admin session and CSRF checks.
func (a *app) saveUpdateSettings(w http.ResponseWriter, r *http.Request) {
	interval := 360
	if raw := strings.TrimSpace(r.PostForm.Get("check_interval_mins")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 5 || parsed > 10080 {
			http.Error(w, "自动检查间隔需为 5–10080 分钟", http.StatusBadRequest)
			return
		}
		interval = parsed
	}
	channel := strings.TrimSpace(r.PostForm.Get("channel"))
	if channel == "" {
		channel = "stable"
	}
	if !validUpdateChannel(channel) {
		http.Error(w, "不支持的发布通道", http.StatusBadRequest)
		return
	}
	cfg := updateSettings{
		Enabled:           r.PostForm.Get("enabled") == "on",
		AutoCheck:         r.PostForm.Get("auto_check") == "on",
		CheckIntervalMins: interval,
		Channel:           channel,
		PublicKey:         strings.TrimSpace(r.PostForm.Get("public_key")),
		DownloadProxy:     normalizeAccelerator(strings.TrimSpace(r.PostForm.Get("download_proxy"))),
		AllowServerUpdate: r.PostForm.Get("allow_server_update") == "on",
	}
	if cfg.PublicKey != "" {
		if _, err := parseEd25519PublicKey(cfg.PublicKey); err != nil {
			http.Error(w, "Ed25519 公钥格式无效（需要 32 字节 Base64）", http.StatusBadRequest)
			return
		}
	}
	if !validAccelerator(cfg.DownloadProxy) {
		http.Error(w, "下载加速仅支持 HTTPS 域名，例如 https://proxy.example", http.StatusBadRequest)
		return
	}
	if cfg.Enabled {
		if _, err := resolveVerifyPublicKey(cfg.PublicKey); err != nil {
			http.Error(w, "启用热更新前请填写有效的 Ed25519 公钥", http.StatusBadRequest)
			return
		}
	}

	a.mu.RLock()
	data := a.data
	a.mu.RUnlock()
	data.Update = &cfg
	if err := a.commitState(data); err != nil {
		log.Printf("save update settings: %v", err)
		http.Error(w, "无法保存热更新设置", http.StatusInternalServerError)
		return
	}
	a.mu.Lock()
	a.updateState = updateCache{}
	a.mu.Unlock()
	detail := "已关闭全平台热更新"
	if cfg.Enabled {
		detail = "已启用全平台热更新"
		if cfg.AutoCheck {
			detail += " · 自动检查"
		}
		if cfg.AllowServerUpdate {
			detail += " · 允许服务端更新"
		}
	}
	a.recordAudit("system", "info", "更新热更新", "管理员", "", clientIP(r), detail)
	http.Redirect(w, r, "/?update=saved#updates", http.StatusSeeOther)
}

func (a *app) ensureUpdateCheckAsync() {
	a.mu.RLock()
	closing := a.closing
	checkedAt := a.updateState.CheckedAt
	a.mu.RUnlock()
	if closing || (!checkedAt.IsZero() && time.Since(checkedAt) < 30*time.Minute) {
		return
	}
	if !a.updateChecking.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer a.updateChecking.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, err := a.checkUpdateManifest(ctx); err != nil {
			log.Printf("background update manifest check: %v", err)
		}
	}()
}

func (a *app) checkUpdateManifest(ctx context.Context) (updateManifest, error) {
	a.mu.RLock()
	cfg := a.effectiveUpdateSettings()
	client := a.updateClient
	a.mu.RUnlock()

	if cfg.ManifestURL == "" {
		return updateManifest{}, errors.New("尚未配置更新清单地址")
	}
	pubKey, err := resolveVerifyPublicKey(cfg.PublicKey)
	if err != nil {
		return updateManifest{}, err
	}
	manifest, raw, err := fetchSignedManifest(ctx, client, cfg.ManifestURL, pubKey, cfg.DownloadProxy)

	a.mu.Lock()
	if err != nil {
		a.updateState.CheckedAt = time.Now()
		a.updateState.LastError = err.Error()
		a.mu.Unlock()
		return updateManifest{}, err
	}
	copied := manifest
	a.updateState = updateCache{
		Manifest:  &copied,
		RawSigned: raw,
		CheckedAt: time.Now(),
	}
	a.mu.Unlock()
	return manifest, nil
}

func (a *app) updateEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.enrollLimiter.allow(r) {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "too many update requests", http.StatusTooManyRequests)
		return
	}
	id := r.Header.Get("X-Lanrelay-Device")
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	a.mu.RLock()
	current, exists := a.data.Devices[id]
	cfg := a.effectiveUpdateSettings()
	cache := a.updateState
	a.mu.RUnlock()

	if !ok || !exists || current.Review != "" || subtle.ConstantTimeCompare([]byte(current.Hash), []byte(digest(token))) != 1 {
		http.Error(w, "设备凭据无效", http.StatusUnauthorized)
		return
	}

	pubKey, _ := resolveVerifyPublicKey(cfg.PublicKey)
	resp := updatePolicyResponse{
		Enabled:           cfg.Enabled,
		AutoCheck:         cfg.AutoCheck,
		CheckIntervalMins: cfg.CheckIntervalMins,
		Channel:           cfg.Channel,
		ManifestURL:       cfg.ManifestURL,
		PublicKey:         pubKey,
		DownloadProxy:     acceleratorBaseURL(cfg.DownloadProxy),
	}
	if cfg.Enabled {
		if len(cache.RawSigned) > 0 && time.Since(cache.CheckedAt) < 5*time.Minute {
			resp.SignedManifest = cache.RawSigned
		} else if _, err := a.checkUpdateManifest(r.Context()); err == nil {
			a.mu.Lock()
			resp.SignedManifest = a.updateState.RawSigned
			a.mu.Unlock()
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(resp)
}

func (a *app) pushDeviceUpdate(ctx context.Context, deviceID string) error {
	a.mu.Lock()
	tunnel := a.tunnels[deviceID]
	a.mu.Unlock()
	if tunnel == nil || tunnel.session == nil || tunnel.session.IsClosed() {
		return errors.New("设备当前离线")
	}
	streamCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	stream, err := tunnel.session.OpenStream()
	if err != nil {
		a.mu.Lock()
		if a.tunnels[deviceID] == tunnel {
			tunnel.lastUpdateNotice = "推送失败"
		}
		a.mu.Unlock()
		return err
	}
	defer stream.Close()
	stop := context.AfterFunc(streamCtx, func() { _ = stream.SetDeadline(time.Now()) })
	defer stop()
	err = exchangeTarget(stream, controlUpdateCommand)
	a.mu.Lock()
	if a.tunnels[deviceID] == tunnel {
		if err != nil {
			tunnel.lastUpdateNotice = "推送失败"
		} else {
			tunnel.lastUpdateNotice = "已推送热更新"
		}
	}
	a.mu.Unlock()
	return err
}

func (a *app) handleUpdateAction(w http.ResponseWriter, r *http.Request, sessionID string) {
	a.mu.RLock()
	validSession := a.valid(sessionID, "admin", false)
	cfg := a.effectiveUpdateSettings()
	client := a.updateClient
	restartFn := a.restartFn
	a.mu.RUnlock()
	if !validSession {
		http.Error(w, "会话已失效", http.StatusForbidden)
		return
	}

	action := r.PostForm.Get("action")
	switch action {
	case "update-check":
		if m, err := a.checkUpdateManifest(r.Context()); err != nil {
			log.Printf("check update manifest: %v", err)
			a.recordAudit("system", "warn", "检查版本", "管理员", "", clientIP(r), "检查线上版本失败："+err.Error())
		} else {
			a.recordAudit("system", "info", "检查版本", "管理员", m.Version, clientIP(r), "检查线上版本成功，当前最新版本为 "+m.Version)
		}
		if sec := r.PostForm.Get("section"); sec == "tunnels" || sec == "devices" {
			http.Redirect(w, r, "/?update=checked#devices", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/?update=checked#updates", http.StatusSeeOther)

	case "update-push-device":
		if !cfg.Enabled {
			http.Error(w, "请先启用热更新并保存配置", http.StatusBadRequest)
			return
		}
		deviceID := r.PostForm.Get("device")
		a.mu.RLock()
		devName := a.data.Devices[deviceID].Name
		a.mu.RUnlock()
		if devName == "" {
			devName = deviceID
		}
		if err := a.pushDeviceUpdate(r.Context(), deviceID); err != nil {
			a.recordAudit("system", "warn", "推送更新", "管理员", devName, clientIP(r), "向设备「"+devName+"」推送热更新失败："+err.Error())
			http.Error(w, "推送热更新失败: "+err.Error(), http.StatusBadGateway)
			return
		}
		a.recordAudit("system", "info", "推送更新", "管理员", devName, clientIP(r), "向设备「"+devName+"」推送热更新")
		http.Redirect(w, r, "/?update=pushed#devices", http.StatusSeeOther)

	case "update-push-all":
		if !cfg.Enabled {
			http.Error(w, "请先启用热更新并保存配置", http.StatusBadRequest)
			return
		}
		a.mu.Lock()
		ids := make([]string, 0, len(a.tunnels))
		for id, tunnel := range a.tunnels {
			if tunnel != nil && tunnel.session != nil && !tunnel.session.IsClosed() {
				ids = append(ids, id)
			}
		}
		a.mu.Unlock()
		var wg sync.WaitGroup
		for _, id := range ids {
			wg.Add(1)
			go func(devID string) {
				defer wg.Done()
				if err := a.pushDeviceUpdate(r.Context(), devID); err != nil {
					log.Printf("push update to %s: %v", devID, err)
				}
			}(id)
		}
		wg.Wait()
		a.recordAudit("system", "info", "批量更新", "管理员", "", clientIP(r), "向全部 "+strconv.Itoa(len(ids))+" 台在线设备推送热更新")
		if sec := r.PostForm.Get("section"); sec == "tunnels" || sec == "devices" {
			http.Redirect(w, r, "/?update=pushed#devices", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/?update=pushed#updates", http.StatusSeeOther)

	case "update-server":
		if !cfg.Enabled || !cfg.AllowServerUpdate {
			http.Error(w, "未启用 Server 热更新", http.StatusForbidden)
			return
		}
		manifest, err := a.checkUpdateManifest(r.Context())
		if err != nil {
			http.Error(w, "拉取更新清单失败: "+err.Error(), http.StatusBadGateway)
			return
		}
		exePath, err := os.Executable()
		if err != nil {
			http.Error(w, "无法定位当前可执行文件", http.StatusInternalServerError)
			return
		}
		updated, err := applyBinaryUpdate(r.Context(), client, exePath, manifest, cfg.DownloadProxy)
		if err != nil {
			a.recordAudit("system", "error", "升级服务端", "管理员", manifest.Version, clientIP(r), "服务端热更新至 "+manifest.Version+" 失败："+err.Error())
			http.Error(w, "Server 热更新失败: "+err.Error(), http.StatusBadGateway)
			return
		}
		if updated {
			a.recordAudit("system", "info", "升级服务端", "管理员", manifest.Version, clientIP(r), "触发服务端热更新至 "+manifest.Version+"，正在重启")
		}
		http.Redirect(w, r, "/?update=server#updates", http.StatusSeeOther)
		if updated {
			go func() {
				time.Sleep(300 * time.Millisecond)
				if restartFn != nil {
					_ = restartFn(exePath, os.Args)
					return
				}
				a.closeTunnels()
				if err := restartProcess(exePath, os.Args); err != nil {
					log.Printf("server restart failed: %v", err)
					return
				}
				os.Exit(0)
			}()
		}
	}
}
