package main

import (
	"bytes"
	"encoding/json"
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
		"action": {"device-rename"}, "device": {identity.Device}, "name": {"  客厅软路由  "},
	}), 303)
	expectCode(t, deviceRequest("POST", "enroll", identity.Token), 204)
	reloaded, err := loadApp(app.file)
	if err != nil || reloaded.data.Devices[identity.Device].Name != "客厅软路由" {
		t.Fatal("renamed device did not persist after enrollment and reload", err)
	}

	expectCode(t, adminRequest(app, session, "POST", "/", url.Values{
		"action": {"route-save"}, "host": {"nas"}, "device": {identity.Device}, "target": {"http://192.168.1.10:5000"},
	}), 303)
	expectCode(t, adminRequest(app, session, "POST", "/", url.Values{
		"action": {"device-delete"}, "device": {identity.Device},
	}), 303)
	expectCode(t, deviceRequest("POST", "enroll", identity.Token), 403)
	expectCode(t, deviceRequest("GET", "connect", identity.Token), 401)
	expectCode(t, adminRequest(app, session, "POST", "/", url.Values{
		"action": {"device-purge"}, "device": {identity.Device},
	}), 303)
	if _, exists := app.data.Devices[identity.Device]; exists {
		t.Fatal("rejected device was not purged")
	}
}

func TestBuildDispatchStatusAndDownload(t *testing.T) {
	var mu sync.Mutex
	var jobID string
	newArtifactName := true
	github := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer test-build-token" {
			t.Error("missing API token")
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/dispatches"):
			var request struct {
				Ref              string
				ReturnRunDetails bool `json:"return_run_details"`
				Inputs           map[string]string
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
			}
			jobID = request.Inputs["job_id"]
			if !request.ReturnRunDetails || request.Ref != "main" || request.Inputs["server_url"] != "https://panel.example.test" ||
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
			name := "lanrelay-" + jobID
			if newArtifactName {
				name = "TunnelMX-x86-64.ipk"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"artifacts": []map[string]any{{"id": 20, "name": name}}})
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
	link := "https://github.com/tests/lanrelay/actions/runs/10/artifacts/20"
	if !strings.Contains(page.Body.String(), link) {
		t.Fatal("build download missing from dashboard")
	}
	mu.Lock()
	id := jobID
	mu.Unlock()
	download := adminRequest(app, session, "GET", internal+"build?id="+id, nil)
	expectCode(t, download, 303)
	if download.Header().Get("Location") != link {
		t.Fatal("legacy download did not redirect to GitHub")
	}
	app.build.accelerator = "https://proxy.example/?url={url}"
	accelerated := adminRequest(app, session, "GET", "/?fragment=package-jobs", nil)
	expectCode(t, accelerated, 200)
	if !strings.Contains(accelerated.Body.String(), "https://proxy.example/?url="+url.QueryEscape(link)) ||
		!strings.Contains(accelerated.Body.String(), "复制链接") {
		t.Fatal("dashboard did not render the accelerated link")
	}
	app.build.accelerator = "https://proxy.example/{url}"
	pathLink := "https://proxy.example/" + link
	accelerated = adminRequest(app, session, "GET", "/?fragment=package-jobs", nil)
	expectCode(t, accelerated, 200)
	if !strings.Contains(accelerated.Body.String(), pathLink) {
		t.Fatal("dashboard did not preserve the GitHub URL in the proxy path")
	}
	download = adminRequest(app, session, "GET", internal+"build?id="+id, nil)
	expectCode(t, download, 303)
	if download.Header().Get("Location") != pathLink {
		t.Fatal("download did not redirect to the path-based proxy URL")
	}
	mu.Lock()
	newArtifactName = false
	mu.Unlock()
	app.build.mu.Lock()
	clear(app.build.cache)
	app.build.mu.Unlock()
	old := adminRequest(app, session, "GET", "/?fragment=package-jobs", nil)
	expectCode(t, old, 200)
	if strings.Contains(old.Body.String(), "data-build-id") || !strings.Contains(old.Body.String(), "暂无打包任务") {
		t.Fatal("dashboard displayed a legacy archive")
	}

	// Desktop artifact name keeps OS prefix and build-delete removes record.
	if name := (&buildService{repo: "tests/lanrelay"}); name != nil {
		expectCode(t, adminRequest(app, session, "POST", "/", url.Values{"action": {"build-delete"}, "build": {id}}), 303)
		if _, exists := app.data.Builds[id]; exists {
			t.Fatal("build-delete did not remove job")
		}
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
	form := url.Values{"action": {"pipeline-save"}, "repo": {"owner/lanrelay"}, "ref": {"main"}, "token": {secretToken}, "accelerator": {"https://proxy.example/?url={url}"}}
	expectCode(t, adminRequest(a, session, "POST", "/", form), 303)
	reloaded, err := loadApp(a.file)
	if err != nil || reloaded.build == nil || reloaded.build.token != secretToken || reloaded.build.accelerator != form.Get("accelerator") {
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

func TestBrowserErrors(t *testing.T) {
	a, session := testAdmin(t)
	const message = "GitHub 加速链接必须是 HTTPS 地址"
	form := url.Values{
		"csrf": {digest(session)}, "action": {"pipeline-save"}, "repo": {"owner/lanrelay"},
		"ref": {"release"}, "token": {"test-secret"}, "accelerator": {"http://proxy.example/{url}"},
	}
	request := func(method, path, accept string, values url.Values) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "https://"+a.admin+path, strings.NewReader(values.Encode()))
		r.Header.Set("Origin", "https://"+a.admin)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Accept", accept)
		r.Header.Set("X-TunnelMX-PJAX", "1")
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: session})
		result := httptest.NewRecorder()
		a.ServeHTTP(result, r)
		return result
	}

	panel := request(http.MethodPost, "/", "text/html", form)
	expectCode(t, panel, http.StatusBadRequest)
	body := panel.Body.String()
	if !strings.Contains(body, message) || !strings.Contains(body, `data-panel-error="pipeline"`) ||
		!strings.Contains(body, form.Get("accelerator")) || strings.Contains(body, form.Get("token")) {
		t.Fatal("expected the settings error and non-secret fields in the admin panel")
	}

	build := request(http.MethodPost, internal+"build", "text/html", nil)
	expectCode(t, build, http.StatusServiceUnavailable)
	if !strings.Contains(build.Body.String(), `data-panel-error="packages"`) {
		t.Fatal("expected the build error in the admin panel")
	}

	missing := request(http.MethodGet, "/missing", "text/html", nil)
	expectCode(t, missing, http.StatusNotFound)
	if !strings.Contains(missing.Body.String(), "找不到此页面") || !strings.Contains(missing.Body.String(), "返回首页") {
		t.Fatal("expected an HTML error page with a way back")
	}

	form.Set("accelerator", "https://proxy.example/{url}")
	pjax := request(http.MethodPost, "/", "text/html", form)
	expectCode(t, pjax, http.StatusNoContent)
	if pjax.Header().Get("X-TunnelMX-Location") != "/#pipeline" || pjax.Header().Get("Location") != "" || pjax.Body.Len() != 0 {
		t.Fatal("expected a same-document PJAX redirect with its section intact")
	}

	form.Set("accelerator", "http://proxy.example/{url}")
	plain := request(http.MethodPost, "/", "*/*", form)
	expectCode(t, plain, http.StatusBadRequest)
	if !strings.HasPrefix(plain.Header().Get("Content-Type"), "text/plain") || !strings.Contains(plain.Body.String(), message) {
		t.Fatal("expected plain text for non-browser clients")
	}
}
