package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFirstRunSetup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	gateway, err := openGateway(path)
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, host string, form url.Values) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "https://"+host+"/", strings.NewReader(form.Encode()))
		if method == http.MethodPost {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("Origin", "https://"+host)
		}
		result := httptest.NewRecorder()
		gateway.ServeHTTP(result, r)
		return result
	}
	page := request(http.MethodGet, "bootstrap.example.test", nil)
	expectCode(t, page, 200)
	if !strings.Contains(page.Body.String(), "初始化 Server") {
		t.Fatal("initialization form missing")
	}
	form := url.Values{"admin": {"Panel.Example.Test"}, "domain": {"example.test"},
		"admin_password": {"first-admin-password"}, "viewer_password": {"first-viewer-password"}}
	crossOrigin := httptest.NewRequest(http.MethodPost, "https://bootstrap.example.test/", strings.NewReader(form.Encode()))
	crossOrigin.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	crossOrigin.Header.Set("Origin", "https://evil.example.test")
	crossRec := httptest.NewRecorder()
	gateway.ServeHTTP(crossRec, crossOrigin)
	expectCode(t, crossRec, 403)

	badSetup := request(http.MethodPost, "bootstrap.example.test", form)
	expectCode(t, badSetup, 400)
	if got := badSetup.Header().Get("Referrer-Policy"); got != "same-origin" {
		t.Fatalf("expected Referrer-Policy same-origin on 400 setup, got %q", got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("invalid setup created state")
	}
	form.Set("domain", "tunnel.example.test")
	// Setup also accepts sha256: digests from the browser so plaintext passwords are not sent.
	shaForm := url.Values{
		"admin": {"Panel.Example.Test"}, "domain": {"tunnel.example.test"},
		"admin_password": {passwordDigestPrefix + digest("first-admin-password")},
		"viewer_password": {passwordDigestPrefix + digest("first-viewer-password")},
	}
	completed := request(http.MethodPost, "bootstrap.example.test", shaForm)
	expectCode(t, completed, 200)
	if !strings.Contains(completed.Body.String(), "https://panel.example.test/") {
		t.Fatal("missing configured login URL")
	}
	expectCode(t, request(http.MethodPost, "bootstrap.example.test", form), 404)
	expectCode(t, request(http.MethodPost, "panel.example.test", url.Values{"password": {"first-admin-password"}}), 303)
	restarted, err := openGateway(path)
	if err != nil || restarted.active == nil || restarted.active.admin != "panel.example.test" {
		t.Fatal("existing state did not bypass setup", err)
	}
}

func TestSetupLoginURL(t *testing.T) {
	if got := setupLoginURL("panel.localhost:8443", "panel.localhost"); got != "/" {
		t.Fatalf("same-host login should keep the current port, got %q", got)
	}
	if got := setupLoginURL("127.0.0.1:8080", "panel.example.test"); got != "https://panel.example.test/" {
		t.Fatalf("different-host login should use the configured domain, got %q", got)
	}
}
