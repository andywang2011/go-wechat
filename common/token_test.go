package common

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchAccessToken_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != AccessTokenPath {
			t.Errorf("path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(AccessTokenResult{
			RespErr:     RespErr{Errcode: 0},
			AccessToken: "mock_token_123",
			ExpiresIn:   7200,
		})
	}))
	defer server.Close()

	result, err := FetchAccessToken(context.Background(), AppCredential{
		Host: server.URL, AppID: "wx", Secret: "secret",
	}, server.Client())
	if err != nil {
		t.Fatalf("FetchAccessToken: %v", err)
	}
	if result.AccessToken != "mock_token_123" {
		t.Errorf("token: %s", result.AccessToken)
	}
}

func TestFetchAccessToken_NilClient(t *testing.T) {
	_, err := FetchAccessToken(context.Background(), AppCredential{AppID: "wx", Secret: "s"}, nil)
	if err == nil {
		t.Fatal("expected error for nil client")
	}
}

func TestFetchAccessToken_Errcode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(AccessTokenResult{
			RespErr: RespErr{Errcode: 40013, Errmsg: "invalid appid"},
		})
	}))
	defer server.Close()

	_, err := FetchAccessToken(context.Background(), AppCredential{
		Host: server.URL, AppID: "wx", Secret: "secret",
	}, server.Client())
	if err == nil {
		t.Fatal("expected error when errcode != 0")
	}
}

func TestFetchAccessToken_EmptyToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(AccessTokenResult{
			RespErr:     RespErr{Errcode: 0},
			AccessToken: "",
			ExpiresIn:   7200,
		})
	}))
	defer server.Close()

	_, err := FetchAccessToken(context.Background(), AppCredential{
		Host: server.URL, AppID: "wx", Secret: "secret",
	}, server.Client())
	if err == nil {
		t.Fatal("expected error when access_token empty")
	}
}

func TestCacheTTL(t *testing.T) {
	if CacheTTL(7200) != 7080 {
		t.Errorf("CacheTTL(7200) = %d", CacheTTL(7200))
	}
	for _, in := range []int{1, 60, 120, 240, 241, 7200} {
		if got := CacheTTL(in); got < 1 || got >= in && in > 1 {
			t.Errorf("CacheTTL(%d) = %d, must be < lifetime", in, got)
		}
	}
	if CacheTTL(60) != 30 || CacheTTL(0) != 300 {
		t.Errorf("CacheTTL(60)=%d CacheTTL(0)=%d", CacheTTL(60), CacheTTL(0))
	}
	if CacheTTL(100000) != 86400 {
		t.Errorf("CacheTTL(100000) = %d", CacheTTL(100000))
	}
}

func TestAppCredential_HostOrDefault(t *testing.T) {
	if (AppCredential{}).HostOrDefault() != DefaultAPIHost {
		t.Error("expected default host")
	}
	if (AppCredential{Host: "https://custom"}).HostOrDefault() != "https://custom" {
		t.Error("expected custom host")
	}
}

func TestFetchAccessToken_EncodesSecret(t *testing.T) {
	var gotSecret, gotAppID string
	var gotKeys []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		gotSecret = q.Get("secret")
		gotAppID = q.Get("appid")
		for k := range q {
			gotKeys = append(gotKeys, k)
		}
		_ = json.NewEncoder(w).Encode(AccessTokenResult{AccessToken: "tok", ExpiresIn: 7200})
	}))
	defer server.Close()

	_, err := FetchAccessToken(context.Background(), AppCredential{
		Host: server.URL, AppID: "wx id", Secret: "a&inject=1",
	}, server.Client())
	if err != nil {
		t.Fatalf("FetchAccessToken: %v", err)
	}
	if gotSecret != "a&inject=1" {
		t.Errorf("secret = %q, want %q", gotSecret, "a&inject=1")
	}
	if gotAppID != "wx id" {
		t.Errorf("appid = %q, want %q", gotAppID, "wx id")
	}
	for _, k := range gotKeys {
		if k == "inject" {
			t.Errorf("secret leaked into an extra query parameter %q", k)
		}
	}
}

func TestFetchAccessToken_TransportErrorOmitsURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	client := server.Client()
	host := server.URL
	server.Close() // connection refused -> *url.Error carrying the full URL

	_, err := FetchAccessToken(context.Background(), AppCredential{
		Host: host, AppID: "wxappid", Secret: "topsecret",
	}, client)
	if err == nil {
		t.Fatal("expected transport error")
	}
	for _, leak := range []string{"topsecret", "secret=", "wxappid"} {
		if strings.Contains(err.Error(), leak) {
			t.Errorf("error leaks %q: %v", leak, err)
		}
	}
}
