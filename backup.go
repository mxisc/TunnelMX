package main

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const stateBackupFormat = "tunnelmx-backup-v1"

type stateBackupEnvelope struct {
	Format     string `json:"format"`
	Version    string `json:"version"`
	ExportedAt string `json:"exported_at"`
	State      state  `json:"state"`
}

func (a *app) exportStateHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	snap := a.data
	snap.Devices = maps.Clone(a.data.Devices)
	snap.Routes = maps.Clone(a.data.Routes)
	snap.Social = maps.Clone(a.data.Social)
	snap.Guests = maps.Clone(a.data.Guests)
	a.mu.RUnlock()

	snap.Sessions = nil
	snap.Builds = nil
	if snap.Devices == nil {
		snap.Devices = make(map[string]device)
	}
	if snap.Routes == nil {
		snap.Routes = make(map[string]route)
	}

	env := stateBackupEnvelope{
		Format:     stateBackupFormat,
		Version:    appVersion,
		ExportedAt: time.Now().Format(time.RFC3339),
		State:      snap,
	}
	raw, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		http.Error(w, "生成备份文件失败", http.StatusInternalServerError)
		return
	}
	filename := fmt.Sprintf("tunnelmx-backup-%s.json", time.Now().Local().Format("20060102-150405"))
	a.recordAudit("system", "info", "导出备份", "管理员", filename, clientIP(r), fmt.Sprintf("导出网关配置备份（%d 台设备，%d 条映射）", len(snap.Devices), len(snap.Routes)))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(append(raw, '\n'))
}

func parseAndValidateBackup(raw []byte) (state, error) {
	var probe struct {
		Format string          `json:"format"`
		State  json.RawMessage `json:"state"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return state{}, errors.New("备份文件不是有效的 JSON 格式")
	}
	var restored state
	if probe.Format != "" {
		if probe.Format != stateBackupFormat {
			return state{}, errors.New("不支持的备份文件版本：" + probe.Format)
		}
		if len(probe.State) == 0 {
			return state{}, errors.New("备份文件缺少配置内容")
		}
		if err := json.Unmarshal(probe.State, &restored); err != nil {
			return state{}, errors.New("备份文件配置内容解析失败")
		}
	} else {
		if err := json.Unmarshal(raw, &restored); err != nil {
			return state{}, errors.New("无法解析配置文件")
		}
	}

	restored.Admin = strings.ToLower(strings.TrimSpace(restored.Admin))
	restored.Domain = strings.ToLower(strings.TrimSpace(restored.Domain))
	if !validDomain(restored.Admin) || !validDomain(restored.Domain) {
		return state{}, errors.New("备份文件缺少有效的管理域名或泛域名配置")
	}
	if strings.TrimSpace(restored.AdminHash) == "" || strings.TrimSpace(restored.ViewerHash) == "" {
		return state{}, errors.New("备份文件缺少有效的管理员或访客密码摘要")
	}
	if restored.Devices == nil {
		restored.Devices = make(map[string]device)
	}
	if restored.Routes == nil {
		restored.Routes = make(map[string]route)
	}
	for id, dev := range restored.Devices {
		if !validHex(id, 24) {
			return state{}, errors.New("备份文件包含无效的设备 ID：" + id)
		}
		if strings.TrimSpace(dev.Name) == "" || utf8.RuneCountInString(dev.Name) > 100 || strings.IndexFunc(dev.Name, unicode.IsControl) >= 0 {
			return state{}, errors.New("备份文件包含无效的设备名称")
		}
		if !validHex(dev.Hash, 64) {
			return state{}, errors.New("备份文件包含无效的设备凭据摘要")
		}
		if dev.Review != "" && dev.Review != "pending" && dev.Review != "rejected" {
			return state{}, errors.New("备份文件包含无效的设备审批状态")
		}
	}
	for host, mapping := range restored.Routes {
		if !validDomain(host) {
			return state{}, errors.New("备份文件包含无效的映射域名：" + host)
		}
		if _, ok := restored.Devices[mapping.Device]; !ok {
			return state{}, errors.New("备份文件中的映射引用了不存在的设备：" + host)
		}
		if _, err := targetURL(mapping.Target); err != nil {
			return state{}, errors.New("备份文件中的映射目标地址无效：" + host)
		}
		if utf8.RuneCountInString(mapping.Name) > 64 || strings.IndexFunc(mapping.Name, unicode.IsControl) >= 0 {
			return state{}, errors.New("备份文件中的映射名称无效：" + host)
		}
		if mapping.Revision == "" {
			mapping.Revision = secret()
			restored.Routes[host] = mapping
		}
	}
	if restored.Notify != nil && restored.Notify.URL != "" {
		if cleaned, errMsg := validateNotifyURL(restored.Notify.URL); errMsg != "" {
			return state{}, errors.New(errMsg)
		} else {
			restored.Notify.URL = cleaned
		}
	}
	restored.Sessions = nil
	restored.Builds = nil
	return restored, nil
}

func (a *app) restoreStateHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	origin := r.Header.Get("Origin")
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" ||
		!strings.EqualFold(u.Host, r.Host) || !strings.EqualFold(u.Hostname(), a.admin) {
		http.Error(w, "请求来源无效", http.StatusForbidden)
		return
	}

	sessionID := readSession(r)
	a.mu.RLock()
	signedIn := a.valid(sessionID, "admin", false)
	adminHash := a.data.AdminHash
	a.mu.RUnlock()
	if !signedIn {
		http.Error(w, "会话已失效，请重新登录", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		http.Error(w, "无法读取上传的备份文件（最大 2MB）", http.StatusBadRequest)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if subtle.ConstantTimeCompare([]byte(r.FormValue("csrf")), []byte(digest(sessionID))) != 1 {
		http.Error(w, "表单已失效", http.StatusForbidden)
		return
	}

	currentPassword := r.FormValue("current_password")
	if currentPassword == "" {
		http.Error(w, "导入恢复前请输入当前管理员密码", http.StatusBadRequest)
		return
	}
	file, _, err := r.FormFile("backup_file")
	if err != nil {
		http.Error(w, "请选择要导入的 JSON 备份文件", http.StatusBadRequest)
		return
	}
	raw, readErr := io.ReadAll(io.LimitReader(file, (2<<20)+1))
	_ = file.Close()
	if readErr != nil || len(raw) == 0 || len(raw) > (2<<20) {
		http.Error(w, "备份文件为空或超出大小限制", http.StatusBadRequest)
		return
	}

	restored, err := parseAndValidateBackup(raw)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	select {
	case a.loginSlots <- struct{}{}:
		defer func() { <-a.loginSlots }()
	default:
		http.Error(w, "请稍后重试", http.StatusTooManyRequests)
		return
	}
	verified, _ := a.verifyAuthCredential("change:admin", adminHash, currentPassword)
	if !verified {
		a.recordAudit("system", "warn", "恢复配置", "管理员", "", clientIP(r), "导入恢复配置失败：管理员密码校验未通过")
		http.Error(w, "当前管理员密码不正确", http.StatusUnauthorized)
		return
	}

	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	a.mu.RLock()
	stillValid := a.valid(sessionID, "admin", false) && adminHash == a.data.AdminHash
	prevData := a.data
	a.mu.RUnlock()
	if !stillValid {
		http.Error(w, "会话或密码已变更，请刷新后重试", http.StatusConflict)
		return
	}

	// Keep the running instance's current admin/domain if they differ only by accident?
	// Preserve restored data verbatim so migration across domains works, while saving a safety backup first.
	if a.file != "" {
		if prevRaw, err := json.MarshalIndent(prevData, "", "  "); err == nil {
			bakPath := fmt.Sprintf("%s.bak-%s", a.file, time.Now().Local().Format("20060102-150405"))
			if err := os.WriteFile(bakPath, append(prevRaw, '\n'), 0600); err != nil {
				log.Printf("write pre-restore backup: %v", err)
			}
		}
	}

	if err := a.writeStateFile(restored); err != nil {
		log.Printf("restore state file: %v", err)
		http.Error(w, "无法写入恢复后的配置", http.StatusInternalServerError)
		return
	}

	targets := buildRouteTargets(restored.Routes)
	nextBuild := configuredBuildService(restored.Pipeline)

	var tunnelsToClose []*deviceTunnel
	var devicesToNotify []string

	a.mu.Lock()
	a.data = restored
	a.routeTargets = targets
	a.build = nextBuild
	a.admin = restored.Admin
	a.domain = restored.Domain
	clear(a.tickets)
	clear(a.authChallenges)
	clear(a.socialFlows)
	for id, timer := range a.offlineTimers {
		timer.Stop()
		delete(a.offlineTimers, id)
	}
	for devID, tunnel := range a.tunnels {
		dev, ok := restored.Devices[devID]
		prevDev := prevData.Devices[devID]
		if !ok || dev.Review != "" || dev.Hash != prevDev.Hash {
			tunnelsToClose = append(tunnelsToClose, tunnel)
			delete(a.tunnels, devID)
		} else {
			if dev.Paused {
				go tunnel.closeActiveStreams()
			}
			devicesToNotify = append(devicesToNotify, devID)
		}
	}
	a.mu.Unlock()

	go a.closeAllClientSessionStreams()
	for _, tunnel := range tunnelsToClose {
		go tunnel.close()
	}
	for _, devID := range devicesToNotify {
		go a.pushDeviceRoutes(devID)
	}

	newSession := a.issueSession("admin", loginLifetime, "")
	setSession(w, newSession)
	a.recordAudit("system", "warn", "恢复配置", "管理员", "", clientIP(r), fmt.Sprintf("已从备份恢复配置（%d 台设备，%d 条映射），并吊销旧会话", len(restored.Devices), len(restored.Routes)))
	http.Redirect(w, r, "/?sec=restored#security", http.StatusSeeOther)
}
