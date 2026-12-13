package lbs

import (
	"fmt"
	"strings"
	"testing"
)

func TestConfig_NeverPrintsKey(t *testing.T) {
	cfg := Config{AppKey: "TOPSECRET"}
	for _, out := range []string{fmt.Sprintf("%v", cfg), fmt.Sprintf("%+v", cfg), fmt.Sprintf("%#v", cfg)} {
		if strings.Contains(out, "TOPSECRET") {
			t.Fatalf("leaked: %s", out)
		}
	}
}
