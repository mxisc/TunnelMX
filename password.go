package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/pbkdf2"
)

func validPasswordLength(password string) bool {
	return len(password) >= 10 && len(password) <= 32
}

const (
	passwordDigestPrefix   = "sha256:"
	passwordProofPrefix    = "proof:"
	passwordVerifierPrefix = "pbkdf2-sha256:"
	passwordIterations     = 600000
	loginChallengeLifetime = 10 * time.Minute
)

func passwordDigest(value string) (string, bool) {
	if encoded, ok := strings.CutPrefix(value, passwordDigestPrefix); ok {
		return encoded, validHex(encoded, 64)
	}
	if !validPasswordLength(value) {
		return "", false
	}
	return digest(value), true
}

func legacyPassword(hash string) bool {
	return strings.HasPrefix(hash, "$2")
}

func parsePBKDF2Verifier(hash string) (salt, expected string, ok bool) {
	stored, hasPrefix := strings.CutPrefix(hash, passwordVerifierPrefix)
	if !hasPrefix {
		return "", "", false
	}
	salt, expected, found := strings.Cut(stored, ":")
	if !found || !validHex(salt, 64) || !validHex(expected, 64) {
		return "", "", false
	}
	return salt, expected, true
}

func passwordSalt(hash string) (string, bool) {
	salt, _, ok := parsePBKDF2Verifier(hash)
	return salt, ok
}

func hashPassword(encoded string) string {
	salt := secret()
	hash := pbkdf2.Key([]byte(encoded), []byte(salt), passwordIterations, sha256.Size, sha256.New)
	return passwordVerifierPrefix + salt + ":" + hex.EncodeToString(hash)
}

func passwordHashDigest(hash, encoded string) bool {
	salt, expected, ok := parsePBKDF2Verifier(hash)
	if !ok || !validHex(encoded, 64) {
		return false
	}
	calculated := pbkdf2.Key([]byte(encoded), []byte(salt), passwordIterations, sha256.Size, sha256.New)
	return subtle.ConstantTimeCompare([]byte(hex.EncodeToString(calculated)), []byte(expected)) == 1
}

func verifyPasswordProof(hash, nonce, proof string) bool {
	_, expected, ok := parsePBKDF2Verifier(hash)
	if !ok || !validHex(proof, 64) {
		return false
	}
	mac := hmac.New(sha256.New, []byte(expected))
	_, _ = mac.Write([]byte(nonce))
	expectedProof := hex.EncodeToString(mac.Sum(nil))
	return subtle.ConstantTimeCompare([]byte(expectedProof), []byte(proof)) == 1
}

// verifyPassword accepts the previous maximum so existing passwords can still be used.
func verifyPassword(hash, supplied string) bool {
	if len(supplied) < 10 || len(supplied) > 72 {
		return false
	}
	if legacyPassword(hash) {
		return bcrypt.CompareHashAndPassword([]byte(hash), []byte(supplied)) == nil
	}
	return passwordHashDigest(hash, digest(supplied))
}

func (a *app) issueChallenge(scope, hash string, ttl time.Duration) (string, string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.issueChallengeLocked(scope, hash, ttl)
}

func (a *app) issueChallengeLocked(scope, hash string, ttl time.Duration) (string, string) {
	if legacyPassword(hash) {
		return "", ""
	}
	salt, ok := passwordSalt(hash)
	if !ok {
		return "", ""
	}
	now := time.Now()
	for k, c := range a.authChallenges {
		if !now.Before(c.Expires) {
			delete(a.authChallenges, k)
		}
	}
	for len(a.authChallenges) >= 512 {
		var oldestKey string
		var oldestExp time.Time
		for k, c := range a.authChallenges {
			if oldestKey == "" || c.Expires.Before(oldestExp) {
				oldestKey = k
				oldestExp = c.Expires
			}
		}
		if oldestKey == "" {
			break
		}
		delete(a.authChallenges, oldestKey)
	}
	nonce := secret()
	a.authChallenges[nonce] = authChallenge{Scope: scope, Expires: now.Add(ttl)}
	return nonce, salt
}

func (a *app) consumeChallenge(nonce, scope string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	c, ok := a.authChallenges[nonce]
	if !ok || c.Scope != scope || !time.Now().Before(c.Expires) {
		return false
	}
	delete(a.authChallenges, nonce)
	return true
}

func (a *app) verifyAuthCredential(scope, hash, supplied string) (bool, string) {
	if rest, isProof := strings.CutPrefix(supplied, passwordProofPrefix); isProof {
		nonce, sig, found := strings.Cut(rest, ":")
		if !found || !validHex(nonce, 64) || !validHex(sig, 64) {
			return false, ""
		}
		if !a.consumeChallenge(nonce, scope) || !verifyPasswordProof(hash, nonce, sig) {
			return false, ""
		}
		return true, ""
	}
	if !verifyPassword(hash, supplied) {
		return false, ""
	}
	if legacyPassword(hash) {
		return true, hashPassword(digest(supplied))
	}
	return true, ""
}

func (a *app) changePassword(w http.ResponseWriter, r *http.Request, sessionID string) {
	current, replacement := r.PostForm.Get("current_password"), r.PostForm.Get("new_password")
	target := r.PostForm.Get("password_type")
	if target != "admin" && target != "viewer" {
		http.Error(w, "请选择密码类型", http.StatusBadRequest)
		return
	}
	replacementDigest, valid := passwordDigest(replacement)
	confirmation, confirmed := passwordDigest(r.PostForm.Get("confirm_password"))
	if !valid || !confirmed || replacementDigest != confirmation {
		http.Error(w, "两次输入的新密码需一致，且长度为 10–32 字节", http.StatusBadRequest)
		return
	}
	select {
	case a.loginSlots <- struct{}{}:
		defer func() { <-a.loginSlots }()
	default:
		http.Error(w, "请稍后重试", http.StatusTooManyRequests)
		return
	}
	a.mu.RLock()
	adminHash, viewerHash := a.data.AdminHash, a.data.ViewerHash
	signedIn := a.valid(sessionID, "admin", false)
	a.mu.RUnlock()
	if !signedIn {
		http.Error(w, "当前管理员密码不正确或会话已失效", http.StatusUnauthorized)
		return
	}
	ok, _ := a.verifyAuthCredential("change:admin", adminHash, current)
	if !ok {
		pwLabel := "管理员"
		if target == "viewer" {
			pwLabel = "访客"
		}
		a.recordAudit("auth", "warn", "改密失败", "管理员", "", clientIP(r), "修改"+pwLabel+"密码失败：当前密码校验未通过")
		http.Error(w, "当前管理员密码不正确或会话已失效", http.StatusUnauthorized)
		return
	}
	previousHash := viewerHash
	if target == "admin" {
		previousHash = adminHash
	}
	if passwordHashDigest(previousHash, replacementDigest) || (legacyPassword(previousHash) && verifyPassword(previousHash, replacement)) {
		http.Error(w, "新密码需与此账号的当前密码不同", http.StatusBadRequest)
		return
	}
	hash := hashPassword(replacementDigest)

	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	a.mu.RLock()
	validSession := a.valid(sessionID, "admin", false) && adminHash == a.data.AdminHash && viewerHash == a.data.ViewerHash
	data := a.data
	a.mu.RUnlock()
	if !validSession {
		http.Error(w, "密码已变更，请重新登录", http.StatusConflict)
		return
	}
	data.Sessions = nil
	if target == "admin" {
		data.AdminHash = hash
	} else {
		data.ViewerHash = hash
	}
	if err := a.writeStateFile(data); err != nil {
		log.Printf("save replacement password: %v", err)
		http.Error(w, "无法保存密码", http.StatusInternalServerError)
		return
	}
	a.mu.Lock()
	a.data = data
	clear(a.tickets)
	clear(a.authChallenges)
	a.mu.Unlock()
	go a.closeAllClientSessionStreams()
	id := a.issueSession("admin", loginLifetime, "")
	setSession(w, id)
	pwLabel := "管理员"
	section := "security"
	if target == "viewer" {
		pwLabel = "访客"
		section = "access"
	}
	a.recordAudit("auth", "info", "修改密码", "管理员", "", clientIP(r), "已更新"+pwLabel+"密码，并吊销原有会话")
	http.Redirect(w, r, "/?password="+target+"#"+section, http.StatusSeeOther)
}
