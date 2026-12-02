package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testEd25519Pair(t *testing.T) (pubB64, privB64 string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(pub), base64.StdEncoding.EncodeToString(priv)
}

func TestManifestSignAndVerify(t *testing.T) {
	pubB64, privB64 := testEd25519Pair(t)
	otherPub, _ := testEd25519Pair(t)

	rawManifest, err := json.Marshal(updateManifest{
		Version: "v1.2.3",
		Notes:   "Hot update test",
		Artifacts: map[string]updateArtifact{
			currentPlatformKey(): {
				URL:    "https://releases.example.test/lanrelay",
				SHA256: strings.Repeat("a", 64),
				Size:   1024,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	signed, err := signUpdateManifest(rawManifest, privB64)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := verifySignedManifest(signed, pubB64)
	if err != nil {
		t.Fatalf("verify failed: %v", err)
	}
	if verified.Version != "v1.2.3" || verified.Artifacts[currentPlatformKey()].Size != 1024 {
		t.Fatalf("unexpected verified manifest: %+v", verified)
	}

	// Wrong public key must fail.
	if _, err := verifySignedManifest(signed, otherPub); err == nil {
		t.Fatal("expected verification failure with wrong public key")
	}

	// Tampered manifest bytes must fail.
	tampered := strings.Replace(string(signed), "v1.2.3", "v9.9.9", 1)
	if _, err := verifySignedManifest([]byte(tampered), pubB64); err == nil {
		t.Fatal("expected verification failure for tampered manifest")
	}
}

func TestUpdateSettingsAndPanel(t *testing.T) {
	a, session := testAdmin(t)
	pubB64, _ := testEd25519Pair(t)

	// Invalid public key rejected.
	expectCode(t, adminRequest(a, session, http.MethodPost, "/", url.Values{
		"action": {"update-save"}, "enabled": {"on"}, "manifest_url": {"https://releases.example.test/manifest.json"},
		"public_key": {"not-base64"}, "channel": {"stable"}, "check_interval_mins": {"60"},
	}), 400)

	// Invalid manifest URL (http://) rejected.
	expectCode(t, adminRequest(a, session, http.MethodPost, "/", url.Values{
		"action": {"update-save"}, "enabled": {"on"}, "manifest_url": {"http://releases.example.test/manifest.json"},
		"public_key": {pubB64}, "channel": {"stable"}, "check_interval_mins": {"60"},
	}), 400)

	// Valid settings persist across reload.
	expectCode(t, adminRequest(a, session, http.MethodPost, "/", url.Values{
		"action":              {"update-save"},
		"enabled":             {"on"},
		"auto_check":          {"on"},
		"allow_server_update": {"on"},
		"manifest_url":        {"https://releases.example.test/signed-manifest.json"},
		"public_key":          {pubB64},
		"channel":             {"beta"},
		"check_interval_mins": {"120"},
		"download_proxy":      {"https://proxy.example.test/?url={url}"},
	}), 303)

	reloaded, err := loadApp(a.file)
	if err != nil {
		t.Fatal(err)
	}
	cfg := reloaded.effectiveUpdateSettings()
	if !cfg.Enabled || !cfg.AutoCheck || !cfg.AllowServerUpdate || cfg.Channel != "beta" || cfg.CheckIntervalMins != 120 {
		t.Fatalf("unexpected persisted update settings: %+v", cfg)
	}

	reloadedSession := reloaded.issue("admin", loginLifetime)
	page := adminRequest(reloaded, reloadedSession, http.MethodGet, "/", nil)
	expectCode(t, page, 200)
	body := page.Body.String()
	if !strings.Contains(body, `id="hot-update"`) || !strings.Contains(body, "https://releases.example.test/signed-manifest.json") {
		t.Fatal("admin panel did not render hot-update settings")
	}
}

func TestApplyBinaryUpdateAndSelfTest(t *testing.T) {
	goodBin := []byte("#!/bin/sh\nif [ \"$1\" = \"version\" ]; then echo \"TunnelMX v9.9.9\"; exit 0; fi\nexit 0\n")
	badBin := []byte("#!/bin/sh\necho \"broken\" >&2\nexit 1\n")

	sum := sha256.Sum256(goodBin)
	goodSHA := hex.EncodeToString(sum[:])

	badSum := sha256.Sum256(badBin)
	badSHA := hex.EncodeToString(badSum[:])

	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/good":
			_, _ = w.Write(goodBin)
		case "/bad":
			_, _ = w.Write(badBin)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	exePath := filepath.Join(dir, "TunnelMX")
	if err := os.WriteFile(exePath, []byte("#!/bin/sh\necho old\n"), 0755); err != nil {
		t.Fatal(err)
	}

	// SHA-256 mismatch must be rejected without touching exePath.
	_, err := applyBinaryUpdate(context.Background(), srv.Client(), exePath, updateManifest{
		Version: "v9.9.9",
		Artifacts: map[string]updateArtifact{
			currentPlatformKey(): {URL: srv.URL + "/good", SHA256: strings.Repeat("0", 64)},
		},
	}, "")
	if err == nil {
		t.Fatal("expected SHA-256 mismatch error")
	}

	// Self-test failure (non-zero exit on `version`) must be rejected.
	_, err = applyBinaryUpdate(context.Background(), srv.Client(), exePath, updateManifest{
		Version: "v9.9.9",
		Artifacts: map[string]updateArtifact{
			currentPlatformKey(): {URL: srv.URL + "/bad", SHA256: badSHA},
		},
	}, "")
	if err == nil {
		t.Fatal("expected self-test failure error")
	}

	// Valid signed binary succeeds and creates backup.
	updated, err := applyBinaryUpdate(context.Background(), srv.Client(), exePath, updateManifest{
		Version: "v9.9.9",
		Artifacts: map[string]updateArtifact{
			currentPlatformKey(): {URL: srv.URL + "/good", SHA256: goodSHA, Size: int64(len(goodBin))},
		},
	}, "")
	if err != nil || !updated {
		t.Fatalf("expected successful update, updated=%v err=%v", updated, err)
	}
	got, err := os.ReadFile(exePath)
	if err != nil || string(got) != string(goodBin) {
		t.Fatalf("executable was not replaced cleanly: %v", err)
	}
	if _, err := os.Stat(exePath + ".bak"); err != nil {
		t.Fatalf("expected backup file: %v", err)
	}
}

func TestTunnelPushUpdateAndDeviceEndpoint(t *testing.T) {
	pubB64, privB64 := testEd25519Pair(t)
	rawManifest, _ := json.Marshal(updateManifest{
		Version: appVersion, // same version so agent does not attempt to overwrite test binary
		Artifacts: map[string]updateArtifact{
			currentPlatformKey(): {URL: "https://releases.example.test/bin", SHA256: strings.Repeat("b", 64)},
		},
	})
	signed, err := signUpdateManifest(rawManifest, privB64)
	if err != nil {
		t.Fatal(err)
	}
	manifestSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(signed)
	}))
	defer manifestSrv.Close()

	a, session := testAdmin(t)
	a.updateClient = manifestSrv.Client()
	devID := secret()[:24]
	devToken := secret()
	data := a.data
	data.Devices[devID] = device{Name: "openwrt-box", Hash: digest(devToken)}
	data.Update = &updateSettings{
		Enabled:           true,
		AutoCheck:         true,
		CheckIntervalMins: 60,
		Channel:           "stable",
		ManifestURL:       manifestSrv.URL + "/signed-manifest.json",
		PublicKey:         pubB64,
	}
	if err := a.save(data); err != nil {
		t.Fatal(err)
	}

	gw := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Host = a.admin
		a.ServeHTTP(w, r)
	}))
	defer gw.Close()
	defer a.closeTunnels()

	client := gw.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	// Unauthenticated /.lanrelay/update must fail with 401.
	unauthReq, _ := http.NewRequest(http.MethodGet, gw.URL+internal+"update", nil)
	unauthRes, err := client.Do(unauthReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = unauthRes.Body.Close()
	if unauthRes.StatusCode != 401 {
		t.Fatalf("expected 401 for unauthenticated update endpoint, got %d", unauthRes.StatusCode)
	}

	// Authenticated device gets signed manifest policy.
	authReq, _ := http.NewRequest(http.MethodGet, gw.URL+internal+"update", nil)
	authReq.Header.Set("Authorization", "Bearer "+devToken)
	authReq.Header.Set("X-Lanrelay-Device", devID)
	authRes, err := client.Do(authReq)
	if err != nil {
		t.Fatal(err)
	}
	var policy updatePolicyResponse
	if err := json.NewDecoder(authRes.Body).Decode(&policy); err != nil {
		t.Fatal(err)
	}
	_ = authRes.Body.Close()
	if authRes.StatusCode != 200 || !policy.Enabled || len(policy.SignedManifest) == 0 {
		t.Fatalf("unexpected update policy response: status=%d %+v", authRes.StatusCode, policy)
	}

	// Connect agent tunnel and verify Version/Platform + real-time push command over yamux.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wsURL := "wss" + strings.TrimPrefix(gw.URL, "https") + internal + "connect"
	go func() {
		_ = reconnect(ctx, client, wsURL, agentConfig{Server: gw.URL, Device: devID, Token: devToken})
	}()

	var online bool
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
		a.mu.Lock()
		tun := a.tunnels[devID]
		online = tun != nil && tun.session != nil && !tun.session.IsClosed()
		a.mu.Unlock()
		if online {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !online {
		t.Fatal("agent tunnel did not come online")
	}

	panelHTML := adminRequest(a, session, http.MethodGet, "/", nil).Body.String()
	if !strings.Contains(panelHTML, currentPlatformKey()) || !strings.Contains(panelHTML, `value="update-push-device"`) {
		t.Fatal("device platform or per-device update button missing from admin panel")
	}

	expectCode(t, adminRequest(a, session, http.MethodPost, "/", url.Values{
		"action": {"update-push-device"}, "device": {devID},
	}), 303)

	afterPushHTML := adminRequest(a, session, http.MethodGet, "/", nil).Body.String()
	if !strings.Contains(afterPushHTML, "已推送热更新") {
		t.Fatal("per-device update push status missing from admin panel")
	}

	// Even when hot-update is disabled, approved devices still render an update button/link.
	expectCode(t, adminRequest(a, session, http.MethodPost, "/", url.Values{
		"action": {"update-save"}, "channel": {"stable"}, "check_interval_mins": {"60"},
	}), 303)
	disabledHTML := adminRequest(a, session, http.MethodGet, "/", nil).Body.String()
	if !strings.Contains(disabledHTML, `href="#hot-update"`) || !strings.Contains(disabledHTML, "更新</a>") {
		t.Fatal("expected per-device update guidance link when hot-update is disabled")
	}
}
