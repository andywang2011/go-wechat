package pay

import (
	"context"
	"fmt"
	"strings"
)

// QueryOrderRequest queries by merchant order number.
type QueryOrderRequest struct {
	// OutTradeNo is the merchant-side order number.
	OutTradeNo string
	// Kind selects normal or combine order query API.
	Kind OrderKind
}

// CloseOrderRequest closes an unpaid order.
type CloseOrderRequest struct {
	// OutTradeNo is the merchant-side order number to close.
	OutTradeNo string
	// Kind selects normal or combine order close API.
	Kind OrderKind
}

// Transaction mirrors the paid order resource exposed to callers.
type Transaction struct {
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
