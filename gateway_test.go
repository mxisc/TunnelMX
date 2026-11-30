package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/bcrypt"
)

func TestGatewayLifecycle(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/socket" {
			ws, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			defer ws.CloseNow()
			kind, data, err := ws.Read(r.Context())
			if err == nil {
				_ = ws.Write(r.Context(), kind, data)
			}
			return
		}
		if _, err := r.Cookie(sessionCookie); err == nil {
			t.Error("gateway session reached the origin")
		}
		http.SetCookie(w, &http.Cookie{Name: "origin", Value: "cookie", Domain: "example.test"})
		_, _ = io.WriteString(w, "origin"+r.URL.RequestURI())
	}))
	defer origin.Close()

	path := filepath.Join(t.TempDir(), "state.json")
	admin, host := "panel.example.test", "nas.tunnel.example.test"
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("test-admin-password"), bcrypt.MinCost)
	viewerHash, _ := bcrypt.GenerateFromPassword([]byte("test-viewer-password"), bcrypt.MinCost)
	if err := createState(path, state{
		Admin: admin, Domain: "tunnel.example.test",
		AdminHash: string(adminHash), ViewerHash: string(viewerHash),
		Devices: map[string]device{}, Routes: map[string]route{},
	}); err != nil {
		t.Fatal(err)
	}
	app, err := loadApp(path)
	if err != nil {
		t.Fatal(err)
	}
	gateway := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == internal+"connect" {
			r.Host = admin
		}
		app.ServeHTTP(w, r)
	}))
	defer gateway.Close()
	defer app.closeTunnels()
	client := gateway.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	request := func(method, host, path, session string, form url.Values) *http.Response {
		t.Helper()
		req, err := http.NewRequest(method, gateway.URL+path, strings.NewReader(form.Encode()))
		if err != nil {
			t.Fatal(err)
		}
		req.Host = host
		if method == http.MethodPost {
			req.Header.Set("Origin", "https://"+admin)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		if session != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookie, Value: session})
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = res.Body.Close() })
		return res
	}
	status := func(res *http.Response, want int) {
		t.Helper()
		if res.StatusCode != want {
			data, _ := io.ReadAll(res.Body)
			t.Fatalf("got HTTP %d, want %d: %s", res.StatusCode, want, data)
		}
	}
	login := request("POST", admin, "/", "", url.Values{"password": {"test-admin-password"}})
	status(login, 303)
	adminSession := login.Cookies()[0].Value
	csrf := digest(adminSession)
	created := request("POST", admin, "/", adminSession, url.Values{
		"action": {"device-add"}, "name": {"test router"}, "csrf": {csrf},
	})
	status(created, 200)
	var config agentConfig
	if err := json.NewDecoder(created.Body).Decode(&config); err != nil {
		t.Fatal(err)
	}
	saved := request("POST", admin, "/", adminSession, url.Values{
		"action": {"route-save"}, "device": {config.Device}, "host": {"nas"}, "target": {origin.URL}, "csrf": {csrf},
	})
	status(saved, 303)
	reloaded, err := loadApp(path)
	if err != nil || reloaded.data.Routes[host].Target != origin.URL {
		t.Fatal("mapping did not persist", err)
	}

	challenge := request("GET", host, "/files?q=1", "", nil)
	status(challenge, 303)
	pageURL, _ := challenge.Location()
	status(request("GET", admin, pageURL.RequestURI(), "", nil), 200)
	authorized := request("POST", admin, pageURL.RequestURI(), "", url.Values{"password": {"test-viewer-password"}})
	status(authorized, 303)
	grantURL, _ := authorized.Location()
	grant := request("GET", host, grantURL.RequestURI(), "", nil)
	status(grant, 303)
	visitor := grant.Cookies()[0].Value
	status(request("GET", host, grantURL.RequestURI(), "", nil), 403)
	status(request("GET", host, "/files", visitor, nil), 503)
	status(request("GET", "missing.tunnel.example.test", "/", "", nil), 404)

	waitOnline := func(want bool) {
		t.Helper()
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
			app.mu.Lock()
			session := app.tunnels[config.Device]
			online := session != nil && !session.IsClosed()
			app.mu.Unlock()
			if online == want {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("device online did not become %t", want)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	address := "wss" + strings.TrimPrefix(gateway.URL, "https") + internal + "connect"
	run := func() {
		_ = reconnect(ctx, client, address, config)
	}
	go run()
	waitOnline(true)
	data := request("GET", host, "/files?q=1", visitor, nil)
	status(data, 200)
	body, _ := io.ReadAll(data.Body)
	if string(body) != "origin/files?q=1" || len(data.Cookies()) != 1 || data.Cookies()[0].Domain != "" {
		t.Fatalf("unexpected proxy response: %s %v", body, data.Cookies())
	}

	socketContext, cancelSocket := context.WithTimeout(ctx, 3*time.Second)
	defer cancelSocket()
	// Use the usual WebSocket upgrade with a transport that supplies the mapped Host.
	wsClient := &http.Client{Transport: setHost{client.Transport, host}}
	ws, _, err := websocket.Dial(socketContext, "wss"+strings.TrimPrefix(gateway.URL, "https")+"/socket",
		&websocket.DialOptions{HTTPClient: wsClient, HTTPHeader: http.Header{"Cookie": {sessionCookie + "=" + visitor}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.Write(socketContext, websocket.MessageText, []byte("echo")); err != nil {
		t.Fatal(err)
	}
	_, message, err := ws.Read(socketContext)
	_ = ws.CloseNow()
	if err != nil || string(message) != "echo" {
		t.Fatalf("WebSocket echo: %s %v", message, err)
	}

	app.mu.Lock()
	first := app.tunnels[config.Device]
	app.mu.Unlock()
	_ = first.Close()
	waitOnline(false)
	status(request("GET", host, "/", visitor, nil), 503)
	waitOnline(true)
	status(request("GET", host, "/", visitor, nil), 200)
	status(request("POST", admin, "/", adminSession, url.Values{
		"action": {"device-delete"}, "device": {config.Device}, "csrf": {csrf},
	}), 303)
	waitOnline(false)
	status(request("GET", host, "/", visitor, nil), 404)
}

type setHost struct {
	base http.RoundTripper
	host string
}

func (transport setHost) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Host = transport.host
	return transport.base.RoundTrip(r)
}
