package main

import (
	_ "embed"
	"strings"
)

//go:embed package-targets.tsv
var packageCatalog string

type packageTarget struct {
	ID, Label string
}

func packageTargets(platform string) []packageTarget {
	var targets []packageTarget
	for _, line := range strings.Split(strings.TrimSpace(packageCatalog), "\n") {
		fields := strings.Split(line, "|")
		if fields[0] == platform {
			targets = append(targets, packageTarget{fields[1], fields[2]})
		}
	}
	return targets
}

func packagePlatform(version string) string {
	switch version {
	case "24.10", "25.12":
		return "openwrt"
	case "desktop":
		return "desktop"
	default:
		return ""
	}
}

func validBuild(version, target string) bool {
	for _, packageTarget := range packageTargets(packagePlatform(version)) {
		if packageTarget.ID == target {
			return true
		}
	}
	return false
}

func buildLabel(version, target string) string {
	if version != "desktop" {
		return "OpenWrt " + version + " · " + target
	}
	for _, candidate := range packageTargets("desktop") {
		if candidate.ID == target {
			return candidate.Label
		}
	}
	return target
}
