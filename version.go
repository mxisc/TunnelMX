package main

import (
	"fmt"
	"runtime"
)

var (
	appVersion   = "dev"
	updatePubKey = ""
)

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
