package pay

import "testing"

// SEC-008.
func TestValidatePayerIP(t *testing.T) {
	for _, bad := range []string{"", "127.0.0.1", "127.0.0.2", "0.0.0.0", "::1", "::", "::ffff:127.0.0.1", "nonsense"} {
		if _, err := payerIP(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	for _, ok := range []string{"203.0.113.7", "2001:db8::1", " 10.1.2.3 "} {
		if _, err := payerIP(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
}
