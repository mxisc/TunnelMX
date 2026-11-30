package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestEnrollmentApproval(t *testing.T) {
	dir := t.TempDir()
	bootstrap, configPath := filepath.Join(dir, "bootstrap.json"), filepath.Join(dir, "agent.json")
	if err := os.WriteFile(bootstrap, []byte(`{"server":"https://panel.example.test"}`), 0600); err != nil {
		t.Fatal(err)
	}
	first, err := bootstrapAgent(configPath, bootstrap)
	if err != nil {
		t.Fatal(err)
	}
	again, err := bootstrapAgent(configPath, bootstrap)
	if err != nil || !bytes.Equal(first, again) {
		t.Fatalf("device identity changed: %v", err)
	}
	var identity agentConfig
	if err := json.Unmarshal(first, &identity); err != nil || !identity.Enroll {
		t.Fatal("missing enrollment identity", err)
	}

	app, session := testAdmin(t)
	deviceRequest := func(method, endpoint, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "https://"+app.admin+internal+endpoint, strings.NewReader(`{"Name":"OpenWrt router"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Lanrelay-Device", identity.Device)
		record := httptest.NewRecorder()
		app.ServeHTTP(record, req)
		return record
	}
	expectCode(t, deviceRequest("POST", "enroll", identity.Token), 202)
	expectCode(t, deviceRequest("POST", "enroll", identity.Token), 202)
	expectCode(t, deviceRequest("POST", "enroll", secret()), 403)
	expectCode(t, deviceRequest("GET", "connect", identity.Token), 401)
	expectCode(t, adminRequest(app, session, "POST", "/", url.Values{
		"action": {"route-save"}, "host": {"nas"}, "device": {identity.Device}, "target": {"http://192.168.1.10:5000"},
	}), 400)
	expectCode(t, adminRequest(app, session, "POST", "/", url.Values{
		"action": {"device-approve"}, "device": {identity.Device},
	}), 303)
	expectCode(t, deviceRequest("POST", "enroll", identity.Token), 204)
	expectCode(t, adminRequest(app, session, "POST", "/", url.Values{
		"action": {"route-save"}, "host": {"nas"}, "device": {identity.Device}, "target": {"http://192.168.1.10:5000"},
	}), 303)
	expectCode(t, adminRequest(app, session, "POST", "/", url.Values{
		"action": {"device-delete"}, "device": {identity.Device},
	}), 303)
	expectCode(t, deviceRequest("POST", "enroll", identity.Token), 403)
	expectCode(t, deviceRequest("GET", "connect", identity.Token), 401)
}

func TestBuildDispatchStatusAndDownload(t *testing.T) {
	var artifact bytes.Buffer
	writer := zip.NewWriter(&artifact)
	entry, err := writer.Create("lanrelay-openwrt-24.10-x86-64.ipk")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(entry, "test package bytes")
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var jobID string
	github := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path == "/signed-download" {
			if r.Header.Get("Authorization") != "" {
				t.Error("API token leaked to signed download")
			}
			_, _ = w.Write(artifact.Bytes())
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-build-token" {
			t.Error("missing API token")
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/dispatches"):
			var request struct {
				Ref    string
				Inputs map[string]string
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
			}
			jobID = request.Inputs["job_id"]
			if request.Ref != "main" || request.Inputs["server_url"] != "https://panel.example.test" ||
				request.Inputs["openwrt_version"] != "24.10" || request.Inputs["target"] != "x86-64" || !validHex(jobID, 24) {
				t.Errorf("invalid dispatch: %+v", request)
			}
			_ = json.NewEncoder(w).Encode(map[string]int64{"workflow_run_id": 10})
		case strings.HasSuffix(r.URL.Path, "/runs/10"):
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 10, "display_title": "LAN Relay package " + jobID, "status": "completed", "conclusion": "success"})
		case strings.HasSuffix(r.URL.Path, "/runs"):
			_ = json.NewEncoder(w).Encode(map[string]any{"workflow_runs": []map[string]any{
				{"id": 10, "display_title": "LAN Relay package " + jobID, "status": "completed", "conclusion": "success"},
			}})
		case strings.HasSuffix(r.URL.Path, "/runs/10/artifacts"):
			_ = json.NewEncoder(w).Encode(map[string]any{"artifacts": []map[string]any{{"id": 20, "name": "lanrelay-" + jobID}}})
		case strings.HasSuffix(r.URL.Path, "/artifacts/20/zip"):
			w.Header().Set("Location", "https://"+r.Host+"/signed-download")
			w.WriteHeader(302)
		default:
			http.NotFound(w, r)
		}
	}))
	defer github.Close()
	client := github.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	app, session := testAdmin(t)
	app.build = &buildService{repo: "tests/lanrelay", ref: "main", token: "test-build-token", base: github.URL, client: client}
	expectCode(t, adminRequest(app, "", "POST", internal+"build", nil), 401)
	expectCode(t, adminRequest(app, session, "POST", internal+"build", url.Values{
		"version": {"24.10"}, "target": {"x86-64"},
	}), 303)
	page := adminRequest(app, session, "GET", "/", nil)
	expectCode(t, page, 200)
	if !strings.Contains(page.Body.String(), "下载安装包") {
		t.Fatal("build download missing from dashboard")
	}
	mu.Lock()
	id := jobID
	mu.Unlock()
	download := adminRequest(app, session, "GET", internal+"build?id="+id, nil)
	expectCode(t, download, 200)
	if download.Body.String() != "test package bytes" || !strings.Contains(download.Header().Get("Content-Disposition"), ".ipk") {
		t.Fatal("dashboard did not serve the extracted installation package")
	}
}

func testAdmin(t *testing.T) (*app, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "state.json")
	if err := createState(file, state{Admin: "panel.example.test", Domain: "tunnel.example.test",
		Devices: map[string]device{}, Routes: map[string]route{},
	}); err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(file)
	if err != nil {
		t.Fatal(err)
	}
	return a, a.issue("admin", loginLifetime)
}

func adminRequest(a *app, session, method, path string, form url.Values) *httptest.ResponseRecorder {
	if form == nil {
		form = make(url.Values)
	}
	form.Set("csrf", digest(session))
	req := httptest.NewRequest(method, "https://"+a.admin+path, strings.NewReader(form.Encode()))
	req.Header.Set("Origin", "https://"+a.admin)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if session != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: session})
	}
	record := httptest.NewRecorder()
	a.ServeHTTP(record, req)
	return record
}

func expectCode(t *testing.T, w *httptest.ResponseRecorder, code int) {
	t.Helper()
	if w.Code != code {
		t.Fatalf("HTTP %d, expected %d: %s", w.Code, code, w.Body.String())
	}
}

func TestPipelineSettings(t *testing.T) {
	a, session := testAdmin(t)
	secretToken := "test-secret-pipeline-token"
	form := url.Values{"action": {"pipeline-save"}, "repo": {"owner/lanrelay"}, "ref": {"main"}, "token": {secretToken}}
	expectCode(t, adminRequest(a, session, "POST", "/", form), 303)
	reloaded, err := loadApp(a.file)
	if err != nil || reloaded.build == nil || reloaded.build.token != secretToken {
		t.Fatal("settings did not survive reload", err)
	}
	page := adminRequest(a, session, "GET", "/", nil)
	if strings.Contains(page.Body.String(), secretToken) || !strings.Contains(page.Body.String(), "owner/lanrelay") {
		t.Fatal("unexpected settings page content")
	}
	form.Del("token")
	form.Set("ref", "release")
	expectCode(t, adminRequest(a, session, "POST", "/", form), 303)
	if a.build.ref != "release" || a.build.token != secretToken {
		t.Fatal("updating the ref did not preserve the credential")
	}
	form.Set("repo", "owner/another")
	expectCode(t, adminRequest(a, session, "POST", "/", form), 400)
}
