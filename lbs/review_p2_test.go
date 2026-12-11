package lbs

import (
	"context"
	"strings"
	"testing"
)

// B82: a non-zero status is a failure, not an empty address.
func TestB82_StatusIsError(t *testing.T) {
	c := NewClientWithDoer(Config{AppKey: "k"}, &mockDoer{statusCode: 200, body: `{"status":121,"message":"quota"}`})
	_, err := c.LocationToAddress(context.Background(), LocationToAddressReq{Lat: 1, Lng: 2})
	if err == nil || !strings.Contains(err.Error(), "121") {
		t.Fatalf("err=%v", err)
	}
}
