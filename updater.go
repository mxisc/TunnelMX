package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const controlUpdateCommand = "__tunnelmx_control__:update"

type updatePolicyResponse struct {
	Enabled           bool            `json:"enabled"`
	AutoCheck         bool            `json:"auto_check"`
	CheckIntervalMins int             `json:"check_interval_mins"`
	Channel           string          `json:"channel"`
	ManifestURL       string          `json:"manifest_url,omitempty"`
	PublicKey         string          `json:"public_key,omitempty"`
	DownloadProxy     string          `json:"download_proxy,omitempty"`
	SignedManifest    json.RawMessage `json:"signed_manifest,omitempty"`
}

func resolveVerifyPublicKey(policyKey string) (string, error) {
	if updatePubKey != "" {
		return updatePubKey, nil
	}
	key := strings.TrimSpace(policyKey)
	if key == "" {
		return "", errors.New("missing update verification public key")
	}
	return key, nil
}

func newUpdateHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 2 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "https" {
				return errors.New("update download redirect must use HTTPS")
			}
			return nil
		},
	}
}

func fetchSignedManifest(ctx context.Context, client *http.Client, manifestURL, pubKey, proxyTemplate string) (updateManifest, []byte, error) {
	if !validManifestURL(manifestURL) {
		return updateManifest{}, nil, errors.New("invalid manifest URL")
	}
	targetURL := applyDownloadProxy(manifestURL, proxyTemplate)
	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, targetURL, nil)
	if err != nil {
		return updateManifest{}, nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "TunnelMX/"+appVersion)
	res, err := client.Do(req)
	if err != nil {
		return updateManifest{}, nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return updateManifest{}, nil, fmt.Errorf("manifest HTTP %d", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return updateManifest{}, nil, err
	}
	manifest, err := verifySignedManifest(raw, pubKey)
	if err != nil {
		return updateManifest{}, nil, err
	}
	return manifest, raw, nil
}

func downloadAndVerifyBinary(ctx context.Context, client *http.Client, artifact updateArtifact, proxyTemplate, destDir string) (string, error) {
	if !validManifestURL(artifact.URL) || !validHex(artifact.SHA256, 64) {
		return "", errors.New("invalid artifact metadata")
	}
	if err := checkFreeSpace(destDir, artifact.Size); err != nil {
		return "", err
	}
	downloadURL := applyDownloadProxy(artifact.URL, proxyTemplate)
	dlCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(dlCtx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "TunnelMX/"+appVersion)
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("artifact download HTTP %d", res.StatusCode)
	}

	tmp, err := os.CreateTemp(destDir, ".tunnelmx-update-*")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	hasher := sha256.New()
	const maxBinarySize = 128 << 20
	written, err := io.Copy(io.MultiWriter(tmp, hasher), io.LimitReader(res.Body, maxBinarySize+1))
	if err == nil && written > maxBinarySize {
		err = errors.New("downloaded binary exceeds 128 MiB limit")
	}
	if err == nil && artifact.Size > 0 && written != artifact.Size {
		err = fmt.Errorf("size mismatch: got %d, want %d", written, artifact.Size)
	}
	if err == nil {
		err = tmp.Chmod(0755)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}

	gotHash := hex.EncodeToString(hasher.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(gotHash), []byte(strings.ToLower(artifact.SHA256))) != 1 {
		return "", fmt.Errorf("SHA-256 mismatch: got %s", gotHash)
	}

	testCtx, testCancel := context.WithTimeout(ctx, 5*time.Second)
	defer testCancel()
	out, err := exec.CommandContext(testCtx, tmpPath, "version").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "TunnelMX") {
		return "", fmt.Errorf("binary self-test failed: %v", err)
	}

	cleanup = false
	return tmpPath, nil
}

func applyBinaryUpdate(ctx context.Context, client *http.Client, exePath string, manifest updateManifest, proxyTemplate string) (bool, error) {
	if manifest.Version == "" || manifest.Version == appVersion {
		return false, nil
	}
	platform := currentPlatformKey()
	artifact, ok := manifest.Artifacts[platform]
	if !ok {
		return false, fmt.Errorf("no artifact for platform %s", platform)
	}
	dir := filepath.Dir(exePath)
	tmpPath, err := downloadAndVerifyBinary(ctx, client, artifact, proxyTemplate, dir)
	if err != nil {
		return false, err
	}
	if err := replaceExecutable(tmpPath, exePath); err != nil {
		_ = os.Remove(tmpPath)
		return false, err
	}
	return true, nil
}

func cleanupStaleUpdateFiles(exePath string) {
	if exePath == "" {
		return
	}
	_ = os.Remove(exePath + ".old")
	_ = os.Remove(exePath + ".bak")
}
