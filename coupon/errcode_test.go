package coupon

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetCode_BusinessErrcodeIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"errcode":40001,"errmsg":"invalid credential","card_id":"c","openid":"victim"}`))
	}))
	defer srv.Close()
	api := NewClient(MapConfigProvider{"app1": {Host: srv.URL, AppID: "wx", Secret: "s"}})

	resp, err := api.GetCode(context.Background(), "app1", testAccessToken, &GetCodeReq{Code: "c"})
	if err == nil {
		t.Fatalf("expected error for errcode 40001, got nil (resp=%+v)", resp)
	}
	if !strings.Contains(err.Error(), "40001") {
		t.Errorf("error should carry the errcode: %v", err)
	}
	if resp != nil && resp.OpenID != "" {
		t.Errorf("openid leaked on failure: %+v", resp)
	}
}

func TestGetCode_ZeroErrcodeStillSucceeds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"errcode":0,"openid":"o1"}`))
	}))
	defer srv.Close()
	api := NewClient(MapConfigProvider{"app1": {Host: srv.URL, AppID: "wx", Secret: "s"}})
	resp, err := api.GetCode(context.Background(), "app1", testAccessToken, &GetCodeReq{Code: "c"})
	if err != nil || resp.OpenID != "o1" {
		t.Fatalf("resp=%+v err=%v", resp, err)
	}
}
