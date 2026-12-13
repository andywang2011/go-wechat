package pay

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

// OrderKind distinguishes normal vs combine order lifecycle APIs.
type OrderKind int

const (
	// OrderKindNormal is a single-merchant order.
	OrderKindNormal OrderKind = iota
	// OrderKindCombine is a combine (multi-sub-order) payment.
	OrderKindCombine
)

// Amount is an order amount in the smallest currency unit (CNY: fen).
type Amount struct {
	// Total is the order total in the smallest currency unit.
	Total int64
	// Currency is the ISO 4217 code; defaults to CNY when empty.
	Currency string
}

// PrepayBase holds fields common to all prepay channels.
type PrepayBase struct {
	// Description is the order title shown to the payer.
	Description string
	// OutTradeNo is the merchant-side unique order number.
	OutTradeNo string
	// NotifyURL receives payment result notifications.
	NotifyURL string
	// Amount is the order amount block.
	Amount Amount
	// Attach is optional merchant metadata echoed in callbacks.
	Attach string
	// TimeExpire is optional RFC3339 expiry (e.g. 2015-05-20T13:29:35+08:00).
	TimeExpire string
	// AppID overrides Config.DefaultAppID when set.
	AppID string
	// GoodsTag is an optional order discount tag.
	GoodsTag string
}

// PayerInfo is required for JSAPI / combine JSAPI.
type PayerInfo struct {
	// OpenID is the payer's WeChat OpenID under the paying app.
	OpenID string
}

// H5SceneInfo is required for H5 and combine H5.
type H5SceneInfo struct {
	// Type is the scene type (iOS, Android, Wap).
	Type string
	// AppName is the app or site name shown in the payment page.
	AppName string
	// AppURL is the official site URL for Wap type.
	AppURL string
	// BundleID is the iOS bundle identifier for iOS type.
	BundleID string
	// PackageName is the Android package name for Android type.
	PackageName string
	// ClientIP is the payer's real client IP (required by WeChat Pay H5).
	// Must not be a placeholder such as 127.0.0.1.
	ClientIP string
}

// SubOrder is one sub-order in a combine payment.
type SubOrder struct {
	// MchID is the sub-merchant WeChat Pay merchant ID.
	MchID string
	// Attach is optional merchant metadata for this sub-order.
	Attach string
	// Description is the sub-order title.
	Description string
	// OutTradeNo is the merchant-side unique sub-order number.
	OutTradeNo string
	// Amount is the sub-order amount block.
	Amount Amount
}

// CombineInfo is required for combine-* channels.
type CombineInfo struct {
	// CombineOutTradeNo is the merchant-side combine order number.
	CombineOutTradeNo string
	// SubOrders lists each sub-order in the combine payment.
	SubOrders []SubOrder
}

// PrepayRequest is the unified prepay input; Channel selects the API.
type PrepayRequest struct {
	// Channel selects JSAPI, Native, H5, APP, or combine variants.
	Channel Channel
	// Base holds common prepay fields.
	Base PrepayBase
	// Payer is required for JSAPI and combine JSAPI channels.
	Payer *PayerInfo
	// Scene is required for H5 and combine H5 channels.
	Scene *H5SceneInfo
	// Combine is required for combine payment channels.
	Combine *CombineInfo
}

// JSAPIInvokeParams are returned to the front end for JSAPI / mini program pay.
type JSAPIInvokeParams struct {
	// AppID is the WeChat app ID.
	AppID string
	// TimeStamp is the Unix timestamp string for the pay signature.
	TimeStamp string
	// NonceStr is a random string for the pay signature.
	NonceStr string
	// Package is the prepay_id package string (prepay_id=...).
	Package string
	// SignType is the signature algorithm (RSA).
	SignType string
	// PaySign is the RSA signature over the invoke parameters.
	PaySign string
}

// NativeResult holds the QR code URL.
type NativeResult struct {
	// CodeURL is the QR code URL for Native pay.
	CodeURL string
}

// H5Result holds the redirect URL.
type H5Result struct {
	// H5URL is the redirect URL for H5 pay.
	H5URL string
}

// APPResult holds prepay_id for the mobile app SDK.
type APPResult struct {
	// PrepayID is the prepay_id for the mobile SDK invoke.
	PrepayID string
}

// CombinePrepayResult holds combine prepay outcomes.
type CombinePrepayResult struct {
	// PrepayID is the combine prepay_id when applicable.
	PrepayID string
	// CodeURL is the Native QR URL when applicable.
	CodeURL string
	// H5URL is the H5 redirect URL when applicable.
	H5URL string
}

// PrepayResponse is filled according to Channel.
type PrepayResponse struct {
	// Channel echoes the prepay channel used.
	Channel Channel
	// PrepayID is the WeChat prepay_id when returned directly.
	PrepayID string

	// JSAPI holds front-end invoke params for JSAPI / mini program pay.
	JSAPI *JSAPIInvokeParams
	// Native holds the QR code URL for Native pay.
	Native *NativeResult
	// H5 holds the redirect URL for H5 pay.
	H5 *H5Result
	// APP holds prepay_id for the mobile SDK.
	APP *APPResult
	// Combine holds combine-specific prepay outcomes.
	Combine *CombinePrepayResult
}

const (
	outTradeNoMinLen = 6
	outTradeNoMaxLen = 32
)

// Validate checks PrepayRequest for the selected channel.
func (r PrepayRequest) Validate(cfg Config) error {
	if !r.Channel.IsValid() {
		return fmt.Errorf("pay: invalid channel %q", r.Channel)
	}
	if err := r.Base.validate(); err != nil {
		return err
	}
	if r.Channel.IsCombine() {
		return r.validateCombine(cfg)
	}
	switch r.Channel {
	case ChannelJSAPI:
		if r.Payer == nil || strings.TrimSpace(r.Payer.OpenID) == "" {
			return fmt.Errorf("pay: payer openid is required for %s", r.Channel)
		}
	case ChannelH5:
		if r.Scene == nil || strings.TrimSpace(r.Scene.Type) == "" {
			return fmt.Errorf("pay: h5 scene type is required for %s", r.Channel)
		}
		if _, err := payerIP(r.Scene.ClientIP); err != nil {
			return err
		}
	case ChannelNative, ChannelAPP:
		// base fields only
	}
	if resolveAppID(r.Base, cfg) == "" {
		return fmt.Errorf("pay: app_id is required (set base.app_id or config.default_app_id)")
	}
	return nil
}

func (b PrepayBase) validate() error {
	if strings.TrimSpace(b.Description) == "" {
		return fmt.Errorf("pay: description is required")
	}
	n := len(b.OutTradeNo)
	if n < outTradeNoMinLen || n > outTradeNoMaxLen {
		return fmt.Errorf("pay: out_trade_no length must be %d-%d", outTradeNoMinLen, outTradeNoMaxLen)
	}
	if strings.TrimSpace(b.NotifyURL) == "" {
		return fmt.Errorf("pay: notify_url is required")
	}
	if !strings.HasPrefix(strings.ToLower(b.NotifyURL), "https://") {
		return fmt.Errorf("pay: notify_url must use HTTPS")
	}
	if b.Amount.Total <= 0 {
		return fmt.Errorf("pay: amount.total must be positive")
	}
	if b.TimeExpire != "" {
		if _, err := time.Parse(time.RFC3339, b.TimeExpire); err != nil {
			return fmt.Errorf("pay: time_expire must be RFC3339: %w", err)
		}
	}
	return nil
}

func (r PrepayRequest) validateCombine(cfg Config) error {
	if r.Combine == nil {
		return fmt.Errorf("pay: combine info is required for %s", r.Channel)
	}
	if strings.TrimSpace(r.Combine.CombineOutTradeNo) == "" {
		return fmt.Errorf("pay: combine_out_trade_no is required")
	}
	if len(r.Combine.SubOrders) == 0 {
		return fmt.Errorf("pay: at least one sub_order is required")
	}
	for i, sub := range r.Combine.SubOrders {
		if strings.TrimSpace(sub.MchID) == "" {
			return fmt.Errorf("pay: sub_orders[%d].mch_id is required", i)
		}
		if strings.TrimSpace(sub.Description) == "" {
			return fmt.Errorf("pay: sub_orders[%d].description is required", i)
		}
		if strings.TrimSpace(sub.OutTradeNo) == "" {
			return fmt.Errorf("pay: sub_orders[%d].out_trade_no is required", i)
		}
		if sub.Amount.Total <= 0 {
			return fmt.Errorf("pay: sub_orders[%d].amount.total must be positive", i)
		}
	}
	switch r.Channel {
	case ChannelCombineJSAPI:
		if r.Payer == nil || strings.TrimSpace(r.Payer.OpenID) == "" {
			return fmt.Errorf("pay: payer openid is required for %s", r.Channel)
		}
	case ChannelCombineH5:
		if r.Scene == nil || strings.TrimSpace(r.Scene.Type) == "" {
			return fmt.Errorf("pay: h5 scene type is required for %s", r.Channel)
		}
		if _, err := payerIP(r.Scene.ClientIP); err != nil {
			return err
		}
	}
	if resolveAppID(r.Base, cfg) == "" {
		return fmt.Errorf("pay: app_id is required")
	}
	return nil
}

// payerIP returns the trimmed client IP; WeChat Pay H5 needs the payer's real
// address, so loopback and unspecified forms are refused.
func payerIP(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	ip := net.ParseIP(s)
	if ip == nil || ip.IsLoopback() || ip.IsUnspecified() {
		return "", fmt.Errorf("pay: h5 scene client_ip is required (real client IP, not loopback)")
	}
	return s, nil
}

// Prepay creates a prepay order and returns the data the client needs to start payment.
func (c *Client) Prepay(ctx context.Context, req PrepayRequest) (*PrepayResponse, error) {
	if err := req.Validate(c.cfg); err != nil {
		return nil, err
	}
	return c.gw.prepay(ctx, req, c.cfg)
}
