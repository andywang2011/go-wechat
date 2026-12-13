package pay

import (
	"context"
	"fmt"
	"strings"
)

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
