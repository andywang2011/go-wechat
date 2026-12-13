package common

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

const (
	// AccessTokenPath GET /cgi-bin/token — shared by mini program, official account, etc.
	// Doc: https://developers.weixin.qq.com/miniprogram/dev/server/API/mp-access-token/api_getaccesstoken.html
	AccessTokenPath = "/cgi-bin/token" //nolint:gosec // G101: an API path, not a credential
)

// AccessTokenProvider returns access_token by appkey.
// Implementations (memory, Redis) live in the application layer.
type AccessTokenProvider interface {
	GetAccessToken(ctx context.Context, appkey string) (string, error)
}

// RespErr is the common WeChat API error envelope.
type RespErr struct {
	// Errcode is 0 on success.
	Errcode int `json:"errcode,omitempty"`
	// Errmsg is the error message when Errcode is non-zero.
	Errmsg string `json:"errmsg,omitempty"`
}

// AccessTokenResult is the response from FetchAccessToken.
type AccessTokenResult struct {
	RespErr
	// AccessToken is the credential used for subsequent Open API calls.
	AccessToken string `json:"access_token"`
	// ExpiresIn is the token lifetime in seconds.
	ExpiresIn int `json:"expires_in"`
}

// FetchAccessToken performs a stateless HTTP call to obtain access_token.
func FetchAccessToken(ctx context.Context, cred AppCredential, client *http.Client) (*AccessTokenResult, error) {
	if client == nil {
		return nil, fmt.Errorf("common: http client is required")
	}
	host, err := ResolveHost(cred.Host)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("grant_type", "client_credential")
	q.Set("appid", cred.AppID)
	q.Set("secret", cred.Secret)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, host+AccessTokenPath+"?"+q.Encode(), nil)
	if err != nil {
		return nil, StripURLError(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, StripURLError(err)
	}
	defer resp.Body.Close()

	b, err := ReadBody(resp, MaxResponseBytes)
	if err != nil {
		return nil, fmt.Errorf("common: read body: %w", err)
	}
	var body AccessTokenResult
	if err := json.Unmarshal(b, &body); err != nil {
		return nil, fmt.Errorf("common: unmarshal: %w", err)
	}
	if body.Errcode != 0 {
		return nil, fmt.Errorf("common: token error: %d %s", body.Errcode, body.Errmsg)
	}
	if body.AccessToken == "" {
		return nil, fmt.Errorf("common: access_token empty")
	}
	return &body, nil
}

// StripURLError removes the request URL from errors returned by net/http. The
// URL carries secrets in its query (appid/secret, access_token, API keys), and
// *url.Error prints it. The operation and underlying cause are kept.
func StripURLError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Errorf("wechat: request %s failed: %w", ue.Op, ue.Err)
	}
	return err
}

// CacheTTL derives how long, in seconds, to cache a token whose lifetime is
// expiresIn seconds. The result never exceeds the token lifetime: a 120s safety
// margin is kept for normal tokens, and tokens shorter than 240s are cached for
// half their lifetime. An unknown lifetime (expiresIn <= 0) caches for 300s.
// The upper bound is 86400s.
func CacheTTL(expiresIn int) int {
	var ttl int
	switch {
	case expiresIn <= 0:
		ttl = 300
	case expiresIn > 240:
		ttl = expiresIn - 120
	default:
		ttl = expiresIn / 2
	}
	if ttl < 1 {
		ttl = 1
	}
	if ttl > 86400 {
		ttl = 86400
	}
	return ttl
}
