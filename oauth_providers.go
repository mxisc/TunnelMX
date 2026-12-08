package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type socialProvider struct {
	ID, Name, Authorize, Token, Profile, Scope, DocURL string
	PKCE                                               bool
}

var socialProviders = []socialProvider{
	{"qq", "QQ", "https://graph.qq.com/oauth2.0/authorize", "https://graph.qq.com/oauth2.0/token", "https://graph.qq.com/oauth2.0/me", "get_user_info", "https://wiki.connect.qq.com/%E5%87%86%E5%A4%87%E5%B7%A5%E4%BD%9C_oauth2-0", false},
	{"wechat", "微信扫码", "https://open.weixin.qq.com/connect/qrconnect", "https://api.weixin.qq.com/sns/oauth2/access_token", "", "snsapi_login", "https://developers.weixin.qq.com/doc/oplatform/Website_App/WeChat_Login/Wechat_Login.html", false},
	{"github", "GitHub", "https://github.com/login/oauth/authorize", "https://github.com/login/oauth/access_token", "https://api.github.com/user", "", "https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/creating-an-oauth-app", true},
	{"google", "Google", "https://accounts.google.com/o/oauth2/v2/auth", "https://oauth2.googleapis.com/token", "https://openidconnect.googleapis.com/v1/userinfo", "openid profile", "https://developers.google.com/identity/protocols/oauth2/web-server", true},
	{"microsoft", "Microsoft", "https://login.microsoftonline.com/common/oauth2/v2.0/authorize", "https://login.microsoftonline.com/common/oauth2/v2.0/token", "https://graph.microsoft.com/oidc/userinfo", "openid profile", "https://learn.microsoft.com/en-us/entra/identity-platform/quickstart-register-app", true},
	{"discord", "Discord", "https://discord.com/oauth2/authorize", "https://discord.com/api/oauth2/token", "https://discord.com/api/v10/users/@me", "identify", "https://discord.com/developers/docs/topics/oauth2", false},
}

func findSocialProvider(id string) (socialProvider, bool) {
	for _, provider := range socialProviders {
		if provider.ID == id {
			return provider, true
		}
	}
	return socialProvider{}, false
}

type oauthIdentity struct {
	Subject, Name string
}

var errProviderResponse = errors.New("invalid response from identity provider")

func (p socialProvider) identity(ctx context.Context, client *http.Client, config socialConfig, callback, code, verifier string) (oauthIdentity, error) {
	params := url.Values{
		"grant_type": {"authorization_code"}, "code": {code},
		"client_id": {config.ClientID}, "client_secret": {config.Secret}, "redirect_uri": {callback},
	}
	if p.PKCE {
		params.Set("code_verifier", verifier)
	}
	method, endpoint := http.MethodPost, p.Token
	switch p.ID {
	case "qq":
		params.Set("fmt", "json")
		method, endpoint = http.MethodGet, p.Token+"?"+params.Encode()
	case "wechat":
		params = url.Values{"appid": {config.ClientID}, "secret": {config.Secret}, "code": {code}, "grant_type": {"authorization_code"}}
		method, endpoint = http.MethodGet, p.Token+"?"+params.Encode()
	}
	var credential struct {
		AccessToken string `json:"access_token"`
		OpenID      string `json:"openid"`
	}
	if err := providerJSON(ctx, client, method, endpoint, params, "", &credential); err != nil {
		return oauthIdentity{}, fmt.Errorf("token exchange: %w", err)
	}
	if credential.AccessToken == "" {
		return oauthIdentity{}, fmt.Errorf("token exchange: missing access_token: %w", errProviderResponse)
	}
	if p.ID == "wechat" {
		return oauthIdentity{Subject: credential.OpenID}, nil
	}

	var profile struct {
		Subject    string          `json:"sub"`
		ID         json.RawMessage `json:"id"`
		ClientID   string          `json:"client_id"`
		OpenID     string          `json:"openid"`
		Name       string          `json:"name"`
		Login      string          `json:"login"`
		Username   string          `json:"username"`
		GlobalName string          `json:"global_name"`
	}
	endpoint, bearer := p.Profile, credential.AccessToken
	if p.ID == "qq" {
		endpoint += "?" + (url.Values{"access_token": {bearer}, "fmt": {"json"}}).Encode()
		bearer = ""
	}
	if err := providerJSON(ctx, client, http.MethodGet, endpoint, nil, bearer, &profile); err != nil {
		return oauthIdentity{}, fmt.Errorf("profile fetch: %w", err)
	}
	switch p.ID {
	case "qq":
		if profile.ClientID != config.ClientID {
			return oauthIdentity{}, fmt.Errorf("qq client_id mismatch: %w", errProviderResponse)
		}
		return oauthIdentity{Subject: profile.OpenID}, nil
	case "github":
		var id json.Number
		if err := json.Unmarshal(profile.ID, &id); err != nil {
			return oauthIdentity{}, fmt.Errorf("github id decode: %w", err)
		}
		return oauthIdentity{Subject: id.String(), Name: profile.Login}, nil
	case "discord":
		var id string
		if err := json.Unmarshal(profile.ID, &id); err != nil {
			return oauthIdentity{}, fmt.Errorf("discord id decode: %w", err)
		}
		name := profile.GlobalName
		if name == "" {
			name = profile.Username
		}
		return oauthIdentity{Subject: id, Name: name}, nil
	default:
		return oauthIdentity{Subject: profile.Subject, Name: profile.Name}, nil
	}
}

func providerJSON(ctx context.Context, client *http.Client, method, endpoint string, params url.Values, bearer string, response any) error {
	var body io.Reader
	if method == http.MethodPost {
		body = strings.NewReader(params.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "TunnelMX")
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("http request: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d: %w", res.StatusCode, errProviderResponse)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 256<<10)).Decode(response); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
