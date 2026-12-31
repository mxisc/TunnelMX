package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type notifySettings struct {
	Enabled          bool   `json:",omitempty"`
	Channel          string `json:",omitempty"` // "bark" | "webhook"
	URL              string `json:",omitempty"`
	OnDeviceOffline  bool   `json:",omitempty"`
	OfflineDelayMins int    `json:",omitempty"`
	OnPendingReview  bool   `json:",omitempty"`
	OnBruteBan       bool   `json:",omitempty"`
}

func defaultNotifySettings() notifySettings {
	return notifySettings{
		Enabled:          false,
		Channel:          "bark",
		OnDeviceOffline:  true,
		OfflineDelayMins: 3,
		OnPendingReview:  true,
		OnBruteBan:       true,
	}
}

func (a *app) effectiveNotifySettings() notifySettings {
	cfg := defaultNotifySettings()
	if a.data.Notify == nil {
		return cfg
	}
	n := *a.data.Notify
	if n.Channel != "bark" && n.Channel != "webhook" {
		n.Channel = "bark"
	}
	if n.OfflineDelayMins < 0 || n.OfflineDelayMins > 60 {
		n.OfflineDelayMins = 3
	}
	return n
}

func maskNotifyURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "已配置"
	}
	if u.Path != "" && u.Path != "/" || u.RawQuery != "" {
		return u.Scheme + "://" + u.Host + "/••••"
	}
	return u.Scheme + "://" + u.Host
}

func validateNotifyURL(raw string) (string, string) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", ""
	}
	if len(cleaned) > 2048 || strings.IndexFunc(cleaned, unicode.IsControl) >= 0 {
		return "", "通知推送地址格式无效"
	}
	u, err := url.Parse(cleaned)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.Fragment != "" {
		return "", "通知推送地址需为有效的 http:// 或 https:// 地址"
	}
	return cleaned, ""
}

func parseNotifyForm(r *http.Request, existing notifySettings) (notifySettings, string) {
	enabled := r.PostForm.Get("notify_enabled") == "on"
	channel := strings.TrimSpace(r.PostForm.Get("notify_channel"))
	if channel != "bark" && channel != "webhook" {
		channel = "bark"
	}
	delayStr := strings.TrimSpace(r.PostForm.Get("notify_offline_delay"))
	delayMins := existing.OfflineDelayMins
	if delayStr != "" {
		parsed, err := strconv.Atoi(delayStr)
		if err != nil || parsed < 0 || parsed > 60 {
			return notifySettings{}, "离线告警延迟需为 0–60 分钟"
		}
		delayMins = parsed
	}
	rawURL := strings.TrimSpace(r.PostForm.Get("notify_url"))
	clearURL := r.PostForm.Get("notify_clear_url") == "on"
	finalURL := existing.URL
	if clearURL {
		finalURL = ""
	} else if rawURL != "" {
		validated, errMsg := validateNotifyURL(rawURL)
		if errMsg != "" {
			return notifySettings{}, errMsg
		}
		finalURL = validated
	}
	if enabled && finalURL == "" {
		return notifySettings{}, "启用事件通知前请填写推送地址"
	}
	return notifySettings{
		Enabled:          enabled,
		Channel:          channel,
		URL:              finalURL,
		OnDeviceOffline:  r.PostForm.Get("notify_device_offline") == "on",
		OfflineDelayMins: delayMins,
		OnPendingReview:  r.PostForm.Get("notify_pending_review") == "on",
		OnBruteBan:       r.PostForm.Get("notify_brute_ban") == "on",
	}, ""
}

func (a *app) sendNotifySync(ctx context.Context, cfg notifySettings, event, title, message string) error {
	if cfg.URL == "" {
		return errors.New("未配置推送地址")
	}
	targetURL := cfg.URL
	var payload any
	if cfg.Channel == "bark" {
		targetURL = strings.TrimRight(cfg.URL, "/")
		payload = map[string]string{
			"title": title,
			"body":  message,
			"group": "TunnelMX",
		}
	} else {
		combined := title + "\n" + message
		payload = map[string]any{
			"event":    event,
			"title":    title,
			"message":  message,
			"text":     combined,
			"msg_type": "text",
			"content":  map[string]string{"text": combined},
			"time":     time.Now().Format(time.RFC3339),
		}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("User-Agent", "TunnelMX/"+appVersion)
	client := a.notifyClient
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("推送请求失败：%v", err)
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("推送目标返回 HTTP %d", res.StatusCode)
	}
	return nil
}

func (a *app) notifyEvent(event, title, message string) {
	a.mu.RLock()
	cfg := a.effectiveNotifySettings()
	closing := a.closing
	a.mu.RUnlock()
	if closing || !cfg.Enabled || cfg.URL == "" {
		return
	}
	switch event {
	case "device_offline":
		if !cfg.OnDeviceOffline {
			return
		}
	case "pending_review":
		if !cfg.OnPendingReview {
			return
		}
	case "brute_ban":
		if !cfg.OnBruteBan {
			return
		}
	}
	go func() {
		if err := a.sendNotifySync(context.Background(), cfg, event, title, message); err != nil {
			log.Printf("notify %s (%s): %v", event, maskNotifyURL(cfg.URL), err)
		}
	}()
}

func (a *app) cancelOfflineNotify(deviceID string) {
	a.mu.Lock()
	if t, ok := a.offlineTimers[deviceID]; ok {
		t.Stop()
		delete(a.offlineTimers, deviceID)
	}
	a.mu.Unlock()
}

func (a *app) scheduleOfflineNotify(deviceID, deviceName, peerIP string) {
	a.mu.Lock()
	if a.closing {
		a.mu.Unlock()
		return
	}
	dev, exists := a.data.Devices[deviceID]
	cfg := a.effectiveNotifySettings()
	if t, ok := a.offlineTimers[deviceID]; ok {
		t.Stop()
		delete(a.offlineTimers, deviceID)
	}
	if !exists || dev.Review != "" || dev.Paused || !cfg.Enabled || !cfg.OnDeviceOffline || cfg.URL == "" {
		a.mu.Unlock()
		return
	}
	delay := time.Duration(cfg.OfflineDelayMins) * time.Minute
	msg := "设备「" + deviceName + "」已断开连接"
	if peerIP != "" {
		msg += "（来源 " + peerIP + "）"
	}
	if delay > 0 {
		msg += fmt.Sprintf("，超过 %d 分钟未恢复", cfg.OfflineDelayMins)
	}
	fire := func() {
		a.mu.Lock()
		delete(a.offlineTimers, deviceID)
		if a.closing {
			a.mu.Unlock()
			return
		}
		curDev, ok := a.data.Devices[deviceID]
		_, stillOnline := a.tunnels[deviceID]
		curCfg := a.effectiveNotifySettings()
		a.mu.Unlock()
		if !ok || curDev.Review != "" || curDev.Paused || stillOnline || !curCfg.Enabled || !curCfg.OnDeviceOffline || curCfg.URL == "" {
			return
		}
		if err := a.sendNotifySync(context.Background(), curCfg, "device_offline", "TunnelMX 设备离线", msg); err != nil {
			log.Printf("notify device_offline (%s): %v", maskNotifyURL(curCfg.URL), err)
		}
	}
	if delay == 0 {
		a.mu.Unlock()
		go fire()
		return
	}
	a.offlineTimers[deviceID] = time.AfterFunc(delay, fire)
	a.mu.Unlock()
}

func (a *app) testNotifySettings(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	cfg := a.effectiveNotifySettings()
	a.mu.RUnlock()
	if cfg.URL == "" {
		http.Error(w, "请先填写并保存通知推送地址", http.StatusBadRequest)
		return
	}
	msg := fmt.Sprintf("来自 %s 的测试通知（%s）", a.admin, time.Now().Local().Format("2006-01-02 15:04:05"))
	if err := a.sendNotifySync(r.Context(), cfg, "test", "TunnelMX 通知测试", msg); err != nil {
		a.recordAudit("system", "warn", "测试通知", "管理员", maskNotifyURL(cfg.URL), clientIP(r), "发送测试通知失败："+err.Error())
		http.Error(w, "测试通知发送失败："+err.Error(), http.StatusBadGateway)
		return
	}
	a.recordAudit("system", "info", "测试通知", "管理员", maskNotifyURL(cfg.URL), clientIP(r), "已向 "+maskNotifyURL(cfg.URL)+" 发送测试通知")
	http.Redirect(w, r, "/?sec=notify_ok#security", http.StatusSeeOther)
}
