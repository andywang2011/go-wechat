package common

// Redacted is what Mask prints in place of a non-empty secret.
const Redacted = "[REDACTED]"

// Mask hides a secret for logs and %v output. Empty stays empty so a missing
// credential remains visible.
func Mask(s string) string {
	if s == "" {
		return ""
	}
	return Redacted
}
