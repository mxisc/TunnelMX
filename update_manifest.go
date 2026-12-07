package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

type updateArtifact struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size,omitempty"`
}

type updateManifest struct {
	Version   string                    `json:"version"`
	Published string                    `json:"published,omitempty"`
	Notes     string                    `json:"notes,omitempty"`
	Artifacts map[string]updateArtifact `json:"artifacts"`
}

type signedManifest struct {
	Manifest  json.RawMessage `json:"manifest"`
	Signature string          `json:"signature"`
}

type updateSettings struct {
	Enabled           bool   `json:",omitempty"`
	AutoCheck         bool   `json:",omitempty"`
	CheckIntervalMins int    `json:",omitempty"`
	Channel           string `json:",omitempty"`
	ManifestURL       string `json:",omitempty"`
	PublicKey         string `json:",omitempty"`
	DownloadProxy     string `json:",omitempty"`
	AllowServerUpdate bool   `json:",omitempty"`
}

func parseEd25519PublicKey(b64 string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, errors.New("invalid Ed25519 public key")
	}
	return ed25519.PublicKey(raw), nil
}

func parseEd25519PrivateKey(b64 string) (ed25519.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil || len(raw) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid Ed25519 private key")
	}
	return ed25519.PrivateKey(raw), nil
}

func validateUpdateManifest(m updateManifest) error {
	v := strings.TrimSpace(m.Version)
	if v == "" || len(v) > 64 || !utf8.ValidString(v) || strings.IndexFunc(v, unicode.IsControl) >= 0 {
		return errors.New("invalid manifest version")
	}
	if len(m.Artifacts) == 0 {
		return errors.New("manifest has no artifacts")
	}
	for platform, artifact := range m.Artifacts {
		if platform == "" || len(platform) > 32 || !validManifestURL(artifact.URL) || !validHex(artifact.SHA256, 64) {
			return fmt.Errorf("invalid artifact entry for %q", platform)
		}
	}
	return nil
}

func signUpdateManifest(rawManifest []byte, privKeyB64 string) ([]byte, error) {
	privKey, err := parseEd25519PrivateKey(privKeyB64)
	if err != nil {
		return nil, err
	}
	var m updateManifest
	if err := json.Unmarshal(rawManifest, &m); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	if err := validateUpdateManifest(m); err != nil {
		return nil, err
	}
	compact, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(privKey, compact)
	return json.Marshal(signedManifest{
		Manifest:  compact,
		Signature: base64.StdEncoding.EncodeToString(sig),
	})
}

func verifySignedManifest(raw []byte, pubKeyB64 string) (updateManifest, error) {
	pubKey, err := parseEd25519PublicKey(pubKeyB64)
	if err != nil {
		return updateManifest{}, err
	}
	var signed signedManifest
	if err := json.Unmarshal(raw, &signed); err != nil {
		return updateManifest{}, fmt.Errorf("parse signed manifest: %w", err)
	}
	if len(signed.Manifest) == 0 || signed.Signature == "" {
		return updateManifest{}, errors.New("missing manifest or signature")
	}
	sig, err := base64.StdEncoding.DecodeString(signed.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return updateManifest{}, errors.New("invalid signature encoding")
	}
	if !ed25519.Verify(pubKey, signed.Manifest, sig) {
		return updateManifest{}, errors.New("manifest signature verification failed")
	}
	var m updateManifest
	if err := json.Unmarshal(signed.Manifest, &m); err != nil {
		return updateManifest{}, fmt.Errorf("decode verified manifest: %w", err)
	}
	if err := validateUpdateManifest(m); err != nil {
		return updateManifest{}, err
	}
	return m, nil
}

func applyDownloadProxy(rawURL, proxyTemplate string) string {
	if proxyTemplate == "" {
		return rawURL
	}
	prefix, suffix, ok := strings.Cut(proxyTemplate, "{url}")
	if !ok {
		return rawURL
	}
	if strings.Contains(prefix, "?") {
		rawURL = url.QueryEscape(rawURL)
	}
	return prefix + rawURL + suffix
}

func validManifestURL(raw string) bool {
	if raw == "" || len(raw) > 2048 || strings.ContainsAny(raw, " \t\r\n") || strings.IndexFunc(raw, unicode.IsControl) >= 0 {
		return false
	}
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Hostname() != "" && parsed.User == nil && parsed.Fragment == ""
}

func validUpdateChannel(ch string) bool {
	return ch == "stable" || ch == "beta" || ch == "canary"
}
