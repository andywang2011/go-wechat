package login

import (
	"context"
	"fmt"
	"net/url"

	"github.com/andywang2011/go-wechat/common"
)

const (
	// Jscode2sessionPath GET /sns/jscode2session — Mini Program login credential check
	// Doc: https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/user-login/code2Session.html
	Jscode2sessionPath = "/sns/jscode2session"

	// CheckSessionPath GET /wxa/checksession — verify login session
	// Doc: https://developers.weixin.qq.com/miniprogram/dev/server/API/user-login/api_checksessionkey.html
	CheckSessionPath = "/wxa/checksession"

	// ResetSessionPath GET /wxa/resetusersessionkey — reset login session
	// Doc: https://developers.weixin.qq.com/miniprogram/dev/server/API/user-login/api_resetusersessionkey.html
	ResetSessionPath = "/wxa/resetusersessionkey"

	// SystemError is WeChat's "system busy, retry later" errcode.
	SystemError = -1
	// InvalidCodeError is returned when the login code is invalid.
	InvalidCodeError = 40029
	// CodeUsedError is returned when the login code was already used.
	CodeUsedError = 40163
)

// Jscode2sessionResp is the code2Session response.
type Jscode2sessionResp struct {
	RespErr
	Openid     string `json:"openid,omitempty"`
	Unionid    string `json:"unionid,omitempty"`
	SessionKey string `json:"session_key,omitempty"`
}

// CheckSessionResp is the checkSession response (usually errcode/errmsg only).
type CheckSessionResp struct {
	RespErr
}

// ResetSessionResp is the resetUserSessionKey response.
type ResetSessionResp struct {
	RespErr
	Openid     string `json:"openid,omitempty"`
	SessionKey string `json:"session_key,omitempty"`
}

// Jscode2session exchanges js_code for session_key and openid (no access_token required).
func (c *Client) Jscode2session(ctx context.Context, appkey, jscode string) (*Jscode2sessionResp, error) {
	cfg, err := c.config.GetConfig(appkey)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("appid", cfg.AppID)
	q.Set("secret", cfg.Secret)
	q.Set("js_code", jscode)
	q.Set("grant_type", "authorization_code")

	host, err := common.ResolveHost(cfg.Host)
	if err != nil {
		return nil, err
	}
	var resp Jscode2sessionResp
	if err := c.get(ctx, host+Jscode2sessionPath+"?"+q.Encode(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CheckSession verifies the server-stored session_key via signature (requires access_token).
func (c *Client) CheckSession(ctx context.Context, appkey, accessToken string, req CheckSessionReq) (*CheckSessionResp, error) {
	cfg, err := c.config.GetConfig(appkey)
	if err != nil {
		return nil, err
	}
	sig, method, err := req.signature()
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("openid", req.OpenID)
	q.Set("signature", sig)
	q.Set("sig_method", method)

	var resp CheckSessionResp
	if err := c.sessionGet(ctx, cfg, accessToken, CheckSessionPath, q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ResetSession resets session_key and returns a new session_key (requires access_token).
func (c *Client) ResetSession(ctx context.Context, appkey, accessToken string, req ResetSessionReq) (*ResetSessionResp, error) {
	cfg, err := c.config.GetConfig(appkey)
	if err != nil {
		return nil, err
	}
	sig, method, err := req.signature()
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("openid", req.OpenID)
	q.Set("signature", sig)
	q.Set("sig_method", method)

	var resp ResetSessionResp
	if err := c.sessionGet(ctx, cfg, accessToken, ResetSessionPath, q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CheckSessionReq identifies the user and proves possession of session_key via signature.
type CheckSessionReq struct {
	OpenID     string
	SessionKey string // used to compute signature; not sent to WeChat
	Signature  string // optional; computed from SessionKey when empty
	SigMethod  string // optional; defaults to hmac_sha256
}

// ResetSessionReq has the same signature fields as CheckSessionReq.
type ResetSessionReq struct {
	OpenID     string
	SessionKey string
	Signature  string
	SigMethod  string
}

func (r CheckSessionReq) signature() (sig, method string, err error) {
	return sessionSig(r.OpenID, r.SessionKey, r.Signature, r.SigMethod)
}

func (r ResetSessionReq) signature() (sig, method string, err error) {
	return sessionSig(r.OpenID, r.SessionKey, r.Signature, r.SigMethod)
}

func sessionSig(openid, sessionKey, signature, sigMethod string) (string, string, error) {
	if openid == "" {
		return "", "", fmt.Errorf("login: openid is required")
	}
	if sessionKey == "" && signature == "" {
		return "", "", fmt.Errorf("login: session_key or signature is required")
	}
	sig := signature
	if sig == "" {
		sig = SessionSignature(sessionKey)
	}
	method := sigMethod
	if method == "" {
		method = sigMethodHMACSHA256
	}
	return sig, method, nil
}

func (c *Client) sessionGet(
	ctx context.Context,
	cfg Config,
	accessToken, path string,
	q url.Values,
	result interface{},
) error {
	if accessToken == "" {
		return fmt.Errorf("login: access_token is required")
	}
	host, err := common.ResolveHost(cfg.Host)
	if err != nil {
		return err
	}
	q.Set("access_token", accessToken)
	return c.get(ctx, host+path+"?"+q.Encode(), result)
}
