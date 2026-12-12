package pay

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
)

// rejectingVerifier fails every signature so the SDK path is exercised without
// real certificates.
type rejectingVerifier struct{}

func (rejectingVerifier) Verify(context.Context, string, string, string) error {
	return errors.New("signature mismatch")
}

func (rejectingVerifier) GetSerial(context.Context) (string, error) { return "serial", nil }

func notifyClientForTest(t *testing.T) *Client {
	t.Helper()
	h, err := notify.NewRSANotifyHandler("0123456789abcdef0123456789abcdef", rejectingVerifier{})
	if err != nil {
		t.Fatal(err)
	}
	return NewClientWithGateway(validTestConfig(t), &mockGateway{}, h).(*Client)
}

// countingReader counts bytes actually pulled from the body.
type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

func TestParseNotify_OversizeBodyRejectedBeforeSDK(t *testing.T) {
	c := notifyClientForTest(t)
	body := &countingReader{r: bytes.NewReader(make([]byte, 2<<20))}
	req := httptest.NewRequest(http.MethodPost, "/notify", io.NopCloser(body))

	_, err := c.ParseNotify(context.Background(), req, &struct{}{})
	if !errors.Is(err, ErrNotifyBodyTooLarge) {
		t.Fatalf("err = %v, want ErrNotifyBodyTooLarge", err)
	}
	if body.n > MaxNotifyBodyBytes+1 {
		t.Fatalf("read %d bytes of an unsigned body before rejecting; limit %d", body.n, MaxNotifyBodyBytes)
	}
}

func TestParseNotify_BodyAtLimitIsNotRejectedAsTooLarge(t *testing.T) {
	c := notifyClientForTest(t)
	req := httptest.NewRequest(http.MethodPost, "/notify", bytes.NewReader(make([]byte, MaxNotifyBodyBytes)))

	_, err := c.ParseNotify(context.Background(), req, &struct{}{})
	if err == nil {
		t.Fatal("expected verification error")
	}
	if errors.Is(err, ErrNotifyBodyTooLarge) {
		t.Fatal("body exactly at the limit was rejected as too large")
	}
}

// The SDK error embeds "request: %+v" with the whole *http.Request; it must not
// reach the caller.
func TestParseNotify_ErrorDoesNotDumpRequest(t *testing.T) {
	c := notifyClientForTest(t)
	req := httptest.NewRequest(http.MethodPost, "/notify", strings.NewReader(`{"id":"1"}`))
	req.Header.Set("Wechatpay-Serial", "serial")
	req.Header.Set("Wechatpay-Timestamp", "1")
	req.Header.Set("Wechatpay-Nonce", "n")
	req.Header.Set("Wechatpay-Signature", "sig")

	_, err := c.ParseNotify(context.Background(), req, &struct{}{})
	if err == nil {
		t.Fatal("expected verification error")
	}
	if !strings.Contains(err.Error(), "expires") {
		t.Errorf("sanitized error lost the SDK reason: %v", err)
	}
	for _, leak := range []string{"request:", "Header:map[", "Wechatpay-Signature"} {
		if strings.Contains(err.Error(), leak) {
			t.Errorf("error leaks request dump (%q): %v", leak, err)
		}
	}
}
