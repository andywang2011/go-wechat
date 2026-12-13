package qrcode

import (
	"context"
)

const (
	// PathGenerateURLLink POST /wxa/generate_urllink — generate encrypted URL Link
	PathGenerateURLLink = "/wxa/generate_urllink"

	// PathQueryURLLink POST /wxa/query_urllink — query encrypted URL Link
	PathQueryURLLink = "/wxa/query_urllink"
)

// GenerateURLLinkReq generates encrypted URL Link.
type GenerateURLLinkReq struct {
	// Path is the mini program page path.
	Path string
	// Query is the page query string.
	Query string
	// EnvVersion is release, trial, or develop.
	EnvVersion string
	// ExpireType is 0 (timestamp) or 1 (interval days).
	ExpireType int
	// ExpireTime is Unix timestamp expiry when ExpireType is 0.
	ExpireTime int64
	// ExpireInterval is days until expiry when ExpireType is 1.
	ExpireInterval int
}

// GenerateURLLinkResp is the generate_urllink response.
type GenerateURLLinkResp struct {
	RespErr
	// URLLink is the generated URL Link.
	URLLink string `json:"url_link,omitempty"`
}

// QueryURLLinkReq queries URL Link config.
type QueryURLLinkReq struct {
	// URLLink is the URL Link to query.
	URLLink string
}

// QueryURLLinkResp is the query_urllink response.
type QueryURLLinkResp struct {
	RespErr
	// URLLinkInfo holds decoded URL Link metadata.
	URLLinkInfo *URLLinkInfo `json:"url_link_info,omitempty"`
}

// URLLinkInfo holds URL Link query details.
type URLLinkInfo struct {
	// URLLink is the URL Link string.
	URLLink string `json:"url_link,omitempty"`
	// ExpireTime is Unix expiry when applicable.
	ExpireTime int64 `json:"expire_time,omitempty"`
}

// GenerateURLLink creates a mini program URL link (POST /wxa/generate_urllink).
func (c *Client) GenerateURLLink(ctx context.Context, appkey, accessToken string, req GenerateURLLinkReq) (*GenerateURLLinkResp, error) {
	body := map[string]interface{}{}
	if req.Path != "" {
		body["path"] = req.Path
	}
	if req.Query != "" {
		body["query"] = req.Query
	}
	if req.EnvVersion != "" {
		body["env_version"] = req.EnvVersion
	}
	if req.ExpireType > 0 || req.ExpireTime > 0 || req.ExpireInterval > 0 {
		body["expire_type"] = req.ExpireType
		if req.ExpireTime > 0 {
			body["expire_time"] = req.ExpireTime
		}
		if req.ExpireInterval > 0 {
			body["expire_interval"] = req.ExpireInterval
		}
	}
	var resp GenerateURLLinkResp
	err := c.postJSON(ctx, appkey, accessToken, PathGenerateURLLink, body, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// QueryURLLink queries a mini program URL link (POST /wxa/query_urllink).
func (c *Client) QueryURLLink(ctx context.Context, appkey, accessToken string, req QueryURLLinkReq) (*QueryURLLinkResp, error) {
	var resp QueryURLLinkResp
	err := c.postJSON(ctx, appkey, accessToken, PathQueryURLLink, map[string]string{
		"url_link": req.URLLink,
	}, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
