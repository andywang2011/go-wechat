package login

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

func TestConfig_NeverPrintsSecret(t *testing.T) {
	cfg := Config{AppID: "wx1", Secret: "TOPSECRET"}
	var sb strings.Builder
	slog.New(slog.NewTextHandler(&sb, nil)).Info("cfg", "cfg", cfg)
	for _, out := range []string{fmt.Sprintf("%v", cfg), fmt.Sprintf("%+v", cfg), fmt.Sprintf("%#v", cfg), sb.String()} {
		if strings.Contains(out, "TOPSECRET") {
			t.Fatalf("secret leaked: %s", out)
		}
	}
}

func TestClient_RejectsPlainHTTPHost(t *testing.T) {
	api := NewClientWithDoer(MapConfigProvider{"a": {Host: "http://api.weixin.qq.com", AppID: "x", Secret: "y"}}, nil)
	if _, err := api.Jscode2session(context.Background(), "a", "code"); err == nil {
		t.Fatal("expected host error")
	}
	if _, err := api.CheckSession(context.Background(), "a", "tok", CheckSessionReq{OpenID: "o", SessionKey: "k"}); err == nil {
		t.Fatal("expected host error")
	}
}

func TestJscode2session_ReturnsNilOnAPIError(t *testing.T) {
	d := doerFunc(`{"errcode":40029,"errmsg":"invalid code","openid":"leak","session_key":"leak"}`)
	api := NewClientWithDoer(MapConfigProvider{"a": {AppID: "x", Secret: "y"}}, d)
	resp, err := api.Jscode2session(context.Background(), "a", "code")
	if err == nil || resp != nil {
		t.Fatalf("resp=%v err=%v; want nil resp and error", resp, err)
	}
}

type bodyDoer string

func doerFunc(body string) bodyDoer { return bodyDoer(body) }

func (b bodyDoer) Do(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
}
