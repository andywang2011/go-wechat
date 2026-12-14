package pay

import (
	"context"
	"fmt"
	"net/http"
	neturl "net/url"
	"strings"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/jsapi"
)

// QueryOrderReq queries by merchant order number.
type QueryOrderReq struct {
	// OutTradeNo is the merchant-side order number.
	OutTradeNo string
	// Kind selects normal or combine order query API.
	Kind OrderKind
}

// CloseOrderReq closes an unpaid order.
type CloseOrderReq struct {
	// OutTradeNo is the merchant-side order number to close.
	OutTradeNo string
	// Kind selects normal or combine order close API.
	Kind OrderKind
}

// QueryOrderResp mirrors the paid order resource exposed to callers.
type QueryOrderResp struct {
	// AppID is the WeChat app ID.
	AppID string
	// MchID is the merchant ID.
	MchID string
	// OutTradeNo is the merchant-side order number.
	OutTradeNo string
	// TransactionID is the WeChat payment transaction ID.
	TransactionID string
	// TradeType is the trade type (JSAPI, NATIVE, etc.).
	TradeType string
	// TradeState is the order state (SUCCESS, NOTPAY, etc.).
	TradeState string
	// TradeStateDesc is a human-readable state description.
	TradeStateDesc string
	// Attach is merchant metadata from the order.
	Attach string
	// SuccessTime is RFC3339 payment success time.
	SuccessTime string
	// BankType is the payer's bank type when available.
	BankType string
	// Amount is the paid amount block.
	Amount *Amount
	// PayerOpenID is the payer's OpenID when available.
	PayerOpenID string
}

func (r QueryOrderReq) validate() error {
	if strings.TrimSpace(r.OutTradeNo) == "" {
		return fmt.Errorf("pay: out_trade_no is required")
	}
	return nil
}

func (r CloseOrderReq) validate() error {
	if strings.TrimSpace(r.OutTradeNo) == "" {
		return fmt.Errorf("pay: out_trade_no is required")
	}
	return nil
}

// QueryOrder queries an order.
func (c *Client) QueryOrder(ctx context.Context, req QueryOrderReq) (*QueryOrderResp, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	return c.gw.queryOrder(ctx, req, c.cfg)
}

// CloseOrder closes an unpaid order.
func (c *Client) CloseOrder(ctx context.Context, req CloseOrderReq) error {
	if err := req.validate(); err != nil {
		return err
	}
	return c.gw.closeOrder(ctx, req, c.cfg)
}

func (g *sdkGateway) queryOrder(ctx context.Context, req QueryOrderReq, cfg Config) (*QueryOrderResp, error) {
	if req.Kind == OrderKindCombine {
		return g.queryCombineOrder(ctx, req, cfg)
	}
	sdkReq := jsapi.QueryOrderByOutTradeNoRequest{
		OutTradeNo: core.String(req.OutTradeNo),
		Mchid:      core.String(cfg.MchID),
	}
	resp, _, err := g.svc.jsapi.QueryOrderByOutTradeNo(ctx, sdkReq)
	if err != nil {
		return nil, err
	}
	return fromTransaction(resp), nil
}

func (g *sdkGateway) queryCombineOrder(ctx context.Context, req QueryOrderReq, cfg Config) (*QueryOrderResp, error) {
	path := fmt.Sprintf("/v3/combine-transactions/out-trade-no/%s?mchid=%s",
		neturl.PathEscape(req.OutTradeNo), neturl.QueryEscape(cfg.MchID))
	var raw map[string]interface{}
	if err := g.getJSON(ctx, path, &raw); err != nil {
		return nil, err
	}
	return combineMapToTransaction(raw), nil
}

func combineMapToTransaction(m map[string]interface{}) *QueryOrderResp {
	if m == nil {
		return nil
	}
	out := &QueryOrderResp{}
	if v, ok := m["combine_out_trade_no"].(string); ok {
		out.OutTradeNo = v
	}
	if v, ok := m["combine_mchid"].(string); ok {
		out.MchID = v
	}
	if v, ok := m["combine_appid"].(string); ok {
		out.AppID = v
	}
	return out
}

func (g *sdkGateway) closeOrder(ctx context.Context, req CloseOrderReq, cfg Config) error {
	if req.Kind == OrderKindCombine {
		path := fmt.Sprintf("/v3/combine-transactions/out-trade-no/%s/close", neturl.PathEscape(req.OutTradeNo))
		body := map[string]string{"combine_mchid": cfg.MchID}
		return g.postJSON(ctx, http.MethodPost, path, body, nil)
	}
	_, err := g.svc.jsapi.CloseOrder(ctx, jsapi.CloseOrderRequest{
		OutTradeNo: core.String(req.OutTradeNo),
		Mchid:      core.String(cfg.MchID),
	})
	return err
}

func fromTransaction(t *payments.Transaction) *QueryOrderResp {
	if t == nil {
		return nil
	}
	out := &QueryOrderResp{
		AppID:          deref(t.Appid),
		MchID:          deref(t.Mchid),
		OutTradeNo:     deref(t.OutTradeNo),
		TransactionID:  deref(t.TransactionId),
		TradeType:      deref(t.TradeType),
		TradeState:     deref(t.TradeState),
		TradeStateDesc: deref(t.TradeStateDesc),
		Attach:         deref(t.Attach),
		SuccessTime:    deref(t.SuccessTime),
		BankType:       deref(t.BankType),
	}
	if t.Amount != nil && t.Amount.Total != nil {
		out.Amount = &Amount{Total: *t.Amount.Total, Currency: deref(t.Amount.Currency)}
	}
	if t.Payer != nil {
		out.PayerOpenID = deref(t.Payer.Openid)
	}
	return out
}
