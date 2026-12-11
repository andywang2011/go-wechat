package common

import (
	"errors"
	"strings"
	"testing"
)

func TestDecodeResponse(t *testing.T) {
	type out struct {
		OpenID string `json:"openid"`
	}
	t.Run("zero errcode decodes", func(t *testing.T) {
		var o out
		if err := DecodeResponse([]byte(`{"errcode":0,"openid":"o"}`), &o); err != nil || o.OpenID != "o" {
			t.Fatalf("o=%+v err=%v", o, err)
		}
	})
	t.Run("missing errcode decodes", func(t *testing.T) {
		var o out
		if err := DecodeResponse([]byte(`{"openid":"o"}`), &o); err != nil || o.OpenID != "o" {
			t.Fatalf("o=%+v err=%v", o, err)
		}
	})
	t.Run("non-zero errcode returns APIError and leaves result empty", func(t *testing.T) {
		var o out
		err := DecodeResponse([]byte(`{"errcode":40029,"errmsg":"invalid code","openid":"victim"}`), &o)
		var ae *APIError
		if !errors.As(err, &ae) || ae.Errcode != 40029 || ae.Errmsg != "invalid code" {
			t.Fatalf("err = %v", err)
		}
		if !strings.Contains(err.Error(), "40029") {
			t.Errorf("message lacks code: %v", err)
		}
		if o.OpenID != "" {
			t.Errorf("result populated on failure: %+v", o)
		}
	})
	t.Run("invalid json", func(t *testing.T) {
		var o out
		if err := DecodeResponse([]byte(`{`), &o); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("result type mismatch", func(t *testing.T) {
		var o out
		if err := DecodeResponse([]byte(`{"openid":1}`), &o); err == nil {
			t.Fatal("expected error")
		}
	})
}
