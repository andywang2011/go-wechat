package pay

import (
	"context"
	"net/http"
)

// API is the unified WeChat Pay API v3 client surface.
type API interface {
	Prepay(ctx context.Context, req PrepayReq) (*PrepayResp, error)
	QueryOrder(ctx context.Context, req QueryOrderReq) (*QueryOrderResp, error)
	CloseOrder(ctx context.Context, req CloseOrderReq) error
	Refund(ctx context.Context, req RefundReq) (*RefundResp, error)
	QueryRefund(ctx context.Context, req QueryRefundReq) (*RefundResp, error)
	ParseNotify(ctx context.Context, r *http.Request, dst any) (*NotifySummary, error)
}
