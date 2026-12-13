package qrcode

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/andywang2011/go-wechat/common"
)

type respDoer struct{ ct, body string }

func (d respDoer) Do(*http.Request) (*http.Response, error) {
	h := http.Header{}
	h.Set("Content-Type", d.ct)
	return &http.Response{StatusCode: 200, Header: h, Body: io.NopCloser(strings.NewReader(d.body))}, nil
}

func TestQrcode_ErrcodeIsAPIError(t *testing.T) {
	api := NewClientWithDoer(MapConfigProvider{"a": {AppID: "x"}}, respDoer{"application/json", `{"errcode":40001,"errmsg":"bad"}`})
	var ae *common.APIError
	if _, err := api.GenShortLink(context.Background(), "a", "tok", GenShortLinkReq{PageURL: "p"}); !errors.As(err, &ae) || ae.Errcode != 40001 {
		t.Fatalf("GenShortLink err=%v", err)
	}
	if _, err := api.GetWxaCode(context.Background(), "a", "tok", GetWxaCodeReq{Path: "p"}); !errors.As(err, &ae) {
		t.Fatalf("GetWxaCode err=%v", err)
	}
}

func TestGetWxaCode_JSONWithoutErrcodeIsNotAnImage(t *testing.T) {
	api := NewClientWithDoer(MapConfigProvider{"a": {AppID: "x"}}, respDoer{"application/json", `{}`})
	img, err := api.GetWxaCode(context.Background(), "a", "tok", GetWxaCodeReq{Path: "p"})
	if err == nil || img != nil {
		t.Fatalf("img=%v err=%v; a JSON body must never be returned as nil,nil", img, err)
	}
}
