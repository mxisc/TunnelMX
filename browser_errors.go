package main

import (
	"context"
	"net/http"
	"strings"
)

type browserError struct {
	message string
	status  int
	section string
}

type browserErrorKey struct{}

func wantsHTML(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}

// Capture only plain-text errors produced by TunnelMX page handlers.
type browserErrorWriter struct {
	http.ResponseWriter
	status     int
	pjax       bool
	redirected bool
	message    strings.Builder
}

func (w *browserErrorWriter) WriteHeader(status int) {
	if w.pjax && status == http.StatusSeeOther && w.Header().Get("Location") != "" {
		w.Header().Set("X-TunnelMX-Location", w.Header().Get("Location"))
		w.Header().Del("Location")
		w.Header().Del("Content-Type")
		w.Header().Del("Content-Length")
		w.redirected = true
		w.ResponseWriter.WriteHeader(http.StatusNoContent)
		return
	}
	if status >= 400 && strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
		w.status = status
		return
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *browserErrorWriter) Write(data []byte) (int, error) {
	if w.redirected {
		return len(data), nil
	}
	if w.status != 0 {
		return w.message.Write(data)
	}
	return w.ResponseWriter.Write(data)
}

func serveBrowserPage(w http.ResponseWriter, r *http.Request, handler http.HandlerFunc, panel http.HandlerFunc) {
	if !wantsHTML(r) {
		handler(w, r)
		return
	}
	result := &browserErrorWriter{ResponseWriter: w, pjax: r.Header.Get("X-TunnelMX-PJAX") == "1"}
	handler(result, r)
	if result.status == 0 {
		return
	}

	failure := browserError{message: strings.TrimSpace(result.message.String()), status: result.status}
	w.Header().Set("Cache-Control", "no-store")
	if panel != nil && r.Method == http.MethodPost {
		failure.section = panelErrorSection(r)
		retry := r.Clone(context.WithValue(r.Context(), browserErrorKey{}, failure))
		retry.Method = http.MethodGet
		retry.URL.Path, retry.URL.RawQuery = "/", ""
		panel(w, retry)
		return
	}
	writeBrowserError(w, r, failure.message, failure.status)
}

func writeBrowserError(w http.ResponseWriter, r *http.Request, message string, status int) {
	if !wantsHTML(r) {
		http.Error(w, message, status)
		return
	}
	switch message {
	case "404 page not found":
		message = "找不到此页面"
	case "method not allowed":
		message = "此页面不支持该请求方式"
	case "unauthorized":
		message = "请重新登录"
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
	renderStatus(w, "request-error", page{LoginError: message, GuestRetry: "/"}, status)
}

func panelErrorSection(r *http.Request) string {
	action := r.PostForm.Get("action")
	switch {
	case action == "pipeline-save":
		return "packages"
	case strings.HasPrefix(action, "route-"):
		return "routes"
	case action == "access-save", strings.HasPrefix(action, "guest-"):
		return "access"
	case action == "security-save", action == "notify-test", action == "state-export", r.URL.Path == internal+"restore", strings.HasPrefix(action, "bruteforce-"):
		return "security"
	case action == "password-change":
		if r.PostForm.Get("password_type") == "viewer" {
			return "access"
		}
		return "security"
	case strings.HasPrefix(action, "update-") && action != "update-push-device":
		return "updates"
	case r.URL.Path == internal+"build", action == "build-delete":
		return "packages"
	default:
		return "devices"
	}
}
