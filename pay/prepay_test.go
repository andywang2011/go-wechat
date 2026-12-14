package pay

import (
	"context"
	"testing"
)

func basePrepay() PrepayBase {
	return PrepayBase{
		Description: "desc",
		OutTradeNo:  "ORDER123456",
		NotifyURL:   "https://example.com/notify",
		Amount:      Amount{Total: 100},
	}
}

func TestPrepayReq_Validate_JSAPI(t *testing.T) {
	cfg := validTestConfig(t)
	req := PrepayReq{
		Channel: ChannelJSAPI,
		Base:    basePrepay(),
		Payer:   &PayerInfo{OpenID: "openid"},
	}
	if err := req.Validate(cfg); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestPrepayReq_Validate_JSAPI_NoOpenID(t *testing.T) {
	cfg := validTestConfig(t)
	req := PrepayReq{Channel: ChannelJSAPI, Base: basePrepay()}
	if err := req.Validate(cfg); err == nil {
		t.Fatal("expected payer error")
	}
}

func TestPrepayReq_Validate_H5_NoScene(t *testing.T) {
	cfg := validTestConfig(t)
	req := PrepayReq{Channel: ChannelH5, Base: basePrepay()}
	if err := req.Validate(cfg); err == nil {
		t.Fatal("expected scene error")
	}
}

func TestPrepayReq_Validate_InvalidNotifyURL(t *testing.T) {
	cfg := validTestConfig(t)
	b := basePrepay()
	b.NotifyURL = "http://insecure.com/notify"
	req := PrepayReq{Channel: ChannelNative, Base: b}
	if err := req.Validate(cfg); err == nil {
		t.Fatal("expected https error")
	}
}

func TestPrepayReq_Validate_Combine(t *testing.T) {
	cfg := validTestConfig(t)
	req := PrepayReq{
		Channel: ChannelCombineJSAPI,
		Base:    basePrepay(),
		Payer:   &PayerInfo{OpenID: "openid"},
		Combine: &CombineInfo{
			CombineOutTradeNo: "COMBINE001",
			SubOrders: []SubOrder{{
				MchID: "sub_mch", Description: "sub", OutTradeNo: "SUB001", Amount: Amount{Total: 50},
			}},
		},
	}
	if err := req.Validate(cfg); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestPrepayReq_Validate_OutTradeNoLength(t *testing.T) {
	cfg := validTestConfig(t)
	b := basePrepay()
	b.OutTradeNo = "short"
	req := PrepayReq{Channel: ChannelAPP, Base: b}
	if err := req.Validate(cfg); err == nil {
		t.Fatal("expected length error")
	}
}

type mockGateway struct {
	lastChannel Channel
	prepayResp  *PrepayResp
	err         error
}

func (m *mockGateway) prepay(ctx context.Context, req PrepayReq, cfg Config) (*PrepayResp, error) {
	m.lastChannel = req.Channel
	if m.err != nil {
		return nil, m.err
	}
	if m.prepayResp != nil {
		return m.prepayResp, nil
	}
	return &PrepayResp{Channel: req.Channel, PrepayID: "prepay"}, nil
}

func (m *mockGateway) queryOrder(ctx context.Context, req QueryOrderReq, cfg Config) (*QueryOrderResp, error) {
	return &QueryOrderResp{OutTradeNo: req.OutTradeNo}, nil
}

func (m *mockGateway) closeOrder(ctx context.Context, req CloseOrderReq, cfg Config) error {
	return nil
}

func (m *mockGateway) refund(ctx context.Context, req RefundReq, cfg Config) (*RefundResp, error) {
	return &RefundResp{OutRefundNo: req.OutRefundNo}, nil
}

func (m *mockGateway) queryRefund(ctx context.Context, req QueryRefundReq, cfg Config) (*RefundResp, error) {
	return &RefundResp{OutRefundNo: req.OutRefundNo}, nil
}

func TestClient_Prepay_Dispatch(t *testing.T) {
	cfg := validTestConfig(t)
	mg := &mockGateway{}
	api := NewClientWithGateway(cfg, mg, nil)

	_, err := api.Prepay(context.Background(), PrepayReq{
		Channel: ChannelNative,
		Base:    basePrepay(),
	})
	if err != nil {
		t.Fatalf("Prepay: %v", err)
	}
	if mg.lastChannel != ChannelNative {
		t.Errorf("channel = %q, want native", mg.lastChannel)
	}
}

func TestClient_QueryOrder(t *testing.T) {
	cfg := validTestConfig(t)
	api := NewClientWithGateway(cfg, &mockGateway{}, nil)
	tx, err := api.QueryOrder(context.Background(), QueryOrderReq{OutTradeNo: "ORDER123456"})
	if err != nil {
		t.Fatalf("QueryOrder: %v", err)
	}
	if tx.OutTradeNo != "ORDER123456" {
		t.Errorf("OutTradeNo = %q", tx.OutTradeNo)
	}
}

func TestClient_Refund(t *testing.T) {
	cfg := validTestConfig(t)
	api := NewClientWithGateway(cfg, &mockGateway{}, nil)
	res, err := api.Refund(context.Background(), RefundReq{
		OutTradeNo:  "ORDER123456",
		OutRefundNo: "REFUND001",
		Amount:      RefundAmount{Total: 100, Refund: 100},
	})
	if err != nil {
		t.Fatalf("Refund: %v", err)
	}
	if res.OutRefundNo != "REFUND001" {
		t.Errorf("OutRefundNo = %q", res.OutRefundNo)
	}
}
