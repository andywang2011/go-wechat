package common

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newReq(t *testing.T, ctx context.Context, url, body string) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func TestRetry_ErrcodeMinusOneThenOK(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if string(b) != "payload" {
			t.Errorf("attempt body = %q", b)
		}
		if atomic.AddInt32(&n, 1) == 1 {
			_, _ = w.Write([]byte(`{"errcode":-1,"errmsg":"system busy"}`))
			return
		}
		_, _ = w.Write([]byte(`{"errcode":0}`))
	}))
	defer srv.Close()

	d := NewHTTPClient(time.Second, WithRetry(2))
	resp, err := d.Do(newReq(t, context.Background(), srv.URL, "payload"))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if string(b) != `{"errcode":0}` || n != 2 {
		t.Fatalf("body=%s attempts=%d", b, n)
	}
}

func TestRetry_Disabled_And_Exhausted(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&n, 1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	resp, err := NewHTTPClient(time.Second).Do(newReq(t, context.Background(), srv.URL, "x"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if n != 1 {
		t.Fatalf("default must not retry, attempts=%d", n)
	}

	n = 0
	resp, err = NewHTTPClient(time.Second, WithRetry(2)).Do(newReq(t, context.Background(), srv.URL, "x"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 503 || n != 3 {
		t.Fatalf("status=%d attempts=%d, want 503 after 3", resp.StatusCode, n)
	}
}

func TestRetry_NoRetryOnBusinessError_And_ContextCancel(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&n, 1)
		_, _ = w.Write([]byte(`{"errcode":40001,"errmsg":"bad"}`))
	}))
	defer srv.Close()
	resp, err := NewHTTPClient(time.Second, WithRetry(3)).Do(newReq(t, context.Background(), srv.URL, "x"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if n != 1 {
		t.Fatalf("business errors must not retry, attempts=%d", n)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewHTTPClient(time.Second, WithRetry(3)).Do(newReq(t, ctx, srv.URL, "x")); err == nil {
		t.Fatal("cancelled context must fail")
	}
}

func TestWithTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()
	if _, err := NewHTTPClient(5*time.Second, WithTimeout(50*time.Millisecond)).Do(newReq(t, context.Background(), srv.URL, "x")); err == nil {
		t.Fatal("expected timeout")
	}
}
