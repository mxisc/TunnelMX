package main

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

type rateBucket struct {
	count   int
	expires time.Time
}

// rateLimiter enforces a fixed-window per-client-IP request limit with bounded memory.
type rateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string]rateBucket
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		limit:   limit,
		window:  window,
		buckets: make(map[string]rateBucket),
	}
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || host == "" {
		host = r.RemoteAddr
	}
	peer, err := netip.ParseAddr(strings.TrimSpace(host))
	if err != nil {
		if host != "" {
			return host
		}
		return "unknown"
	}
	peer = peer.Unmap()
	if peer.IsLoopback() {
		if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
			if addr, err := netip.ParseAddr(realIP); err == nil {
				return addr.Unmap().String()
			}
		}
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			var fallback string
			for i := len(parts) - 1; i >= 0; i-- {
				addr, err := netip.ParseAddr(strings.TrimSpace(parts[i]))
				if err != nil {
					continue
				}
				addr = addr.Unmap()
				if fallback == "" {
					fallback = addr.String()
				}
				if !addr.IsLoopback() {
					return addr.String()
				}
			}
			if fallback != "" {
				return fallback
			}
		}
	}
	return peer.String()
}

func (l *rateLimiter) allow(r *http.Request) bool {
	if l == nil {
		return true
	}
	key := clientIP(r)
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.buckets) >= 4096 {
		for k, b := range l.buckets {
			if !now.Before(b.expires) {
				delete(l.buckets, k)
			}
		}
		for len(l.buckets) >= 4096 {
			var oldestKey string
			var oldestExp time.Time
			for k, b := range l.buckets {
				if oldestKey == "" || b.expires.Before(oldestExp) {
					oldestKey = k
					oldestExp = b.expires
				}
			}
			if oldestKey == "" {
				break
			}
			delete(l.buckets, oldestKey)
		}
	}

	b, ok := l.buckets[key]
	if !ok || !now.Before(b.expires) {
		l.buckets[key] = rateBucket{count: 1, expires: now.Add(l.window)}
		return true
	}
	if b.count >= l.limit {
		return false
	}
	b.count++
	l.buckets[key] = b
	return true
}
