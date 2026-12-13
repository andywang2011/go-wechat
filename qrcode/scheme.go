package qrcode

import (
	"context"
)

const (
	// PathQueryScheme POST /wxa/queryscheme — query URL scheme
	PathQueryScheme = "/wxa/queryscheme"

	// PathGenerateScheme POST /wxa/generatescheme — generate encrypted URL scheme
	PathGenerateScheme = "/wxa/generatescheme"

	// PathGenerateNFCScheme POST /wxa/generatenfcscheme — generate NFC URL scheme
	PathGenerateNFCScheme = "/wxa/generatenfcscheme"
)

// JumpWxa is the target mini program page for scheme / link generation.
type JumpWxa struct {
	// Path is the page path without query.
	Path string `json:"path,omitempty"`
	// Query is the page query string without leading ?.
	Query string `json:"query,omitempty"`
	// EnvVersion is release, trial, or develop.
	EnvVersion string `json:"env_version,omitempty"`
}

// GenerateSchemeReq generates an encrypted URL scheme.
type GenerateSchemeReq struct {
	// JumpWxa is the landing page when the scheme is opened.
	JumpWxa *JumpWxa
	// IsExpire enables expiry when true.
	IsExpire bool
	// ExpireType is 0 (timestamp) or 1 (interval days).
	ExpireType int
	// ExpireTime is Unix timestamp expiry when ExpireType is 0.
	ExpireTime int64
	// ExpireInterval is days until expiry when ExpireType is 1.
	ExpireInterval int
}

// GenerateSchemeResp is the generatescheme response.
type GenerateSchemeResp struct {
	RespErr
	// OpenLink is the generated URL scheme.
	OpenLink string `json:"openlink,omitempty"`
}

// QuerySchemeReq queries scheme info.
type QuerySchemeReq struct {
	// Scheme is the URL scheme to query.
	Scheme string
}

// QuerySchemeResp is the queryscheme response.
type QuerySchemeResp struct {
	RespErr
	// SchemeInfo holds decoded scheme metadata.
	SchemeInfo *SchemeInfo `json:"scheme_info,omitempty"`
}

// SchemeInfo holds scheme query details.
type SchemeInfo struct {
	// Scheme is the URL scheme string.
	Scheme string `json:"scheme,omitempty"`
	// OpenLink is the equivalent open link.
	OpenLink string `json:"openlink,omitempty"`
	// ExpireTime is Unix expiry when applicable.
	ExpireTime int64 `json:"expire_time,omitempty"`
}

// GenerateNFCSchemeReq generates NFC scheme.
type GenerateNFCSchemeReq struct {
	// JumpWxa is the landing page when the NFC tag is tapped.
	JumpWxa *JumpWxa
	// SN is the device serial number.
	SN string
	// ModelID is the device model ID registered with WeChat.
	ModelID string
}

// GenerateNFCSchemeResp is the generatenfcscheme response.
type GenerateNFCSchemeResp struct {
	RespErr
	// OpenLink is the generated NFC scheme link.
	OpenLink string `json:"openlink,omitempty"`
}

// QueryScheme queries a mini program URL scheme (POST /wxa/queryscheme).
func (c *Client) QueryScheme(ctx context.Context, appkey, accessToken string, req QuerySchemeReq) (*QuerySchemeResp, error) {
	var resp QuerySchemeResp
	err := c.postJSON(ctx, appkey, accessToken, PathQueryScheme, map[string]string{
		"scheme": req.Scheme,
	}, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GenerateScheme creates a mini program URL scheme (POST /wxa/generatescheme).
func (c *Client) GenerateScheme(ctx context.Context, appkey, accessToken string, req GenerateSchemeReq) (*GenerateSchemeResp, error) {
	body := map[string]interface{}{}
	if req.JumpWxa != nil {
		body["jump_wxa"] = req.JumpWxa
	}
	if req.IsExpire {
		body["is_expire"] = true
		body["expire_type"] = req.ExpireType
		if req.ExpireTime > 0 {
			body["expire_time"] = req.ExpireTime
		}
		if req.ExpireInterval > 0 {
			body["expire_interval"] = req.ExpireInterval
		}
	}
	var resp GenerateSchemeResp
	err := c.postJSON(ctx, appkey, accessToken, PathGenerateScheme, body, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GenerateNFCScheme creates an NFC URL scheme (POST /wxa/generatenfcscheme).
func (c *Client) GenerateNFCScheme(ctx context.Context, appkey, accessToken string, req GenerateNFCSchemeReq) (*GenerateNFCSchemeResp, error) {
	body := map[string]interface{}{
		"sn":       req.SN,
		"model_id": req.ModelID,
	}
	if req.JumpWxa != nil {
		body["jump_wxa"] = req.JumpWxa
	}
	var resp GenerateNFCSchemeResp
	err := c.postJSON(ctx, appkey, accessToken, PathGenerateNFCScheme, body, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
