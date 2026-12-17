package main

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type bruteForceSettings struct {
	Enabled      bool `json:"enabled"`
	MaxFailures  int  `json:"max_failures"`
	WindowMins   int  `json:"window_mins"`
	LockMinutes  int  `json:"lock_minutes"`
	ProtectGuest bool `json:"protect_guest"`
}

func defaultBruteForceSettings() bruteForceSettings {
	return bruteForceSettings{
		Enabled:      true,
		MaxFailures:  5,
		WindowMins:   15,
		LockMinutes:  30,
		ProtectGuest: true,
	}
}

// effectiveBruteForceSettings must be called with a.mu held.
func (a *app) effectiveBruteForceSettings() bruteForceSettings {
	cfg := defaultBruteForceSettings()
	if a.data.BruteForce == nil {
		return cfg
	}
	saved := *a.data.BruteForce
	cfg.Enabled = saved.Enabled
	cfg.ProtectGuest = saved.ProtectGuest
	if saved.MaxFailures > 0 {
		cfg.MaxFailures = saved.MaxFailures
	}
	if saved.WindowMins > 0 {
		cfg.WindowMins = saved.WindowMins
	}
	if saved.LockMinutes > 0 {
		cfg.LockMinutes = saved.LockMinutes
	}
	return cfg
}

type bruteEntry struct {
	failures     int
	windowStart  time.Time
	lastFail     time.Time
	blockedAt    time.Time
	blockedUntil time.Time
	reason       string
	target       string
}

type bruteBlockedRow struct {
	IP        string
	Reason    string
	Target    string
	BlockedAt string
	ExpiresAt string
	Remaining string
	Failures  int
}

type bruteGuard struct {
	mu      sync.Mutex
	entries map[string]bruteEntry
}

func newBruteGuard() *bruteGuard {
	return &bruteGuard{
		entries: make(map[string]bruteEntry),
	}
}

func (g *bruteGuard) pruneLocked(now time.Time, window time.Duration) {
	if len(g.entries) < 4096 {
		return
	}
	for k, e := range g.entries {
		if now.Before(e.blockedUntil) {
			continue
		}
		if e.blockedUntil.IsZero() && now.Sub(e.windowStart) < window {
			continue
		}
		delete(g.entries, k)
	}
	for len(g.entries) >= 4096 {
		var oldestKey string
		var oldestTime time.Time
		for k, e := range g.entries {
			if oldestKey == "" || e.lastFail.Before(oldestTime) {
				oldestKey = k
				oldestTime = e.lastFail
			}
		}
		if oldestKey == "" {
			break
		}
		delete(g.entries, oldestKey)
	}
}

func (g *bruteGuard) check(ip string, cfg bruteForceSettings, isGuest bool) (bool, time.Duration) {
	if g == nil || !cfg.Enabled || (isGuest && !cfg.ProtectGuest) || ip == "" {
		return false, 0
	}
	now := time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.entries[ip]
	if !ok {
		return false, 0
	}
	if now.Before(e.blockedUntil) {
		return true, e.blockedUntil.Sub(now)
	}
	return false, 0
}

func (g *bruteGuard) recordFailure(ip, reason, target string, cfg bruteForceSettings, isGuest bool) (justBlocked bool, attemptsLeft int, lockFor time.Duration) {
	if g == nil || !cfg.Enabled || (isGuest && !cfg.ProtectGuest) || ip == "" {
		return false, 0, 0
	}
	now := time.Now()
	window := time.Duration(cfg.WindowMins) * time.Minute
	lockDur := time.Duration(cfg.LockMinutes) * time.Minute

	g.mu.Lock()
	defer g.mu.Unlock()
	g.pruneLocked(now, window)

	e, ok := g.entries[ip]
	if !ok || (!e.blockedUntil.IsZero() && !now.Before(e.blockedUntil)) || now.Sub(e.windowStart) >= window {
		e = bruteEntry{windowStart: now}
	}
	e.failures++
	e.lastFail = now
	e.reason = reason
	e.target = target

	if e.failures >= cfg.MaxFailures {
		e.blockedAt = now
		e.blockedUntil = now.Add(lockDur)
		g.entries[ip] = e
		return true, 0, lockDur
	}
	g.entries[ip] = e
	return false, cfg.MaxFailures - e.failures, 0
}

func (g *bruteGuard) recordSuccess(ip string) {
	if g == nil || ip == "" {
		return
	}
	g.mu.Lock()
	delete(g.entries, ip)
	g.mu.Unlock()
}

func (g *bruteGuard) unblock(ip string) bool {
	if g == nil || ip == "" {
		return false
	}
	now := time.Now()
	g.mu.Lock()
	e, ok := g.entries[ip]
	active := ok && now.Before(e.blockedUntil)
	delete(g.entries, ip)
	g.mu.Unlock()
	return active
}

func (g *bruteGuard) clearAll() int {
	if g == nil {
		return 0
	}
	now := time.Now()
	g.mu.Lock()
	count := 0
	for _, e := range g.entries {
		if now.Before(e.blockedUntil) {
			count++
		}
	}
	clear(g.entries)
	g.mu.Unlock()
	return count
}

func (g *bruteGuard) snapshotBlocked() []bruteBlockedRow {
	if g == nil {
		return nil
	}
	now := time.Now()
	type item struct {
		ip    string
		entry bruteEntry
	}
	g.mu.Lock()
	var list []item
	for ip, e := range g.entries {
		if !now.Before(e.blockedUntil) {
			if !e.blockedUntil.IsZero() {
				delete(g.entries, ip)
			}
			continue
		}
		list = append(list, item{ip: ip, entry: e})
	}
	g.mu.Unlock()

	sort.Slice(list, func(i, j int) bool {
		if !list[i].entry.blockedAt.Equal(list[j].entry.blockedAt) {
			return list[i].entry.blockedAt.After(list[j].entry.blockedAt)
		}
		return list[i].ip < list[j].ip
	})

	rows := make([]bruteBlockedRow, 0, len(list))
	for _, it := range list {
		rem := it.entry.blockedUntil.Sub(now)
		rows = append(rows, bruteBlockedRow{
			IP:        it.ip,
			Reason:    it.entry.reason,
			Target:    it.entry.target,
			BlockedAt: it.entry.blockedAt.Local().Format("2006-01-02 15:04:05"),
			ExpiresAt: it.entry.blockedUntil.Local().Format("2006-01-02 15:04:05"),
			Remaining: formatLockDuration(rem),
			Failures:  it.entry.failures,
		})
	}
	return rows
}

func formatLockDuration(d time.Duration) string {
	if d <= 0 {
		return "1 秒"
	}
	totalSecs := int((d + time.Second - 1) / time.Second)
	if totalSecs < 60 {
		return fmt.Sprintf("%d 秒", totalSecs)
	}
	mins := (totalSecs + 59) / 60
	if mins < 60 {
		return fmt.Sprintf("%d 分钟", mins)
	}
	hours := mins / 60
	remMins := mins % 60
	if remMins == 0 {
		return fmt.Sprintf("%d 小时", hours)
	}
	return fmt.Sprintf("%d 小时 %d 分钟", hours, remMins)
}

func formatBruteBlockedMessage(rem time.Duration) string {
	return "登录失败次数过多，当前 IP 已被临时封禁，请 " + formatLockDuration(rem) + " 后再试"
}

// saveBruteForceSettings runs under a.saveMu after admin session and CSRF checks.
func (a *app) saveBruteForceSettings(w http.ResponseWriter, r *http.Request) {
	maxFailures, err := strconv.Atoi(strings.TrimSpace(r.PostForm.Get("max_failures")))
	if err != nil || maxFailures < 3 || maxFailures > 50 {
		http.Error(w, "失败次数阈值需为 3–50 次", http.StatusBadRequest)
		return
	}
	windowMins, err := strconv.Atoi(strings.TrimSpace(r.PostForm.Get("window_mins")))
	if err != nil || windowMins < 1 || windowMins > 1440 {
		http.Error(w, "统计窗口需为 1–1440 分钟", http.StatusBadRequest)
		return
	}
	lockMins, err := strconv.Atoi(strings.TrimSpace(r.PostForm.Get("lock_minutes")))
	if err != nil || lockMins < 1 || lockMins > 10080 {
		http.Error(w, "封禁时长需为 1–10080 分钟", http.StatusBadRequest)
		return
	}
	cfg := bruteForceSettings{
		Enabled:      r.PostForm.Get("enabled") == "on",
		MaxFailures:  maxFailures,
		WindowMins:   windowMins,
		LockMinutes:  lockMins,
		ProtectGuest: r.PostForm.Get("protect_guest") == "on",
	}

	a.mu.RLock()
	data := a.data
	a.mu.RUnlock()
	data.BruteForce = &cfg
	if err := a.commitState(data); err != nil {
		http.Error(w, "无法保存防爆破配置", http.StatusInternalServerError)
		return
	}
	detail := "已关闭"
	if cfg.Enabled {
		detail = fmt.Sprintf("已启用 · %d 分钟内失败 %d 次封禁 %d 分钟", cfg.WindowMins, cfg.MaxFailures, cfg.LockMinutes)
	} else {
		a.brute.clearAll()
	}
	a.recordAudit("system", "info", "保存防爆破设置", "管理员", "", clientIP(r), detail)
	http.Redirect(w, r, "/?sec=saved#system", http.StatusSeeOther)
}

func (a *app) unblockBruteIP(w http.ResponseWriter, r *http.Request) {
	ip := strings.TrimSpace(r.PostForm.Get("ip"))
	if ip != "" && a.brute.unblock(ip) {
		a.recordAudit("auth", "info", "解除 IP 封禁", "管理员", ip, clientIP(r), "")
	}
	http.Redirect(w, r, "/?sec=unblocked#system", http.StatusSeeOther)
}

func (a *app) clearBruteBans(w http.ResponseWriter, r *http.Request) {
	if n := a.brute.clearAll(); n > 0 {
		a.recordAudit("auth", "warn", "清空封禁列表", "管理员", "", clientIP(r), fmt.Sprintf("解除 %d 个 IP", n))
	}
	http.Redirect(w, r, "/?sec=cleared#system", http.StatusSeeOther)
}
