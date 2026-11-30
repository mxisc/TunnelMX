package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
)

const workflow = "package-openwrt.yml"
const packageLimit = 24 << 20

var repoPattern = regexp.MustCompile("^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$")

type buildJob struct {
	ID, Version, Target, Repo string
	Created                   time.Time
	RunID                     int64 `json:",omitempty"`
}

type buildRow struct {
	buildJob
	Status, RunURL string
	Download       bool
}

type buildService struct {
	repo, ref, token, base string
	client                 *http.Client
}

type workflowRun struct {
	ID         int64
	Display    string `json:"display_title"`
	Status     string
	Conclusion string
}

type pipelineSettings struct {
	Repo, Ref, Token string
}

func configuredBuildService(settings *pipelineSettings) *buildService {
	repo, token := os.Getenv("LANRELAY_GITHUB_REPO"), os.Getenv("LANRELAY_GITHUB_TOKEN")
	ref := os.Getenv("LANRELAY_GITHUB_REF")
	if settings != nil {
		repo, ref, token = settings.Repo, settings.Ref, settings.Token
	}
	if !repoPattern.MatchString(repo) || token == "" {
		return nil
	}
	if ref == "" {
		ref = "main"
	}
	return &buildService{repo: repo, ref: ref, token: token, base: "https://api.github.com",
		client: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}
}

func validBuild(version, target string) bool {
	return (version == "24.10" || version == "25.12") && (target == "x86-64" || target == "armsr-armv8")
}

func (b *buildService) request(ctx context.Context, method, endpoint string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, b.base+"/repos/"+b.repo+"/actions/"+endpoint, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+b.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return b.client.Do(req)
}

func (b *buildService) dispatch(ctx context.Context, job buildJob, origin string) (int64, error) {
	payload, err := json.Marshal(map[string]any{"ref": b.ref, "inputs": map[string]string{
		"job_id": job.ID, "server_url": origin, "openwrt_version": job.Version, "target": job.Target,
	}})
	if err != nil {
		return 0, err
	}
	resp, err := b.request(ctx, "POST", "workflows/"+workflow+"/dispatches", bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("GitHub dispatch: HTTP %d", resp.StatusCode)
	}
	if resp.StatusCode == http.StatusNoContent {
		return 0, nil
	}
	var details struct {
		RunID int64 `json:"workflow_run_id"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&details); err != nil {
		return 0, err
	}
	return details.RunID, nil
}

func (b *buildService) runs(ctx context.Context, since time.Time) (map[string]workflowRun, error) {
	query := url.Values{"event": {"workflow_dispatch"}, "created": {">=" + since.Add(-time.Minute).Format(time.RFC3339)}, "per_page": {"100"}}
	resp, err := b.request(ctx, "GET", "workflows/"+workflow+"/runs?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub workflow runs: HTTP %d", resp.StatusCode)
	}
	var result struct {
		Runs []workflowRun `json:"workflow_runs"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&result); err != nil {
		return nil, err
	}
	runs := make(map[string]workflowRun)
	for _, run := range result.Runs {
		id, matches := strings.CutPrefix(run.Display, "LAN Relay package ")
		if matches && validHex(id, 24) {
			runs[id] = run
		}
	}
	return runs, nil
}

func (b *buildService) jobRun(ctx context.Context, job buildJob) (workflowRun, error) {
	if job.RunID == 0 {
		runs, err := b.runs(ctx, job.Created)
		return runs[job.ID], err
	}
	resp, err := b.request(ctx, "GET", fmt.Sprintf("runs/%d", job.RunID), nil)
	if err != nil {
		return workflowRun{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return workflowRun{}, errors.New("workflow run unavailable")
	}
	var run workflowRun
	err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&run)
	if run.ID != job.RunID || run.Display != "LAN Relay package "+job.ID {
		return workflowRun{}, errors.New("unrecognized workflow run")
	}
	return run, err
}

func buildRows(ctx context.Context, jobs map[string]buildJob, service *buildService) []buildRow {
	rows := make([]buildRow, 0, len(jobs))
	for _, job := range jobs {
		rows = append(rows, buildRow{buildJob: job, Status: "等待流水线"})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Created.After(rows[j].Created) })
	if len(rows) == 0 || service == nil {
		return rows
	}
	timeout, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	runs, err := service.runs(timeout, rows[len(rows)-1].Created)
	for index := range rows {
		row := &rows[index]
		if err != nil || row.Repo != service.repo {
			row.Status = "暂时无法查询"
			continue
		}
		run, ok := runs[row.ID]
		if !ok && row.RunID > 0 {
			if found, err := service.jobRun(timeout, row.buildJob); err == nil {
				run, ok = found, true
			}
		}
		if !ok {
			if time.Since(row.Created) > 5*time.Minute {
				row.Status = "未找到构建，请重试"
			}
			continue
		}
		row.RunURL = fmt.Sprintf("https://github.com/%s/actions/runs/%d", service.repo, run.ID)
		switch {
		case run.Conclusion == "success":
			row.Status, row.Download = "可下载", true
		case run.Status == "completed":
			row.Status = "构建未成功 · " + run.Conclusion
		case run.Status == "in_progress":
			row.Status = "正在打包"
		default:
			row.Status = "已排队"
		}
	}
	return rows
}

func (a *app) buildHTTP(w http.ResponseWriter, r *http.Request) {
	id := readSession(r)
	a.mu.Lock()
	allowed := a.valid(id, "admin", false)
	service := a.build
	a.mu.Unlock()
	if !allowed {
		http.Error(w, "请登录", http.StatusUnauthorized)
		return
	}
	if service == nil {
		http.Error(w, "尚未配置 GitHub Actions", http.StatusServiceUnavailable)
		return
	}
	switch r.Method {
	case http.MethodPost:
		if !parseForm(w, r, a.admin) {
			return
		}
		if r.PostForm.Get("csrf") != digest(id) {
			http.Error(w, "表单已失效", http.StatusForbidden)
			return
		}
		version, target := r.PostForm.Get("version"), r.PostForm.Get("target")
		if !validBuild(version, target) {
			http.Error(w, "不支持的目标", http.StatusBadRequest)
			return
		}
		a.createBuild(w, r, service, version, target)
	case http.MethodGet:
		a.downloadBuild(w, r, service)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *app) createBuild(w http.ResponseWriter, r *http.Request, service *buildService, version, target string) {
	job := buildJob{ID: secret()[:24], Version: version, Target: target, Repo: service.repo, Created: time.Now().UTC()}
	a.mu.Lock()
	data := a.data
	data.Builds = maps.Clone(data.Builds)
	if data.Builds == nil {
		data.Builds = make(map[string]buildJob)
	}
	for key, old := range data.Builds {
		if time.Since(old.Created) > 7*24*time.Hour {
			delete(data.Builds, key)
		}
		if time.Since(old.Created) < 10*time.Second {
			a.mu.Unlock()
			http.Error(w, "请稍后再发起打包", http.StatusTooManyRequests)
			return
		}
	}
	if len(data.Builds) >= 30 {
		a.mu.Unlock()
		http.Error(w, "最近 7 天的打包任务已达上限", http.StatusTooManyRequests)
		return
	}
	data.Builds[job.ID] = job
	err := a.save(data)
	a.mu.Unlock()
	if err != nil {
		http.Error(w, "无法保存打包任务", http.StatusInternalServerError)
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 12*time.Second)
	defer cancel()
	runID, err := service.dispatch(ctx, job, "https://"+a.admin)
	if err != nil {
		log.Printf("build dispatch %s: %v", job.ID, err)
		http.Error(w, "未能确认流水线已启动。可返回后台检查任务状态。", http.StatusBadGateway)
		return
	}
	if runID > 0 {
		a.mu.Lock()
		next := a.data
		next.Builds = maps.Clone(next.Builds)
		job.RunID = runID
		next.Builds[job.ID] = job
		if err := a.save(next); err != nil {
			log.Printf("save run ID for %s: %v", job.ID, err)
		}
		a.mu.Unlock()
	}
	http.Redirect(w, r, "/#packages", http.StatusSeeOther)
}

func (a *app) downloadBuild(w http.ResponseWriter, r *http.Request, service *buildService) {
	a.mu.Lock()
	job, ok := a.data.Builds[r.URL.Query().Get("id")]
	a.mu.Unlock()
	if !ok || job.Repo != service.repo {
		http.NotFound(w, r)
		return
	}
	run, err := service.jobRun(r.Context(), job)
	if err != nil || run.Conclusion != "success" {
		http.Error(w, "构建结果尚不可下载", http.StatusConflict)
		return
	}
	ext := ".ipk"
	if job.Version == "25.12" {
		ext = ".apk"
	}
	name, content, err := service.packageFile(r.Context(), run.ID, job.ID, ext)
	if err != nil {
		log.Printf("download build %s: %v", job.ID, err)
		http.Error(w, "安装包暂不可用或已过期", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(content))
}

func (b *buildService) packageFile(ctx context.Context, runID int64, jobID, ext string) (string, []byte, error) {
	resp, err := b.request(ctx, "GET", fmt.Sprintf("runs/%d/artifacts?name=lanrelay-%s", runID, jobID), nil)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", nil, errors.New("artifact list unavailable")
	}
	var listing struct {
		Artifacts []struct {
			ID      int64
			Name    string
			Expired bool
		}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&listing); err != nil {
		return "", nil, err
	}
	for _, artifact := range listing.Artifacts {
		if artifact.Expired || artifact.Name != "lanrelay-"+jobID {
			continue
		}
		return b.artifactFile(ctx, artifact.ID, ext)
	}
	return "", nil, errors.New("artifact missing or expired")
}

func (b *buildService) artifactFile(ctx context.Context, id int64, ext string) (string, []byte, error) {
	resp, err := b.request(ctx, "GET", fmt.Sprintf("artifacts/%d/zip", id), nil)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	location, err := resp.Location()
	if resp.StatusCode != http.StatusFound || err != nil || location.Scheme != "https" || location.Host == "" || location.User != nil {
		return "", nil, errors.New("GitHub did not provide an HTTPS download")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", location.String(), nil)
	if err != nil {
		return "", nil, err
	}
	download, err := b.client.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer download.Body.Close()
	if download.StatusCode != http.StatusOK {
		return "", nil, errors.New("artifact download failed")
	}
	archive, err := io.ReadAll(io.LimitReader(download.Body, packageLimit+1))
	if err != nil {
		return "", nil, err
	}
	if len(archive) > packageLimit {
		return "", nil, errors.New("artifact is too large")
	}
	return unpackPackage(archive, ext)
}

func unpackPackage(archive []byte, ext string) (string, []byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return "", nil, err
	}
	if len(reader.File) != 1 {
		return "", nil, errors.New("expected exactly one installation package")
	}
	entry := reader.File[0]
	name := path.Base(entry.Name)
	if !strings.HasPrefix(name, "lanrelay") || !strings.HasSuffix(name, ext) || !entry.Mode().IsRegular() || entry.UncompressedSize64 > packageLimit {
		return "", nil, errors.New("invalid installation package")
	}
	file, err := entry.Open()
	if err != nil {
		return "", nil, err
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, packageLimit+1))
	if len(content) > packageLimit {
		return "", nil, errors.New("installation package is too large")
	}
	return name, content, err
}
