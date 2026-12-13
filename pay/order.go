package pay

import (
	"context"
	"fmt"
	"strings"
)

func (r QueryOrderRequest) validate() error {
	if strings.TrimSpace(r.OutTradeNo) == "" {
		return fmt.Errorf("pay: out_trade_no is required")
	}
	return nil
}

func (r CloseOrderRequest) validate() error {
	if strings.TrimSpace(r.OutTradeNo) == "" {
		return fmt.Errorf("pay: out_trade_no is required")
	}
	return nil
}

// QueryOrder queries an order.
func (c *Client) QueryOrder(ctx context.Context, req QueryOrderRequest) (*Transaction, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	return c.gw.queryOrder(ctx, req, c.cfg)
}

// CloseOrder closes an unpaid order.
func (c *Client) CloseOrder(ctx context.Context, req CloseOrderRequest) error {
	if err := req.validate(); err != nil {
		return err
	}
	return c.gw.closeOrder(ctx, req, c.cfg)
}
