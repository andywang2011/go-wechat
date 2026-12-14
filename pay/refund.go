package pay

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services/refunddomestic"
)

// RefundAmount is the refund amount block for Create refund.
type RefundAmount struct {
	// Total is the original order total in the smallest currency unit.
	Total int64
	// Refund is the refund amount in the smallest currency unit.
	Refund int64
	// Currency is the ISO 4217 code; defaults to CNY when empty.
	Currency string
}

// RefundReq creates a domestic refund.
type RefundReq struct {
	// OutTradeNo is the merchant-side order number being refunded.
	OutTradeNo string
	// OutRefundNo is the merchant-side unique refund number.
	OutRefundNo string
	// Reason is an optional refund reason shown to the payer.
	Reason string
	// NotifyURL receives refund result notifications.
	NotifyURL string
	// Amount is the refund amount block.
	Amount RefundAmount
}

// QueryRefundReq queries refund by out_refund_no.
type QueryRefundReq struct {
	// OutRefundNo is the merchant-side refund number.
	OutRefundNo string
}

// RefundResp is a domestic refund resource.
type RefundResp struct {
	// RefundID is the WeChat refund ID.
	RefundID string
	// OutRefundNo is the merchant-side refund number.
	OutRefundNo string
	// TransactionID is the original payment transaction ID.
	TransactionID string
	// OutTradeNo is the merchant-side order number.
	OutTradeNo string
	// Channel is the refund channel (ORIGINAL, BALANCE, etc.).
	Channel string
	// UserReceivedAccount is where the refund was credited.
	UserReceivedAccount string
	// SuccessTime is RFC3339 refund success time when completed.
	SuccessTime string
	// CreateTime is RFC3339 refund creation time.
	CreateTime string
	// Status is the refund status (SUCCESS, PROCESSING, etc.).
	Status string
	// Amount is the refund amount block.
	Amount *RefundAmount
}

func (r RefundReq) validate() error {
	if strings.TrimSpace(r.OutRefundNo) == "" {
		return fmt.Errorf("pay: out_refund_no is required")
	}
	if strings.TrimSpace(r.OutTradeNo) == "" {
		return fmt.Errorf("pay: out_trade_no is required")
	}
	if r.Amount.Refund <= 0 || r.Amount.Total <= 0 {
		return fmt.Errorf("pay: refund amount total and refund must be positive")
	}
	return nil
}

func (r QueryRefundReq) validate() error {
	if strings.TrimSpace(r.OutRefundNo) == "" {
		return fmt.Errorf("pay: out_refund_no is required")
	}
	return nil
}

// Refund requests a refund for a paid order.
func (c *Client) Refund(ctx context.Context, req RefundReq) (*RefundResp, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	return c.gw.refund(ctx, req, c.cfg)
}

// QueryRefund queries the status of a refund.
func (c *Client) QueryRefund(ctx context.Context, req QueryRefundReq) (*RefundResp, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	return c.gw.queryRefund(ctx, req, c.cfg)
}

func (g *sdkGateway) refund(ctx context.Context, req RefundReq, cfg Config) (*RefundResp, error) {
	resp, _, err := g.svc.refund.Create(ctx, toRefundCreate(req))
	if err != nil {
		return nil, err
	}
	return fromRefund(resp), nil
}

func (g *sdkGateway) queryRefund(ctx context.Context, req QueryRefundReq, cfg Config) (*RefundResp, error) {
	resp, _, err := g.svc.refund.QueryByOutRefundNo(ctx, refunddomestic.QueryByOutRefundNoRequest{
		OutRefundNo: core.String(req.OutRefundNo),
	})
	if err != nil {
		return nil, err
	}
	return fromRefund(resp), nil
}

func toRefundCreate(req RefundReq) refunddomestic.CreateRequest {
	cur := req.Amount.Currency
	if cur == "" {
		cur = "CNY"
	}
	out := refunddomestic.CreateRequest{
		OutRefundNo: core.String(req.OutRefundNo),
		Amount: &refunddomestic.AmountReq{
			Refund:   core.Int64(req.Amount.Refund),
			Total:    core.Int64(req.Amount.Total),
			Currency: core.String(cur),
		},
	}
	if req.OutTradeNo != "" {
		out.OutTradeNo = core.String(req.OutTradeNo)
	}
	if req.Reason != "" {
		out.Reason = core.String(req.Reason)
	}
	if req.NotifyURL != "" {
		out.NotifyUrl = core.String(req.NotifyURL)
	}
	return out
}

func fromRefund(r *refunddomestic.Refund) *RefundResp {
	if r == nil {
		return nil
	}
	out := &RefundResp{
		RefundID:            deref(r.RefundId),
		OutRefundNo:         deref(r.OutRefundNo),
		TransactionID:       deref(r.TransactionId),
		OutTradeNo:          deref(r.OutTradeNo),
		UserReceivedAccount: deref(r.UserReceivedAccount),
		Status:              refundStatusString(r.Status),
	}
	if r.SuccessTime != nil {
		out.SuccessTime = r.SuccessTime.Format(time.RFC3339)
	}
	if r.CreateTime != nil {
		out.CreateTime = r.CreateTime.Format(time.RFC3339)
	}
	if r.Amount != nil {
		out.Amount = &RefundAmount{
			Total:    derefInt(r.Amount.Total),
			Refund:   derefInt(r.Amount.Refund),
			Currency: deref(r.Amount.Currency),
		}
	}
	return out
}

func refundStatusString(s *refunddomestic.Status) string {
	if s == nil {
		return ""
	}
	return string(*s)
}
