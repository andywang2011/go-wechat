package login

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func errcodeServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	return s
}

// A non-zero errcode with credential-looking fields must be an error and must
// not hand the fields to the caller.
func TestJscode2session_BusinessErrcodeIsError(t *testing.T) {
	srv := errcodeServer(t, `{"errcode":40029,"errmsg":"invalid code","openid":"victim","session_key":"sek","unionid":"u"}`)
	api := NewClient(MapConfigProvider{"app1": {Host: srv.URL, AppID: "wx", Secret: "s"}})

	resp, err := api.Jscode2session(context.Background(), "app1", "code")
	if err == nil {
		t.Fatalf("expected error for errcode 40029, got nil (resp=%+v)", resp)
	}
	if !strings.Contains(err.Error(), "40029") {
		t.Errorf("error should carry the errcode: %v", err)
	}
	if resp != nil && (resp.Openid != "" || resp.SessionKey != "" || resp.Unionid != "") {
		t.Errorf("credential fields leaked on failure: %+v", resp)
	}
}

func TestSession_BusinessErrcodeIsError(t *testing.T) {
	srv := errcodeServer(t, `{"errcode":40001,"errmsg":"invalid credential","openid":"victim","session_key":"sek"}`)
	api := NewClient(MapConfigProvider{"app1": {Host: srv.URL, AppID: "wx", Secret: "s"}})
	ctx := context.Background()

	if _, err := api.CheckSession(ctx, "app1", testAccessToken, CheckSessionReq{OpenID: "o", SessionKey: "k"}); err == nil {
		t.Error("CheckSession: expected error for errcode 40001")
	}
	resp, err := api.ResetSession(ctx, "app1", testAccessToken, ResetSessionReq{OpenID: "o", SessionKey: "k"})
	if err == nil {
		t.Fatal("ResetSession: expected error for errcode 40001")
	}
	if resp != nil && (resp.Openid != "" || resp.SessionKey != "") {
		t.Errorf("credential fields leaked on failure: %+v", resp)
	}
}

func TestJscode2session_ZeroErrcodeStillSucceeds(t *testing.T) {
	srv := errcodeServer(t, `{"errcode":0,"openid":"o1","session_key":"k1"}`)
	api := NewClient(MapConfigProvider{"app1": {Host: srv.URL, AppID: "wx", Secret: "s"}})
	resp, err := api.Jscode2session(context.Background(), "app1", "code")
	if err != nil || resp.Openid != "o1" || resp.SessionKey != "k1" {
		t.Fatalf("resp=%+v err=%v", resp, err)
	}
}
