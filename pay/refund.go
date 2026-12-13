package pay

import (
	"context"
	"fmt"
	"strings"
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

// RefundRequest creates a domestic refund.
type RefundRequest struct {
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

// QueryRefundRequest queries refund by out_refund_no.
type QueryRefundRequest struct {
	// OutRefundNo is the merchant-side refund number.
	OutRefundNo string
}

// RefundResult is a domestic refund resource.
type RefundResult struct {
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

func (r RefundRequest) validate() error {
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

func (r QueryRefundRequest) validate() error {
	if strings.TrimSpace(r.OutRefundNo) == "" {
		return fmt.Errorf("pay: out_refund_no is required")
	}
	return nil
}

// Refund requests a refund for a paid order.
func (c *Client) Refund(ctx context.Context, req RefundRequest) (*RefundResult, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	return c.gw.refund(ctx, req, c.cfg)
}

// QueryRefund queries the status of a refund.
func (c *Client) QueryRefund(ctx context.Context, req QueryRefundRequest) (*RefundResult, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	return c.gw.queryRefund(ctx, req, c.cfg)
}
