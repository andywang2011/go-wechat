package qrcode

import (
	"context"
)

const (
	// PathGetWxaCode POST /wxa/getwxacode — get Mini Program code (limited quantity)
	PathGetWxaCode = "/wxa/getwxacode"

	// PathGetWxaCodeUnlimit POST /wxa/getwxacodeunlimit — get unlimited Mini Program code
	PathGetWxaCodeUnlimit = "/wxa/getwxacodeunlimit"

	// PathCreateWxaQRCode POST /cgi-bin/wxaapp/createwxaqrcode — get Mini Program QR code
	PathCreateWxaQRCode = "/cgi-bin/wxaapp/createwxaqrcode"
)

// ImageResult is a successful wxacode / QR image response (binary body).
type ImageResult struct {
	// ContentType is the HTTP Content-Type of the image bytes.
	ContentType string
	// Data is the raw image payload.
	Data []byte
}

// LineColor for wxacode line color when auto_color is false.
type LineColor struct {
	// R is the red component (divided by 255 in the API).
	R int `json:"r"`
	// G is the green component.
	G int `json:"g"`
	// B is the blue component.
	B int `json:"b"`
}

// GetWxaCodeReq requests a limited wxacode for a specific path.
type GetWxaCodeReq struct {
	// Path is the mini program page path (max length per WeChat docs).
	Path string
	// Width is the QR image width in pixels.
	Width int
	// AutoColor uses default line colors when true.
	AutoColor bool
	// LineColor sets custom RGB when AutoColor is false.
	LineColor *LineColor
	// IsHyaline renders a transparent background when true.
	IsHyaline bool
}

// GetWxaCodeUnlimitReq requests unlimited wxacode (scene-based).
type GetWxaCodeUnlimitReq struct {
	// Scene is the scene parameter passed when scanning (max 32 chars).
	Scene string
	// Page is the target page; omit to use the homepage.
	Page string
	// CheckPath validates Page exists when true.
	CheckPath bool
	// EnvVersion is release, trial, or develop.
	EnvVersion string
	// Width is the QR image width in pixels.
	Width int
	// AutoColor uses default line colors when true.
	AutoColor bool
	// LineColor sets custom RGB when AutoColor is false.
	LineColor *LineColor
	// IsHyaline renders a transparent background when true.
	IsHyaline bool
}

// CreateWxaQRCodeReq requests a legacy mini program QR code.
type CreateWxaQRCodeReq struct {
	// Path is the mini program page path.
	Path string
	// Width is the QR image width in pixels (default 430).
	Width int
}

// GetWxaCode returns a mini program code image with a limited number of codes (POST /wxa/getwxacode).
func (c *Client) GetWxaCode(ctx context.Context, appkey, accessToken string, req GetWxaCodeReq) (*ImageResult, error) {
	body := map[string]interface{}{
		"path": req.Path,
	}
	if req.Width > 0 {
		body["width"] = req.Width
	}
	if req.AutoColor {
		body["auto_color"] = true
	}
	if req.LineColor != nil {
		body["line_color"] = req.LineColor
	}
	if req.IsHyaline {
		body["is_hyaline"] = true
	}
	return c.postImage(ctx, appkey, accessToken, PathGetWxaCode, body)
}

// GetWxaCodeUnlimit returns a mini program code image for an unlimited number of scenes (POST /wxa/getwxacodeunlimit).
func (c *Client) GetWxaCodeUnlimit(ctx context.Context, appkey, accessToken string, req GetWxaCodeUnlimitReq) (*ImageResult, error) {
	body := map[string]interface{}{
		"scene": req.Scene,
	}
	if req.Page != "" {
		body["page"] = req.Page
	}
	if req.CheckPath {
		body["check_path"] = true
	}
	if req.EnvVersion != "" {
		body["env_version"] = req.EnvVersion
	}
	if req.Width > 0 {
		body["width"] = req.Width
	}
	if req.AutoColor {
		body["auto_color"] = true
	}
	if req.LineColor != nil {
		body["line_color"] = req.LineColor
	}
	if req.IsHyaline {
		body["is_hyaline"] = true
	}
	return c.postImage(ctx, appkey, accessToken, PathGetWxaCodeUnlimit, body)
}

// CreateWxaQRCode returns a mini program QR code image (POST /cgi-bin/wxaapp/createwxaqrcode).
func (c *Client) CreateWxaQRCode(ctx context.Context, appkey, accessToken string, req CreateWxaQRCodeReq) (*ImageResult, error) {
	body := map[string]interface{}{
		"path": req.Path,
	}
	if req.Width > 0 {
		body["width"] = req.Width
	}
	return c.postImage(ctx, appkey, accessToken, PathCreateWxaQRCode, body)
}
