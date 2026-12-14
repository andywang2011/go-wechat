package pay

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

type combinePrepayBody struct {
	CombineAppid      string            `json:"combine_appid"`
	CombineMchid      string            `json:"combine_mchid"`
	CombineOutTradeNo string            `json:"combine_out_trade_no"`
	NotifyURL         string            `json:"notify_url"`
	TimeExpire        string            `json:"time_expire,omitempty"`
	SubOrders         []combineSubOrder `json:"sub_orders"`
	CombinePayerInfo  *combinePayerInfo `json:"combine_payer_info,omitempty"`
	SceneInfo         *combineSceneInfo `json:"scene_info,omitempty"`
}

type combineSubOrder struct {
	Mchid       string        `json:"mchid"`
	Attach      string        `json:"attach,omitempty"`
	Description string        `json:"description"`
	OutTradeNo  string        `json:"out_trade_no"`
	Amount      combineAmount `json:"amount"`
}

type combineAmount struct {
	Total    int64  `json:"total"`
	Currency string `json:"currency,omitempty"`
}

type combinePayerInfo struct {
	OpenID string `json:"openid"`
}

type combineSceneInfo struct {
	PayerClientIP string         `json:"payer_client_ip,omitempty"`
	H5Info        *combineH5Info `json:"h5_info,omitempty"`
}

type combineH5Info struct {
	Type        string `json:"type"`
	AppName     string `json:"app_name,omitempty"`
	AppURL      string `json:"app_url,omitempty"`
	BundleID    string `json:"bundle_id,omitempty"`
	PackageName string `json:"package_name,omitempty"`
}

type combinePrepayResp struct {
	PrepayID string `json:"prepay_id"`
	CodeURL  string `json:"code_url"`
	H5URL    string `json:"h5_url"`
}

func buildCombineBody(req PrepayReq, cfg Config) (combinePrepayBody, error) {
	appid := resolveAppID(req.Base, cfg)
	if appid == "" {
		return combinePrepayBody{}, fmt.Errorf("pay: app_id is required")
	}
	if req.Combine == nil {
		return combinePrepayBody{}, fmt.Errorf("pay: combine info is required")
	}
	body := combinePrepayBody{
		CombineAppid:      appid,
		CombineMchid:      cfg.MchID,
		CombineOutTradeNo: req.Combine.CombineOutTradeNo,
		NotifyURL:         req.Base.NotifyURL,
		TimeExpire:        req.Base.TimeExpire,
	}
	for _, sub := range req.Combine.SubOrders {
		cur := sub.Amount.Currency
		if cur == "" {
			cur = "CNY"
		}
		body.SubOrders = append(body.SubOrders, combineSubOrder{
			Mchid:       sub.MchID,
			Attach:      sub.Attach,
			Description: sub.Description,
			OutTradeNo:  sub.OutTradeNo,
			Amount:      combineAmount{Total: sub.Amount.Total, Currency: cur},
		})
	}
	switch req.Channel {
	case ChannelCombineJSAPI:
		if req.Payer == nil || req.Payer.OpenID == "" {
			return combinePrepayBody{}, fmt.Errorf("pay: payer openid is required for combine jsapi")
		}
		body.CombinePayerInfo = &combinePayerInfo{OpenID: req.Payer.OpenID}
	case ChannelCombineH5:
		if req.Scene == nil || req.Scene.Type == "" {
			return combinePrepayBody{}, fmt.Errorf("pay: h5 scene is required for combine h5")
		}
		clientIP, err := payerIP(req.Scene.ClientIP)
		if err != nil {
			return combinePrepayBody{}, err
		}
		body.SceneInfo = &combineSceneInfo{
			PayerClientIP: clientIP,
			H5Info: &combineH5Info{
				Type:        req.Scene.Type,
				AppName:     req.Scene.AppName,
				AppURL:      req.Scene.AppURL,
				BundleID:    req.Scene.BundleID,
				PackageName: req.Scene.PackageName,
			},
		}
	}
	return body, nil
}

func (g *sdkGateway) prepayCombine(ctx context.Context, req PrepayReq, cfg Config) (*PrepayResp, error) {
	body, err := buildCombineBody(req, cfg)
	if err != nil {
		return nil, err
	}
	var resp combinePrepayResp
	if err := g.postJSON(ctx, http.MethodPost, req.Channel.APIPath(), body, &resp); err != nil {
		return nil, err
	}
	out := &PrepayResp{
		Channel:  req.Channel,
		PrepayID: resp.PrepayID,
		Combine: &CombinePrepayResult{
			PrepayID: resp.PrepayID,
			CodeURL:  resp.CodeURL,
			H5URL:    resp.H5URL,
		},
	}
	switch req.Channel {
	case ChannelCombineNative:
		out.Native = &NativeResult{CodeURL: resp.CodeURL}
	case ChannelCombineH5:
		out.H5 = &H5Result{H5URL: resp.H5URL}
	case ChannelCombineAPP:
		out.APP = &APPResult{PrepayID: resp.PrepayID}
	}
	return out, nil
}

func (r PrepayReq) validateCombine(cfg Config) error {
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
