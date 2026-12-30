package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	auditMaxEntries = 500
	auditCompactAt  = 1000
)

type auditEntry struct {
	Time     time.Time `json:"time"`
	Category string    `json:"category"` // "auth" | "device" | "route" | "system"
	Level    string    `json:"level"`    // "info" | "warn" | "error"
	Event    string    `json:"event"`
	Actor    string    `json:"actor,omitempty"`
	Target   string    `json:"target,omitempty"`
	IP       string    `json:"ip,omitempty"`
	Detail   string    `json:"detail,omitempty"`
}

type auditRow struct {
	TimeShort, TimeFull, Category, CategoryLabel, Level, Event, Actor, Target, IP, Detail string
}

type auditStore struct {
	mu            sync.Mutex
	path          string
	entries       []auditEntry
	diskLines     int
	proxyThrottle map[string]time.Time
}

func newAuditStore(statePath string) *auditStore {
	s := &auditStore{
		proxyThrottle: make(map[string]time.Time),
	}
	if statePath == "" {
		return s
	}
	s.path = filepath.Join(filepath.Dir(statePath), "audit.jsonl")
	f, err := os.Open(s.path)
	if err != nil {
		return s
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 16<<10), 256<<10)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var e auditEntry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			continue
		}
		s.diskLines++
		s.entries = append(s.entries, e)
		if len(s.entries) > auditMaxEntries {
			s.entries = append([]auditEntry(nil), s.entries[len(s.entries)-auditMaxEntries:]...)
		}
	}
	return s
}

func sanitizeAuditText(raw string, maxRunes int) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var b strings.Builder
	count := 0
	for _, r := range raw {
		if unicode.IsControl(r) {
			if r == '\n' || r == '\r' || r == '\t' {
				r = ' '
			} else {
				continue
			}
		}
		if count >= maxRunes {
			b.WriteString("…")
			break
		}
		b.WriteRune(r)
		count++
	}
	return b.String()
}

func auditCategoryLabel(category string) string {
	switch category {
	case "auth":
		return "登录鉴权"
	case "device":
		return "设备隧道"
	case "route":
		return "域名映射"
	case "system":
		return "系统运维"
	default:
		return "其他"
	}
}

func (s *auditStore) record(e auditEntry) {
	if s == nil {
		return
	}
	if e.Time.IsZero() {
		e.Time = time.Now()
	}
	if e.Category == "" {
		e.Category = "system"
	}
	if e.Level == "" {
		e.Level = "info"
	}
	e.Event = sanitizeAuditText(e.Event, 80)
	e.Actor = sanitizeAuditText(e.Actor, 80)
	e.Target = sanitizeAuditText(e.Target, 120)
	e.IP = sanitizeAuditText(e.IP, 64)
	e.Detail = sanitizeAuditText(e.Detail, 240)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.appendLocked(e)
}

func (s *auditStore) appendLocked(e auditEntry) {
	s.entries = append(s.entries, e)
	if len(s.entries) > auditMaxEntries {
		s.entries = append([]auditEntry(nil), s.entries[len(s.entries)-auditMaxEntries:]...)
	}
	if s.path == "" {
		return
	}
	raw, err := json.Marshal(e)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return
	}
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err == nil {
		_, writeErr := f.Write(append(raw, '\n'))
		closeErr := f.Close()
		if writeErr == nil && closeErr == nil {
			s.diskLines++
		}
	}
	if s.diskLines >= auditCompactAt {
		s.rewriteFileLocked()
	}
}

func (s *auditStore) rewriteFileLocked() {
	if s.path == "" {
		return
	}
	dir := filepath.Dir(s.path)
	_ = os.MkdirAll(dir, 0755)
	tmp, err := os.CreateTemp(dir, ".audit-*")
	if err != nil {
		return
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	for _, e := range s.entries {
		raw, err := json.Marshal(e)
		if err != nil {
			continue
		}
		if _, err := tmp.Write(append(raw, '\n')); err != nil {
			_ = tmp.Close()
			return
		}
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Close(); err != nil {
		return
	}
	if err := os.Chmod(tmpName, 0600); err != nil {
		return
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return
	}
	cleanup = false
	s.diskLines = len(s.entries)
}

func (s *auditStore) recordProxyError(host, ip, detail string) {
	if s == nil {
		return
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if last, ok := s.proxyThrottle[host]; ok && now.Sub(last) < 10*time.Second {
		return
	}
	if len(s.proxyThrottle) >= 256 {
		for k, t := range s.proxyThrottle {
			if now.Sub(t) >= 10*time.Second {
				delete(s.proxyThrottle, k)
			}
		}
	}
	s.proxyThrottle[host] = now
	s.appendLocked(auditEntry{
		Time:     now,
		Category: "system",
		Level:    "error",
		Event:    "转发异常",
		Actor:    "网关",
		Target:   sanitizeAuditText(host, 120),
		IP:       sanitizeAuditText(ip, 64),
		Detail:   sanitizeAuditText("转发 "+host+" 失败："+detail, 240),
	})
}

func formatAuditRow(e auditEntry) (actor, detail string) {
	actor = e.Actor
	if actor == "" {
		switch e.Category {
		case "device":
			actor = "设备"
		case "auth":
			actor = "访客"
		default:
			actor = "网关"
		}
	}
	detail = e.Detail
	if detail == "" {
		if e.Target != "" {
			detail = "目标：" + e.Target
		}
	} else if e.Target != "" && !strings.Contains(detail, e.Target) {
		detail = e.Target + " · " + detail
	}
	return actor, detail
}

func (s *auditStore) snapshotRows() []auditRow {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	copied := make([]auditEntry, len(s.entries))
	copy(copied, s.entries)
	s.mu.Unlock()

	rows := make([]auditRow, 0, len(copied))
	for i := len(copied) - 1; i >= 0; i-- {
		e := copied[i]
		local := e.Time.Local()
		actor, detail := formatAuditRow(e)
		rows = append(rows, auditRow{
			TimeShort:     local.Format("2006-01-02 15:04:05"),
			TimeFull:      local.Format("2006-01-02 15:04:05 MST"),
			Category:      e.Category,
			CategoryLabel: auditCategoryLabel(e.Category),
			Level:         e.Level,
			Event:         e.Event,
			Actor:         actor,
			Target:        e.Target,
			IP:            e.IP,
			Detail:        detail,
		})
	}
	return rows
}

func (s *auditStore) clear(ip string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = []auditEntry{{
		Time:     time.Now(),
		Category: "system",
		Level:    "warn",
		Event:    "清空日志",
		Actor:    "管理员",
		IP:       sanitizeAuditText(ip, 64),
		Detail:   "已清空历史审计日志",
	}}
	s.rewriteFileLocked()
}

func (a *app) recordAudit(category, level, event, actor, target, ip, detail string) {
	if a == nil || a.audit == nil {
		return
	}
	a.audit.record(auditEntry{
		Category: category,
		Level:    level,
		Event:    event,
		Actor:    actor,
		Target:   target,
		IP:       ip,
		Detail:   detail,
	})
}
