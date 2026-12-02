package user

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetUserPhoneNumber_BusinessErrcodeIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"errcode":40029,"errmsg":"invalid code","phone_info":{"phoneNumber":"13800138000","purePhoneNumber":"13800138000","countryCode":"86"}}`))
	}))
	defer srv.Close()
	api := NewClient(MapConfigProvider{"app1": {Host: srv.URL, AppID: "wx", Secret: "s"}})

	resp, err := api.GetUserPhoneNumber(context.Background(), "app1", testAccessToken, "code")
	if err == nil {
		t.Fatalf("expected error for errcode 40029, got nil (resp=%+v)", resp)
	}
	if !strings.Contains(err.Error(), "40029") {
		t.Errorf("error should carry the errcode: %v", err)
	}
	if resp != nil && resp.PhoneInfo.PhoneNumber != "" {
		t.Errorf("phone number leaked on failure: %+v", resp)
	}
}

func TestGetUserPhoneNumber_ZeroErrcodeStillSucceeds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok","phone_info":{"purePhoneNumber":"13800138000"}}`))
	}))
	defer srv.Close()
	api := NewClient(MapConfigProvider{"app1": {Host: srv.URL, AppID: "wx", Secret: "s"}})
	resp, err := api.GetUserPhoneNumber(context.Background(), "app1", testAccessToken, "code")
	if err != nil || resp.PhoneInfo.PurePhoneNumber != "13800138000" {
		t.Fatalf("resp=%+v err=%v", resp, err)
	}
}
