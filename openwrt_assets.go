//go:build openwrt && linux

package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed packaging/openwrt/files/luci-view-status.js
var openWrtStatusViewJS []byte

//go:embed packaging/openwrt/files/tunnelmx-status.sh
var openWrtStatusScript []byte

//go:embed packaging/openwrt/files/lanrelay.init
var openWrtInitScript []byte

//go:embed packaging/openwrt/files/luci-menu.json
var openWrtLuciMenuJSON []byte

//go:embed packaging/openwrt/files/luci-acl.json
var openWrtLuciACLJSON []byte

//go:embed packaging/openwrt/files/tunnelmx.png
var openWrtAppIconPNG []byte

//go:embed packaging/openwrt/files/tunnelmx.json
var openWrtIStoreMetaJSON []byte

const (
	assetCategoryLuci = 1 << iota
	assetCategoryRPCD
	assetCategoryIStore
)

type embeddedOpenWrtAsset struct {
	relPath  string
	content  []byte
	perm     os.FileMode
	category int
}

type iStoreMeta struct {
	Name          string   `json:"name"`
	Title         string   `json:"title"`
	TitleEn       string   `json:"title_en"`
	Entry         string   `json:"entry"`
	Author        string   `json:"author"`
	Website       string   `json:"website"`
	Version       string   `json:"version"`
	Release       int      `json:"release"`
	Arch          []string `json:"arch"`
	Description   string   `json:"description"`
	DescriptionEn string   `json:"description_en"`
	Tags          []string `json:"tags"`
	Depends       []string `json:"depends"`
}

func renderIStoreMeta() []byte {
	v := strings.TrimPrefix(strings.TrimSpace(appVersion), "v")
	if v == "" || v == "dev" {
		return openWrtIStoreMetaJSON
	}
	var meta iStoreMeta
	if err := json.Unmarshal(openWrtIStoreMetaJSON, &meta); err != nil {
		return openWrtIStoreMetaJSON
	}
	meta.Version = v
	encoded, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return openWrtIStoreMetaJSON
	}
	return append(encoded, '\n')
}

func isOpenWrtTargetRoot(root string) bool {
	if _, err := os.Stat(filepath.Join(root, "etc/openwrt_release")); err != nil {
		return false
	}
	if root != "/" {
		return true
	}
	for _, marker := range []string{
		"/etc/init.d/lanrelay",
		"/usr/libexec/tunnelmx-status",
		"/www/luci-static/resources/view/tunnelmx",
	} {
		if _, err := os.Stat(marker); err == nil {
			return true
		}
	}
	return false
}

func syncOpenWrtAssets() {
	root := strings.TrimSpace(os.Getenv("LANRELAY_OPENWRT_ROOT"))
	if root == "" {
		root = "/"
	}
	if !isOpenWrtTargetRoot(root) {
		return
	}

	assets := []embeddedOpenWrtAsset{
		{relPath: "www/luci-static/resources/view/tunnelmx/status.js", content: openWrtStatusViewJS, perm: 0644, category: assetCategoryLuci},
		{relPath: "usr/libexec/tunnelmx-status", content: openWrtStatusScript, perm: 0755, category: assetCategoryRPCD},
		{relPath: "etc/init.d/lanrelay", content: openWrtInitScript, perm: 0755},
		{relPath: "usr/share/luci/menu.d/luci-app-tunnelmx.json", content: openWrtLuciMenuJSON, perm: 0644, category: assetCategoryLuci},
		{relPath: "usr/share/rpcd/acl.d/luci-app-tunnelmx.json", content: openWrtLuciACLJSON, perm: 0644, category: assetCategoryLuci | assetCategoryRPCD},
		{relPath: "www/luci-static/resources/app-icons/tunnelmx.png", content: openWrtAppIconPNG, perm: 0644, category: assetCategoryLuci},
	}

	metaContent := renderIStoreMeta()
	var touchedMetaDirs []string
	for _, metaDir := range []string{"usr/lib/opkg/meta", "lib/apk/meta"} {
		fullDir := filepath.Join(root, metaDir)
		if info, err := os.Stat(fullDir); err == nil && info.IsDir() {
			assets = append(assets, embeddedOpenWrtAsset{
				relPath:  filepath.Join(metaDir, "tunnelmx.json"),
				content:  metaContent,
				perm:     0644,
				category: assetCategoryIStore,
			})
			touchedMetaDirs = append(touchedMetaDirs, fullDir)
		}
	}

	updated := 0
	changedCats := 0
	for _, asset := range assets {
		dst := filepath.Join(root, asset.relPath)
		changed, err := syncAssetFile(dst, asset.content, asset.perm)
		if err != nil {
			log.Printf("sync OpenWrt asset %s: %v", dst, err)
			continue
		}
		if changed {
			updated++
			changedCats |= asset.category
		}
	}
	if updated == 0 {
		return
	}
	log.Printf("synced %d OpenWrt asset(s)", updated)

	if root != "/" {
		return
	}
	if changedCats&assetCategoryLuci != 0 {
		if matches, err := filepath.Glob("/tmp/luci-indexcache*"); err == nil {
			for _, m := range matches {
				_ = os.RemoveAll(m)
			}
		}
		if matches, err := filepath.Glob("/tmp/luci-modulecache/*"); err == nil {
			for _, m := range matches {
				_ = os.RemoveAll(m)
			}
		}
	}
	if changedCats&assetCategoryIStore != 0 {
		_ = os.Remove("/tmp/cache/istore/installed.json")
		now := time.Now()
		for _, dir := range touchedMetaDirs {
			_ = os.Chtimes(dir, now, now)
		}
	}
	if changedCats&assetCategoryRPCD != 0 {
		if info, err := os.Stat("/etc/init.d/rpcd"); err == nil && info.Mode()&0111 != 0 {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = exec.CommandContext(ctx, "/etc/init.d/rpcd", "reload").Run()
			cancel()
		}
	}
}

func syncAssetFile(dst string, content []byte, perm os.FileMode) (bool, error) {
	if info, err := os.Stat(dst); err == nil && info.Mode().Perm() == perm {
		if existing, err := os.ReadFile(dst); err == nil && bytes.Equal(existing, content) {
			return false, nil
		}
	}
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false, err
	}
	tmp, err := os.CreateTemp(dir, ".tunnelmx-asset-*")
	if err != nil {
		return false, err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(content); err != nil {
		_ = tmp.Close()
		return false, err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return false, err
	}
	if err := tmp.Close(); err != nil {
		return false, err
	}
	if err := os.Chmod(tmpName, perm); err != nil {
		return false, err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return false, err
	}
	cleanup = false
	return true, nil
}
