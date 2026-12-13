package common

import (
	"context"
	"net/http"
	"testing"
)

func TestFetchAccessToken_RejectsPlainHTTPHost(t *testing.T) {
	_, err := FetchAccessToken(context.Background(), AppCredential{Host: "http://api.weixin.qq.com", AppID: "a", Secret: "s"}, http.DefaultClient)
	if err == nil {
		t.Fatal("plain http host must be rejected before any request is sent")
	}
}
