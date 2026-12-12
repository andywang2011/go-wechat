package common

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestStripURLErrorHidesQuerySecrets(t *testing.T) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet,
		"http://127.0.0.1:1/x?access_token=TOPSECRET&secret=ALSOSECRET", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = http.DefaultClient.Do(req)
	if err == nil {
		t.Fatal("expected a connection error")
	}
	if !strings.Contains(err.Error(), "TOPSECRET") {
		t.Skip("net/http no longer prints the URL")
	}
	got := StripURLError(err).Error()
	if strings.Contains(got, "TOPSECRET") || strings.Contains(got, "ALSOSECRET") {
		t.Fatalf("secret leaked: %s", got)
	}
}
