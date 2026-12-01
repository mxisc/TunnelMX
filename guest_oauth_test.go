package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type oauthTransport func(*http.Request) (*http.Response, error)

func (f oauthTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func oauthJSON(body string) *http.Response {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

func TestSocialProviderIdentityResponses(t *testing.T) {
	for _, provider := range socialProviders {
		t.Run(provider.ID, func(t *testing.T) {
			config := socialConfig{Enabled: true, ClientID: "test-client", Secret: "test-key"}
			client := &http.Client{Transport: oauthTransport(func(r *http.Request) (*http.Response, error) {
				if strings.HasPrefix(r.URL.String(), provider.Token) {
					if err := r.ParseForm(); err != nil || r.Form.Get("code") != "code" {
						t.Fatalf("invalid token request: %s", r.Method)
					}
					switch provider.ID {
					case "qq":
						if r.Method != http.MethodGet || r.Form.Get("fmt") != "json" {
							t.Fatal("unexpected QQ token request")
						}
					case "wechat":
						if r.Method != http.MethodGet || r.Form.Get("appid") != config.ClientID || r.Form.Get("secret") != config.Secret {
							t.Fatal("unexpected WeChat token request")
						}
						return oauthJSON(`{"access_token":"access","openid":"123"}`), nil
					default:
						if r.Method != http.MethodPost || r.Form.Get("client_secret") != config.Secret {
							t.Fatal("unexpected token request")
						}
					}
					if provider.PKCE && r.Form.Get("code_verifier") != "verifier" {
						t.Fatal("missing PKCE verifier")
					}
					return oauthJSON(`{"access_token":"access"}`), nil
				}
				if !strings.HasPrefix(r.URL.String(), provider.Profile) {
					t.Fatalf("wrong profile endpoint: %s", r.URL.Host)
				}
				if provider.ID == "qq" {
					if r.URL.Query().Get("access_token") != "access" || r.URL.Query().Get("fmt") != "json" {
						t.Fatal("unexpected QQ profile request")
					}
					return oauthJSON(`{"client_id":"test-client","openid":"123"}`), nil
				}
				if r.Header.Get("Authorization") != "Bearer access" {
					t.Fatal("missing profile bearer credential")
				}
				switch provider.ID {
				case "github":
					return oauthJSON(`{"id":123,"login":"guest"}`), nil
				case "discord":
					return oauthJSON(`{"id":"123","username":"guest"}`), nil
				default:
					return oauthJSON(`{"sub":"123","name":"guest"}`), nil
				}
			})}
			identity, err := provider.identity(context.Background(), client, config, "https://panel.example.test/callback", "code", "verifier")
			if err != nil || identity.Subject != "123" {
				t.Fatalf("identity verification failed: %+v, %v", identity, err)
			}
		})
	}
}

func TestOAuthApprovalAndRevocation(t *testing.T) {
	a, admin := testAdmin(t)
	host := "nas." + a.domain
	a.data.Routes[host] = route{Revision: secret()}
	expectCode(t, adminRequest(a, admin, "POST", "/", url.Values{"action": {"guest-password"}}), 400)
	expectCode(t, adminRequest(a, admin, "POST", "/", url.Values{
		"action": {"guest-provider"}, "provider": {"github"}, "enabled": {"on"}, "client_id": {"test-client"}, "secret": {"test-app-secret"},
	}), 303)
	expectCode(t, adminRequest(a, admin, "POST", "/", url.Values{"action": {"guest-password"}}), 303)
	page := adminRequest(a, admin, "GET", "/", nil)
	if strings.Contains(page.Body.String(), "test-app-secret") {
		t.Fatal("admin page exposed application secret")
	}
	login := internal + "visit?host=" + host
	guestPage := adminRequest(a, "", "GET", login, nil)
	if !strings.Contains(guestPage.Body.String(), "GitHub登录") || strings.Contains(guestPage.Body.String(), "Google登录") ||
		strings.Contains(guestPage.Body.String(), `name="password"`) || strings.Contains(guestPage.Body.String(), "或使用第三方账号") {
		t.Fatal("guest login page does not match the enabled methods")
	}
	expectCode(t, adminRequest(a, "", "POST", login, url.Values{"password": {"whatever-password"}}), 403)

	var challenge string
	a.oauthClient = &http.Client{Transport: oauthTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodPost {
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			hash := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
			if challenge != base64.RawURLEncoding.EncodeToString(hash[:]) {
				t.Fatal("PKCE verifier does not match challenge")
			}
			return oauthJSON(`{"access_token":"sample-token"}`), nil
		}
		return oauthJSON(`{"id":42,"login":"guest-account"}`), nil
	})}
	request := func(domain, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "https://"+domain+path, nil)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		result := httptest.NewRecorder()
		a.ServeHTTP(result, r)
		return result
	}
	start := func() (string, *http.Cookie) {
		res := request(a.admin, internal+"oauth/github/start?host="+host+"&next=%2Ffiles", nil)
		expectCode(t, res, 303)
		location, err := res.Result().Location()
		if err != nil {
			t.Fatal(err)
		}
		challenge = location.Query().Get("code_challenge")
		query := url.Values{"state": {location.Query().Get("state")}, "code": {"code"}}
		return callbackPath("github") + "?" + query.Encode(), res.Result().Cookies()[0]
	}

	callback, cookie := start()
	expectCode(t, request(a.admin, callback, &http.Cookie{Name: socialCookie, Value: secret()}), 403)
	pending := request(a.admin, callback, cookie)
	expectCode(t, pending, 200)
	key := digest("github\x00test-client\x0042")
	if a.data.Guests[key].Status != "pending" || !strings.Contains(pending.Body.String(), key[:12]) {
		t.Fatal("guest was not registered for approval")
	}
	expectCode(t, request(a.admin, callback, cookie), 403)
	expectCode(t, adminRequest(a, admin, "POST", "/", url.Values{"action": {"guest-approve"}, "guest": {key}}), 303)
	callback, cookie = start()
	approved := request(a.admin, callback, cookie)
	expectCode(t, approved, 303)
	grantURL, err := approved.Result().Location()
	if err != nil || grantURL.Host != host || grantURL.Query().Get("next") != "/files" {
		t.Fatal("guest grant redirected to an unexpected resource", err)
	}
	grant := request(host, grantURL.RequestURI(), nil)
	expectCode(t, grant, 303)
	session := grant.Result().Cookies()[0]
	expectCode(t, request(host, "/files", session), 503)
	expectCode(t, adminRequest(a, admin, "POST", "/", url.Values{"action": {"guest-deny"}, "guest": {key}}), 303)
	expectCode(t, request(host, "/files", session), 303)

	// guest-delete removes denied guest account.
	expectCode(t, adminRequest(a, admin, "POST", "/", url.Values{"action": {"guest-delete"}, "guest": {key}}), 303)
	if _, exists := a.data.Guests[key]; exists {
		t.Fatal("guest account was not deleted")
	}

	// Verify OAuth flow table evicts oldest flow instead of returning 429 when full.
	a.oauthLimiter = newRateLimiter(1000, time.Minute)
	for i := 0; i < 520; i++ {
		res := request(a.admin, internal+"oauth/github/start?host="+host+"&next=%2F", nil)
		expectCode(t, res, 303)
	}
	if len(a.socialFlows) != 512 {
		t.Fatalf("expected socialFlows capped at 512, got %d", len(a.socialFlows))
	}
}
