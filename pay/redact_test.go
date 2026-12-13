package pay

import (
	"fmt"
	"strings"
	"testing"
)

func TestConfig_NeverPrintsSecrets(t *testing.T) {
	cfg := Config{MchID: "1900", MchPrivateKeyPEM: "PRIVATE-PEM", APIv3Key: "APIV3-KEY"}
	for _, out := range []string{fmt.Sprintf("%v", cfg), fmt.Sprintf("%+v", cfg), fmt.Sprintf("%#v", cfg)} {
		if strings.Contains(out, "PRIVATE-PEM") || strings.Contains(out, "APIV3-KEY") {
			t.Fatalf("leaked: %s", out)
		}
	}
}
