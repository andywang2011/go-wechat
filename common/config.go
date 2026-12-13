package common

import (
	"time"
)

// ClientOptions are the knobs shared by every sub-package NewClient.
type ClientOptions struct {
	// Timeout is the per-attempt HTTP timeout; zero keeps the package default.
	Timeout time.Duration
	// Retries is the number of extra attempts after the first; zero disables retry.
	Retries int
}

// ClientOption customises NewClient.
type ClientOption func(*ClientOptions)

// WithTimeout sets the per-attempt HTTP timeout.
func WithTimeout(d time.Duration) ClientOption {
	return func(o *ClientOptions) {
		if d > 0 {
			o.Timeout = d
		}
	}
}

// WithRetry enables up to n extra attempts on transport errors, HTTP 502/503/504
// and WeChat errcode -1 ("system busy"). Retries are off by default because a
// retried non-idempotent call (subscribe send, refund) can take effect twice.
func WithRetry(n int) ClientOption {
	return func(o *ClientOptions) {
		if n > 0 {
			o.Retries = n
		}
	}
}
