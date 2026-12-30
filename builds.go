package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const workflow = "package-openwrt.yml"

var repoPattern = regexp.MustCompile("^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$")

type buildJob struct {
	ID, Version, Target, Repo string
	Created                   time.Time
	RunID                     int64 `json:",omitempty"`
}

type buildRow struct {
	buildJob
	Status, RunURL, DownloadURL string
	Poll, Stale                 bool
}

type cachedBuild struct {
	run             workflowRun
	artifactID      int64
	artifactChecked bool
	artifactMissing bool
	expires         time.Time
}

type buildService struct {
	repo, ref, token, base, accelerator string
	client                              *http.Client
	mu                                  sync.Mutex
	cache                               map[string]cachedBuild
}

type dispatchRejectedError struct {
	status int
}

func (e dispatchRejectedError) Error() string {
	return fmt.Sprintf("GitHub dispatch: HTTP %d", e.status)
}

type workflowRun struct {
	ID         int64
	Display    string `json:"display_title"`
	Status     string
	Conclusion string
}

type pipelineSettings struct {
	Repo, Ref, Token, Accelerator string
}

func configuredBuildService(settings *pipelineSettings) *buildService {
	repo, token := os.Getenv("LANRELAY_GITHUB_REPO"), os.Getenv("LANRELAY_GITHUB_TOKEN")
	ref := os.Getenv("LANRELAY_GITHUB_REF")
	var accelerator string
	if settings != nil {
		repo, ref, token = settings.Repo, settings.Ref, settings.Token
		accelerator = acceleratorBaseURL(settings.Accelerator)
	}
	if !repoPattern.MatchString(repo) || token == "" {
		return nil
	}
	if ref == "" {
		ref = "main"
	}
	return &buildService{repo: repo, ref: ref, token: token, accelerator: accelerator, base: "https://api.github.com",
		client: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}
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
	payload, err := json.Marshal(map[string]any{
		"ref":                b.ref,
		"return_run_details": true,
		"inputs": map[string]string{
			"job_id": job.ID, "server_url": origin, "openwrt_version": job.Version, "target": job.Target,
		},
	})
	if err != nil {
		return 0, err
	}
	resp, err := b.request(ctx, "POST", "workflows/"+workflow+"/dispatches", bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return 0, dispatchRejectedError{status: resp.StatusCode}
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

const (
	buildCacheTTL        = 5 * time.Minute
	buildPendingCacheTTL = 8 * time.Second
)

func (b *buildService) getCached(jobID string) (cachedBuild, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cache == nil {
		return cachedBuild{}, false
	}
	entry, ok := b.cache[jobID]
	if !ok || !time.Now().Before(entry.expires) {
		delete(b.cache, jobID)
		return cachedBuild{}, false
	}
	return entry, true
}

func (b *buildService) putCached(jobID string, entry cachedBuild) {
	b.putCachedTTL(jobID, entry, buildCacheTTL)
}

func (b *buildService) putCachedTTL(jobID string, entry cachedBuild, ttl time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cache == nil {
		b.cache = make(map[string]cachedBuild)
	}
	if len(b.cache) > 128 {
		now := time.Now()
		for k, v := range b.cache {
			if !now.Before(v.expires) {
				delete(b.cache, k)
			}
		}
	}
	entry.expires = time.Now().Add(ttl)
	b.cache[jobID] = entry
}

func (b *buildService) formatArtifactLink(runID, artifactID int64) string {
	link := fmt.Sprintf("https://github.com/%s/actions/runs/%d/artifacts/%d", b.repo, runID, artifactID)
	return applyDownloadProxy(link, b.accelerator)
}

func cachedBuildRows(jobs map[string]buildJob, service *buildService) []buildRow {
	if len(jobs) == 0 || service == nil {
		return nil
	}
	rows := make([]buildRow, 0, len(jobs))
	for _, job := range jobs {
		rows = append(rows, buildRow{buildJob: job})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Created.After(rows[j].Created) })
	for i := range rows {
		row := &rows[i]
		if row.Repo != service.repo {
			row.Status = ""
			continue
		}
		if entry, ok := service.getCached(row.ID); ok {
			row.RunURL = fmt.Sprintf("https://github.com/%s/actions/runs/%d", service.repo, entry.run.ID)
			if entry.run.Status == "completed" {
				if entry.run.Conclusion == "success" {
					if entry.artifactMissing {
						row.Status = ""
						continue
					}
					if entry.artifactChecked && entry.artifactID > 0 {
						row.DownloadURL = service.formatArtifactLink(entry.run.ID, entry.artifactID)
						row.Status = "可下载"
						continue
					}
				} else {
					row.Status = "构建未成功 · " + entry.run.Conclusion
					continue
				}
			} else if entry.run.Status == "in_progress" {
				row.Status, row.Poll = "正在打包", true
				continue
			} else {
				row.Status, row.Poll = "已排队", true
				continue
			}
		}
		if time.Since(row.Created) < 30*time.Second {
			row.Status = "等待流水线"
		} else {
			row.Status = "正在同步"
		}
		row.Poll, row.Stale = true, true
	}
	return slices.DeleteFunc(rows, func(row buildRow) bool { return row.Status == "" })
}

func buildRows(ctx context.Context, jobs map[string]buildJob, service *buildService) []buildRow {
	rows := make([]buildRow, 0, len(jobs))
	for _, job := range jobs {
		rows = append(rows, buildRow{buildJob: job, Status: "等待流水线"})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Created.After(rows[j].Created) })
	if len(rows) == 0 || service == nil {
		return nil
	}

	uncached := make([]int, 0, len(rows))
	var oldestUncached time.Time
	for i := range rows {
		row := &rows[i]
		if row.Repo != service.repo {
			row.Status = ""
			continue
		}
		if entry, ok := service.getCached(row.ID); ok && entry.run.Status == "completed" {
			row.RunURL = fmt.Sprintf("https://github.com/%s/actions/runs/%d", service.repo, entry.run.ID)
			if entry.run.Conclusion == "success" {
				if entry.artifactMissing {
					row.Status = ""
					continue
				}
				if entry.artifactChecked && entry.artifactID > 0 {
					row.DownloadURL = service.formatArtifactLink(entry.run.ID, entry.artifactID)
					row.Status = "可下载"
					continue
				}
			} else {
				row.Status = "构建未成功 · " + entry.run.Conclusion
				continue
			}
		}
		uncached = append(uncached, i)
		if oldestUncached.IsZero() || row.Created.Before(oldestUncached) {
			oldestUncached = row.Created
		}
	}

	if len(uncached) > 0 {
		timeout, cancel := context.WithTimeout(ctx, 6*time.Second)
		defer cancel()
		runs, runsErr := service.runs(timeout, oldestUncached)
		type artifactLookup struct {
			index int
			run   workflowRun
		}
		var needArtifact []artifactLookup

		for _, idx := range uncached {
			row := &rows[idx]
			if runsErr != nil {
				row.Status, row.Poll = "无法连接 GitHub，请稍后刷新", true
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
				} else {
					row.Poll = true
				}
				continue
			}
			row.RunURL = fmt.Sprintf("https://github.com/%s/actions/runs/%d", service.repo, run.ID)
			switch {
			case run.Conclusion == "success":
				needArtifact = append(needArtifact, artifactLookup{index: idx, run: run})
			case run.Status == "completed":
				row.Status = "构建未成功 · " + run.Conclusion
				service.putCached(row.ID, cachedBuild{run: run})
			case run.Status == "in_progress":
				row.Status, row.Poll = "正在打包", true
				service.putCachedTTL(row.ID, cachedBuild{run: run}, buildPendingCacheTTL)
			default:
				row.Status, row.Poll = "已排队", true
				service.putCachedTTL(row.ID, cachedBuild{run: run}, buildPendingCacheTTL)
			}
		}

		if len(needArtifact) > 0 {
			sem := make(chan struct{}, 6)
			var wg sync.WaitGroup
			for _, item := range needArtifact {
				wg.Add(1)
				go func(it artifactLookup) {
					defer wg.Done()
					sem <- struct{}{}
					defer func() { <-sem }()
					artifactID, err := service.artifactID(timeout, it.run.ID, rows[it.index].buildJob)
					row := &rows[it.index]
					if err != nil {
						row.Status, row.Poll = "产物查询超时，请刷新", true
						return
					}
					if artifactID <= 0 {
						row.Status = ""
						service.putCached(row.ID, cachedBuild{run: it.run, artifactChecked: true, artifactMissing: true})
						return
					}
					row.DownloadURL = service.formatArtifactLink(it.run.ID, artifactID)
					row.Status = "可下载"
					service.putCached(row.ID, cachedBuild{run: it.run, artifactID: artifactID, artifactChecked: true})
				}(item)
			}
			wg.Wait()
		}
	}
	return slices.DeleteFunc(rows, func(row buildRow) bool { return row.Status == "" })
}

func (a *app) buildHTTP(w http.ResponseWriter, r *http.Request) {
	id := readSession(r)
	a.mu.RLock()
	allowed := a.valid(id, "admin", false)
	service := a.build
	a.mu.RUnlock()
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
		if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("csrf")), []byte(digest(id))) != 1 {
			http.Error(w, "表单已失效", http.StatusForbidden)
			return
		}
		version, target := r.PostForm.Get("version"), r.PostForm.Get("target")
		switch version {
		case "windows", "darwin", "linux":
			if !strings.HasPrefix(target, version+"-") {
				http.Error(w, "请选择与系统匹配的架构", http.StatusBadRequest)
				return
			}
			version = "desktop"
		}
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
	a.saveMu.Lock()
	a.mu.RLock()
	data := a.data
	a.mu.RUnlock()
	data.Builds = maps.Clone(data.Builds)
	if data.Builds == nil {
		data.Builds = make(map[string]buildJob)
	}
	for key, old := range data.Builds {
		if time.Since(old.Created) > 7*24*time.Hour {
			delete(data.Builds, key)
		}
		if time.Since(old.Created) < 10*time.Second {
			a.saveMu.Unlock()
			http.Error(w, "请稍后再发起打包", http.StatusTooManyRequests)
			return
		}
	}
	if len(data.Builds) >= 30 {
		a.saveMu.Unlock()
		http.Error(w, "最近 7 天的打包任务已达上限", http.StatusTooManyRequests)
		return
	}
	data.Builds[job.ID] = job
	err := a.commitState(data)
	a.saveMu.Unlock()
	if err != nil {
		http.Error(w, "无法保存打包任务", http.StatusInternalServerError)
		return
	}
	pkgLabel := buildLabel(version, target)
	a.recordAudit("system", "info", "触发打包", "管理员", pkgLabel, clientIP(r), "开始构建 "+pkgLabel+"（仓库 "+service.repo+"）")
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 12*time.Second)
	defer cancel()
	runID, err := service.dispatch(ctx, job, "https://"+a.admin)
	if err != nil {
		log.Printf("build dispatch %s: %v", job.ID, err)
		var rejected dispatchRejectedError
		if errors.As(err, &rejected) {
			a.saveMu.Lock()
			a.mu.RLock()
			rollback := a.data
			a.mu.RUnlock()
			rollback.Builds = maps.Clone(rollback.Builds)
			delete(rollback.Builds, job.ID)
			if saveErr := a.commitState(rollback); saveErr != nil {
				log.Printf("rollback build %s: %v", job.ID, saveErr)
			}
			a.saveMu.Unlock()
		}
		http.Error(w, "未能确认流水线已启动。可返回后台检查任务状态。", http.StatusBadGateway)
		return
	}
	if runID > 0 {
		a.saveMu.Lock()
		a.mu.RLock()
		next := a.data
		a.mu.RUnlock()
		next.Builds = maps.Clone(next.Builds)
		job.RunID = runID
		next.Builds[job.ID] = job
		if err := a.commitState(next); err != nil {
			log.Printf("save run ID for %s: %v", job.ID, err)
		}
		a.saveMu.Unlock()
	}
	http.Redirect(w, r, "/#packages", http.StatusSeeOther)
}

func (a *app) downloadBuild(w http.ResponseWriter, r *http.Request, service *buildService) {
	a.mu.RLock()
	job, ok := a.data.Builds[r.URL.Query().Get("id")]
	a.mu.RUnlock()
	if !ok || job.Repo != service.repo {
		http.NotFound(w, r)
		return
	}
	run, err := service.jobRun(r.Context(), job)
	if err != nil || run.Conclusion != "success" {
		http.Error(w, "构建结果尚不可下载", http.StatusConflict)
		return
	}
	link, err := service.artifactURL(r.Context(), run.ID, job)
	if err != nil || link == "" {
		http.Error(w, "安装包暂不可用或已过期", http.StatusBadGateway)
		return
	}
	http.Redirect(w, r, link, http.StatusSeeOther)
}

func validAccelerator(baseURL string) bool {
	if baseURL == "" {
		return true
	}
	if len(baseURL) > 2048 || strings.ContainsAny(baseURL, " \t\r\n") {
		return false
	}
	parsed, err := url.Parse(baseURL)
	return err == nil && parsed.Scheme == "https" && parsed.Hostname() != "" && parsed.User == nil &&
		parsed.Path == "" && parsed.RawPath == "" && parsed.RawQuery == "" && parsed.Fragment == ""
}

func normalizeAccelerator(baseURL string) string {
	return strings.TrimRight(baseURL, "/")
}

func acceleratorBaseURL(raw string) string {
	return normalizeAccelerator(strings.TrimSuffix(raw, "/{url}"))
}

func (b *buildService) artifactID(ctx context.Context, runID int64, job buildJob) (int64, error) {
	resp, err := b.request(ctx, "GET", fmt.Sprintf("runs/%d/artifacts", runID), nil)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, errors.New("artifact list unavailable")
	}
	var listing struct {
		Artifacts []struct {
			ID      int64
			Name    string
			Expired bool
		}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&listing); err != nil {
		return 0, err
	}
	target, extension := job.Target, ".ipk"
	switch job.Version {
	case "25.12":
		extension = ".apk"
	case "desktop":
		extension = ".zip"
		if target == "linux-arm" {
			target = "linux-armv7"
		}
	}
	name := "TunnelMX-" + target + extension
	for _, artifact := range listing.Artifacts {
		if artifact.ID <= 0 || artifact.Expired || artifact.Name != name {
			continue
		}
		return artifact.ID, nil
	}
	return 0, nil
}

func (b *buildService) artifactURL(ctx context.Context, runID int64, job buildJob) (string, error) {
	id, err := b.artifactID(ctx, runID, job)
	if err != nil || id <= 0 {
		return "", err
	}
	return b.formatArtifactLink(runID, id), nil
}
