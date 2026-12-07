package main

import (
	"fmt"
	"runtime"
	"strings"
)

const defaultUpdateRepo = "mxisc/TunnelMX-Releases"

var (
	appVersion   = "v1.0.0"
	updatePubKey = "bTWbB7E9bRcCYchcV3+7Cw75zj+oe0KBZ30AWo11fnY="
)

func githubReleaseManifestURL(repo string) string {
	repo = strings.TrimSpace(repo)
	if !repoPattern.MatchString(repo) {
		repo = defaultUpdateRepo
	}
	return "https://github.com/" + repo + "/releases/latest/download/signed-manifest.json"
}

func binaryPlatformKey(goos, goarch string) string {
	if goos == "linux" && goarch == "arm" {
		return "linux-armv7"
	}
	return goos + "-" + goarch
}

func currentPlatformKey() string {
	return binaryPlatformKey(runtime.GOOS, runtime.GOARCH)
}

func versionString() string {
	return fmt.Sprintf("TunnelMX %s (%s)", appVersion, currentPlatformKey())
}
