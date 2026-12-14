package pay

import (
	"context"
	"fmt"
	"net/http"

	"github.com/andywang2011/go-wechat/common"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/consts"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/app"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/h5"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/jsapi"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/native"
	"github.com/wechatpay-apiv3/wechatpay-go/services/refunddomestic"
)

type paymentGateway interface {
	prepay(ctx context.Context, req PrepayReq, cfg Config) (*PrepayResp, error)
	queryOrder(ctx context.Context, req QueryOrderReq, cfg Config) (*QueryOrderResp, error)
	closeOrder(ctx context.Context, req CloseOrderReq, cfg Config) error
	refund(ctx context.Context, req RefundReq, cfg Config) (*RefundResp, error)
	queryRefund(ctx context.Context, req QueryRefundReq, cfg Config) (*RefundResp, error)
}

type sdkServices struct {
	jsapi  *jsapi.JsapiApiService
	native *native.NativeApiService
	h5     *h5.H5ApiService
	app    *app.AppApiService
	refund *refunddomestic.RefundsApiService
	http   *core.Client
}

func newSDKServices(client *core.Client) sdkServices {
	return sdkServices{
		jsapi:  &jsapi.JsapiApiService{Client: client},
		native: &native.NativeApiService{Client: client},
		h5:     &h5.H5ApiService{Client: client},
		app:    &app.AppApiService{Client: client},
		refund: &refunddomestic.RefundsApiService{Client: client},
		http:   client,
	}
}

type sdkGateway struct {
	svc sdkServices
}

func newSDKGateway(client *core.Client) *sdkGateway {
	return &sdkGateway{svc: newSDKServices(client)}
}

func (g *sdkGateway) postJSON(ctx context.Context, method, path string, body, resp interface{}) error {
	result, err := g.svc.http.Request(ctx, method, consts.WechatPayAPIServer+path, nil, nil, body, "application/json")
	if err != nil {
		return err
	}
	if result.Response == nil {
		return fmt.Errorf("pay: empty response for %s", path)
	}
	defer result.Response.Body.Close()
	if result.Response.StatusCode < 200 || result.Response.StatusCode >= 300 {
		return fmt.Errorf("pay: %s returned status %d", path, result.Response.StatusCode)
	}
	if resp != nil {
		result.Response.Body = common.LimitBody(result.Response.Body, common.MaxResponseBytes)
		if err := core.UnMarshalResponse(result.Response, resp); err != nil {
			return fmt.Errorf("pay: decode response: %w", err)
		}
	}
	return nil
}

func (g *sdkGateway) getJSON(ctx context.Context, path string, resp interface{}) error {
	result, err := g.svc.http.Request(ctx, http.MethodGet, consts.WechatPayAPIServer+path, nil, nil, nil, "")
	if err != nil {
		return err
	}
	defer result.Response.Body.Close()
	if result.Response.StatusCode < 200 || result.Response.StatusCode >= 300 {
		return fmt.Errorf("pay: GET %s status %d", path, result.Response.StatusCode)
	}
	result.Response.Body = common.LimitBody(result.Response.Body, common.MaxResponseBytes)
	return core.UnMarshalResponse(result.Response, resp)
}
