//go:build openwrt && linux

package main

import (
	"crypto/x509"
	_ "embed"
)

// Mozilla roots distributed by curl, snapshot 2026-11-05, MPL-2.0.
//
//go:embed certs/mozilla.pem
var openWrtRoots []byte

func init() {
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(openWrtRoots) {
		panic("invalid OpenWrt fallback CA bundle")
	}
	x509.SetFallbackRoots(pool)
}
