package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/pbkdf2"
)

func computeLoginProof(t *testing.T, storedHash, nonce, password string) string {
	t.Helper()
	salt, ok := passwordSalt(storedHash)
	if !ok {
		t.Fatalf("expected pbkdf2 verifier, got %q", storedHash)
	}
	verifier := pbkdf2.Key([]byte(digest(password)), []byte(salt), passwordIterations, sha256.Size, sha256.New)
	mac := hmac.New(sha256.New, []byte(hex.EncodeToString(verifier)))
	_, _ = mac.Write([]byte(nonce))
	return passwordProofPrefix + nonce + ":" + hex.EncodeToString(mac.Sum(nil))
}

func extractChallenge(t *testing.T, body string) (salt, nonce string) {
	t.Helper()
	saltMatch := regexp.MustCompile(`data-auth-salt="([0-9a-f]{64})"`).FindStringSubmatch(body)
	nonceMatch := regexp.MustCompile(`data-auth-nonce="([0-9a-f]{64})"`).FindStringSubmatch(body)
	if len(saltMatch) != 2 || len(nonceMatch) != 2 {
		t.Fatalf("missing auth challenge attributes in HTML")
	}
	return saltMatch[1], nonceMatch[1]
}

func TestPasswordChanges(t *testing.T) {
	a, session := testAdmin(t)
	const oldAdmin = "previous-admin-password"
	const oldViewer = "previous-viewer-password"
	const newAdmin = "replacement-admin-password"
	const newViewer = "replacement-viewer-password"
	initial, err := initialState(a.admin, a.domain, oldAdmin, oldViewer)
	if err != nil {
		t.Fatal(err)
	}
	hostname := "nas." + a.domain
	mapping := route{Device: "router", Target: "http://192.168.1.1", Revision: secret()}
	initial.Routes[hostname] = mapping
	if err := a.save(initial); err != nil {
		t.Fatal(err)
	}
	otherAdmin := a.issue("admin", loginLifetime)
	otherViewer := a.issue(mapping.Revision, loginLifetime)
	grant := a.issue("grant:"+mapping.Revision, time.Minute)
	request := func(id, target, current, replacement, confirmation string) *httptest.ResponseRecorder {
		t.Helper()
		return adminRequest(a, id, "POST", "/", url.Values{
			"action": {"password-change"}, "password_type": {target},
			"current_password": {current}, "new_password": {replacement}, "confirm_password": {confirmation},
		})
	}
	formPage := adminRequest(a, session, http.MethodGet, "/", nil)
	if !strings.Contains(formPage.Body.String(), "修改密码") {
		t.Fatal("password form missing from dashboard")
	}
	expectCode(t, request(session, "admin", "incorrect-password", newAdmin, newAdmin), 401)
	expectCode(t, request(session, "admin", oldAdmin, newAdmin, "confirmation-mismatch"), 400)
	expectCode(t, request(session, "admin", oldAdmin, oldViewer, oldViewer), 400)

	updated := request(session, "admin", oldAdmin, newAdmin, newAdmin)
	expectCode(t, updated, 303)
	if a.valid(session, "admin", false) || a.valid(otherAdmin, "admin", false) ||
		a.valid(otherViewer, mapping.Revision, false) || a.valid(grant, "grant:"+mapping.Revision, false) {
		t.Fatal("password update did not invalidate old sessions and grants")
	}
	replacement := updated.Result().Cookies()[0].Value
	if !a.valid(replacement, "admin", false) {
		t.Fatal("password update did not renew the current browser session")
	}
	afterPwdReload, err := loadApp(a.file)
	if err != nil || afterPwdReload.valid(session, "admin", false) || !afterPwdReload.valid(replacement, "admin", false) {
		t.Fatal("password change session invalidation/renewal did not persist across reload", err)
	}
	expectCode(t, adminRequest(a, replacement, "POST", "/", url.Values{"action": {"logout"}}), 303)
	afterLogoutReload, err := loadApp(a.file)
	if err != nil || afterLogoutReload.valid(replacement, "admin", false) {
		t.Fatal("logout did not persist across reload", err)
	}
	// Re-issue a fresh session on a for subsequent checks.
	replacement = a.issue("admin", loginLifetime)
	expectCode(t, adminRequest(a, "", "POST", "/", url.Values{"password": {oldAdmin}}), 401)
	expectCode(t, adminRequest(a, "", "POST", "/", url.Values{"password": {newAdmin}}), 303)

	viewerPath := internal + "visit?host=" + hostname
	expectCode(t, adminRequest(a, "", "POST", viewerPath, url.Values{"password": {oldViewer}}), 303)
	expectCode(t, request(replacement, "viewer", newAdmin, newViewer, newViewer), 303)
	expectCode(t, adminRequest(a, "", "POST", viewerPath, url.Values{"password": {oldViewer}}), 401)
	expectCode(t, adminRequest(a, "", "POST", viewerPath, url.Values{"password": {newViewer}}), 303)

	reloaded, err := loadApp(a.file)
	if err != nil {
		t.Fatal(err)
	}
	expectCode(t, adminRequest(reloaded, "", "POST", "/", url.Values{"password": {newAdmin}}), 303)
	expectCode(t, adminRequest(reloaded, "", "POST", viewerPath, url.Values{"password": {newViewer}}), 303)
	expectCode(t, adminRequest(reloaded, "", "POST", "/", url.Values{"password": {"sha256:" + digest(newAdmin)}}), 401)
	expectCode(t, adminRequest(reloaded, "", "POST", viewerPath, url.Values{"password": {"sha256:" + digest(newViewer)}}), 401)

	// Short passwords are rejected, and a literal "sha256:..." string does not act as a pre-hash for "1".
	adminSess := adminRequest(reloaded, "", "POST", "/", url.Values{"password": {newAdmin}}).Result().Cookies()[0].Value
	expectCode(t, adminRequest(reloaded, adminSess, "POST", "/", url.Values{
		"action": {"password-change"}, "password_type": {"viewer"},
		"current_password": {newAdmin}, "new_password": {"short"}, "confirm_password": {"short"},
	}), 400)

	// Challenge-response login for admin and viewer (no plaintext over the wire, single-use nonce).
	loginPage := adminRequest(reloaded, "", http.MethodGet, "/", nil)
	if strings.Contains(loginPage.Body.String(), ` name="password"`) {
		t.Fatal("login form must not expose a named plaintext password input")
	}
	_, adminNonce := extractChallenge(t, loginPage.Body.String())
	adminProof := computeLoginProof(t, reloaded.data.AdminHash, adminNonce, newAdmin)
	expectCode(t, adminRequest(reloaded, "", http.MethodPost, "/", url.Values{"password": {adminProof}}), 303)
	// Replay of the exact same proof must fail because nonce is single-use.
	expectCode(t, adminRequest(reloaded, "", http.MethodPost, "/", url.Values{"password": {adminProof}}), 401)

	visitPage := adminRequest(reloaded, "", http.MethodGet, viewerPath, nil)
	_, viewerNonce := extractChallenge(t, visitPage.Body.String())
	// Cross-scope replay (viewer nonce used on admin login) must fail.
	crossProof := computeLoginProof(t, reloaded.data.AdminHash, viewerNonce, newAdmin)
	expectCode(t, adminRequest(reloaded, "", http.MethodPost, "/", url.Values{"password": {crossProof}}), 401)

	// Fresh viewer challenge-response succeeds.
	visitPage2 := adminRequest(reloaded, "", http.MethodGet, viewerPath, nil)
	_, viewerNonce2 := extractChallenge(t, visitPage2.Body.String())
	viewerProof := computeLoginProof(t, reloaded.data.ViewerHash, viewerNonce2, newViewer)
	expectCode(t, adminRequest(reloaded, "", http.MethodPost, viewerPath, url.Values{"password": {viewerProof}}), 303)

	// Password change using challenge-response for current_password and sha256: digests for new/confirm.
	dash := adminRequest(reloaded, adminSess, http.MethodGet, "/", nil)
	_, changeNonce := extractChallenge(t, dash.Body.String())
	changeProof := computeLoginProof(t, reloaded.data.AdminHash, changeNonce, newAdmin)
	const thirdViewer = "third-viewer-password-secret"
	thirdDigest := passwordDigestPrefix + digest(thirdViewer)
	// Reject setting new viewer password equal to current admin password via sha256: digest.
	expectCode(t, adminRequest(reloaded, adminSess, http.MethodPost, "/", url.Values{
		"action": {"password-change"}, "password_type": {"viewer"},
		"current_password": {changeProof}, "new_password": {passwordDigestPrefix + digest(newAdmin)}, "confirm_password": {passwordDigestPrefix + digest(newAdmin)},
	}), 400)
	// Fresh challenge for valid changePassword.
	dash2 := adminRequest(reloaded, adminSess, http.MethodGet, "/", nil)
	_, changeNonce2 := extractChallenge(t, dash2.Body.String())
	changeProof2 := computeLoginProof(t, reloaded.data.AdminHash, changeNonce2, newAdmin)
	expectCode(t, adminRequest(reloaded, adminSess, http.MethodPost, "/", url.Values{
		"action": {"password-change"}, "password_type": {"viewer"},
		"current_password": {changeProof2}, "new_password": {thirdDigest}, "confirm_password": {thirdDigest},
	}), 303)
	expectCode(t, adminRequest(reloaded, "", http.MethodPost, viewerPath, url.Values{"password": {thirdViewer}}), 303)
}
