package subscribe

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/andywang2011/go-wechat/common"
)

type bodyDoer string

func (b bodyDoer) Do(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
}

func TestSendSubscript_ErrcodeIsAPIError(t *testing.T) {
	api := NewClientWithDoer(MapConfigProvider{"a": {AppID: "x", Secret: "y"}}, bodyDoer(`{"errcode":43101,"errmsg":"refused"}`))
	resp, err := api.SendSubscript(context.Background(), "a", "tok", &SendSubscriptReq{Touser: "o", TemplateID: "t"})
	var ae *common.APIError
	if !errors.As(err, &ae) || ae.Errcode != 43101 || resp != nil {
		t.Fatalf("resp=%v err=%v", resp, err)
	}
}

func TestConfig_NeverPrintsSecretOrWhitelist(t *testing.T) {
	cfg := Config{AppID: "wx1", Secret: "TOPSECRET", SubscribeWhitelist: []string{"openid-PII"}}
	for _, out := range []string{fmt.Sprintf("%v", cfg), fmt.Sprintf("%+v", cfg), fmt.Sprintf("%#v", cfg)} {
		if strings.Contains(out, "TOPSECRET") || strings.Contains(out, "openid-PII") {
			t.Fatalf("leaked: %s", out)
		}
	}
}

func TestSendSubscript_RejectsPlainHTTPHost(t *testing.T) {
	api := NewClientWithDoer(MapConfigProvider{"a": {Host: "http://evil.example", AppID: "x"}}, bodyDoer(`{}`))
	if _, err := api.SendSubscript(context.Background(), "a", "tok", &SendSubscriptReq{Touser: "o"}); err == nil {
		t.Fatal("expected host error")
	}
}
