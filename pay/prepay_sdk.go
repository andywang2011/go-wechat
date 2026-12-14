package pay

import (
	"context"
	"fmt"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/app"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/h5"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/jsapi"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/native"
)

func (g *sdkGateway) prepay(ctx context.Context, req PrepayReq, cfg Config) (*PrepayResp, error) {
	switch req.Channel {
	case ChannelJSAPI:
		return g.prepayJSAPI(ctx, req, cfg)
	case ChannelNative:
		return g.prepayNative(ctx, req, cfg)
	case ChannelH5:
		return g.prepayH5(ctx, req, cfg)
	case ChannelAPP:
		return g.prepayAPP(ctx, req, cfg)
	case ChannelCombineJSAPI, ChannelCombineNative, ChannelCombineH5, ChannelCombineAPP:
		return g.prepayCombine(ctx, req, cfg)
	default:
		return nil, fmt.Errorf("pay: unsupported channel %q", req.Channel)
	}
}

func (g *sdkGateway) prepayJSAPI(ctx context.Context, req PrepayReq, cfg Config) (*PrepayResp, error) {
	sdkReq, err := buildJSAPIPrepay(req, cfg)
	if err != nil {
		return nil, err
	}
	resp, _, err := g.svc.jsapi.PrepayWithRequestPayment(ctx, sdkReq)
	if err != nil {
		return nil, err
	}
	return &PrepayResp{
		Channel:  ChannelJSAPI,
		PrepayID: deref(resp.PrepayId),
		JSAPI:    fromJSAPIInvoke(resp),
	}, nil
}

func (g *sdkGateway) prepayNative(ctx context.Context, req PrepayReq, cfg Config) (*PrepayResp, error) {
	sdkReq, err := buildNativePrepay(req, cfg)
	if err != nil {
		return nil, err
	}
	resp, _, err := g.svc.native.Prepay(ctx, sdkReq)
	if err != nil {
		return nil, err
	}
	return &PrepayResp{
		Channel: ChannelNative,
		Native:  &NativeResult{CodeURL: deref(resp.CodeUrl)},
	}, nil
}

func (g *sdkGateway) prepayH5(ctx context.Context, req PrepayReq, cfg Config) (*PrepayResp, error) {
	sdkReq, err := buildH5Prepay(req, cfg)
	if err != nil {
		return nil, err
	}
	resp, _, err := g.svc.h5.Prepay(ctx, sdkReq)
	if err != nil {
		return nil, err
	}
	return &PrepayResp{
		Channel: ChannelH5,
		H5:      &H5Result{H5URL: deref(resp.H5Url)},
	}, nil
}

func (g *sdkGateway) prepayAPP(ctx context.Context, req PrepayReq, cfg Config) (*PrepayResp, error) {
	sdkReq, err := buildAPPPrepay(req, cfg)
	if err != nil {
		return nil, err
	}
	resp, _, err := g.svc.app.Prepay(ctx, sdkReq)
	if err != nil {
		return nil, err
	}
	pid := deref(resp.PrepayId)
	return &PrepayResp{
		Channel:  ChannelAPP,
		PrepayID: pid,
		APP:      &APPResult{PrepayID: pid},
	}, nil
}

func toJSAPIAmount(a Amount) *jsapi.Amount {
	total, cur := toSDKAmount(a)
	return &jsapi.Amount{Total: &total, Currency: cur}
}

func toNativeAmount(a Amount) *native.Amount {
	total, cur := toSDKAmount(a)
	return &native.Amount{Total: &total, Currency: cur}
}

func toH5Amount(a Amount) *h5.Amount {
	total, cur := toSDKAmount(a)
	return &h5.Amount{Total: &total, Currency: cur}
}

func toAPPAmount(a Amount) *app.Amount {
	total, cur := toSDKAmount(a)
	return &app.Amount{Total: &total, Currency: cur}
}

func buildJSAPIPrepay(req PrepayReq, cfg Config) (jsapi.PrepayRequest, error) {
	appid := resolveAppID(req.Base, cfg)
	if appid == "" {
		return jsapi.PrepayRequest{}, fmt.Errorf("pay: app_id is required")
	}
	expire, err := parseTimeExpire(req.Base.TimeExpire)
	if err != nil {
		return jsapi.PrepayRequest{}, err
	}
	out := jsapi.PrepayRequest{
		Appid:       core.String(appid),
		Mchid:       core.String(cfg.MchID),
		Description: core.String(req.Base.Description),
		OutTradeNo:  core.String(req.Base.OutTradeNo),
		NotifyUrl:   core.String(req.Base.NotifyURL),
		Amount:      toJSAPIAmount(req.Base.Amount),
	}
	if expire != nil {
		out.TimeExpire = expire
	}
	if req.Base.Attach != "" {
		out.Attach = core.String(req.Base.Attach)
	}
	if req.Base.GoodsTag != "" {
		out.GoodsTag = core.String(req.Base.GoodsTag)
	}
	if req.Payer != nil && req.Payer.OpenID != "" {
		out.Payer = &jsapi.Payer{Openid: core.String(req.Payer.OpenID)}
	}
	return out, nil
}

func buildNativePrepay(req PrepayReq, cfg Config) (native.PrepayRequest, error) {
	appid := resolveAppID(req.Base, cfg)
	if appid == "" {
		return native.PrepayRequest{}, fmt.Errorf("pay: app_id is required")
	}
	expire, err := parseTimeExpire(req.Base.TimeExpire)
	if err != nil {
		return native.PrepayRequest{}, err
	}
	out := native.PrepayRequest{
		Appid:       core.String(appid),
		Mchid:       core.String(cfg.MchID),
		Description: core.String(req.Base.Description),
		OutTradeNo:  core.String(req.Base.OutTradeNo),
		NotifyUrl:   core.String(req.Base.NotifyURL),
		Amount:      toNativeAmount(req.Base.Amount),
	}
	if expire != nil {
		out.TimeExpire = expire
	}
	if req.Base.Attach != "" {
		out.Attach = core.String(req.Base.Attach)
	}
	if req.Base.GoodsTag != "" {
		out.GoodsTag = core.String(req.Base.GoodsTag)
	}
	return out, nil
}

func buildH5Prepay(req PrepayReq, cfg Config) (h5.PrepayRequest, error) {
	appid := resolveAppID(req.Base, cfg)
	if appid == "" {
		return h5.PrepayRequest{}, fmt.Errorf("pay: app_id is required")
	}
	expire, err := parseTimeExpire(req.Base.TimeExpire)
	if err != nil {
		return h5.PrepayRequest{}, err
	}
	out := h5.PrepayRequest{
		Appid:       core.String(appid),
		Mchid:       core.String(cfg.MchID),
		Description: core.String(req.Base.Description),
		OutTradeNo:  core.String(req.Base.OutTradeNo),
		NotifyUrl:   core.String(req.Base.NotifyURL),
		Amount:      toH5Amount(req.Base.Amount),
	}
	if expire != nil {
		out.TimeExpire = expire
	}
	if req.Base.Attach != "" {
		out.Attach = core.String(req.Base.Attach)
	}
	if req.Base.GoodsTag != "" {
		out.GoodsTag = core.String(req.Base.GoodsTag)
	}
	if req.Scene != nil {
		clientIP, err := payerIP(req.Scene.ClientIP)
		if err != nil {
			return h5.PrepayRequest{}, err
		}
		out.SceneInfo = &h5.SceneInfo{
			PayerClientIp: core.String(clientIP),
			H5Info: &h5.H5Info{
				Type: core.String(req.Scene.Type),
			},
		}
		if req.Scene.AppName != "" {
			out.SceneInfo.H5Info.AppName = core.String(req.Scene.AppName)
		}
		if req.Scene.AppURL != "" {
			out.SceneInfo.H5Info.AppUrl = core.String(req.Scene.AppURL)
		}
		if req.Scene.BundleID != "" {
			out.SceneInfo.H5Info.BundleId = core.String(req.Scene.BundleID)
		}
		if req.Scene.PackageName != "" {
			out.SceneInfo.H5Info.PackageName = core.String(req.Scene.PackageName)
		}
	}
	return out, nil
}

func buildAPPPrepay(req PrepayReq, cfg Config) (app.PrepayRequest, error) {
	appid := resolveAppID(req.Base, cfg)
	if appid == "" {
		return app.PrepayRequest{}, fmt.Errorf("pay: app_id is required")
	}
	expire, err := parseTimeExpire(req.Base.TimeExpire)
	if err != nil {
		return app.PrepayRequest{}, err
	}
	out := app.PrepayRequest{
		Appid:       core.String(appid),
		Mchid:       core.String(cfg.MchID),
		Description: core.String(req.Base.Description),
		OutTradeNo:  core.String(req.Base.OutTradeNo),
		NotifyUrl:   core.String(req.Base.NotifyURL),
		Amount:      toAPPAmount(req.Base.Amount),
	}
	if expire != nil {
		out.TimeExpire = expire
	}
	if req.Base.Attach != "" {
		out.Attach = core.String(req.Base.Attach)
	}
	if req.Base.GoodsTag != "" {
		out.GoodsTag = core.String(req.Base.GoodsTag)
	}
	return out, nil
}

func fromJSAPIInvoke(r *jsapi.PrepayWithRequestPaymentResponse) *JSAPIInvokeParams {
	if r == nil {
		return nil
	}
	return &JSAPIInvokeParams{
		AppID:     deref(r.Appid),
		TimeStamp: deref(r.TimeStamp),
		NonceStr:  deref(r.NonceStr),
		Package:   deref(r.Package),
		SignType:  deref(r.SignType),
		PaySign:   deref(r.PaySign),
	}
}
