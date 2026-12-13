package common

import (
	"net/http"
	"time"

	"github.com/andywang2011/go-httplib"
)

// Doer is the HTTP seam every sub-package client uses.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// NewHTTPClient builds the outbound client for a sub-package. defaultTimeout
// applies unless WithTimeout overrides it.
func NewHTTPClient(defaultTimeout time.Duration, opts ...ClientOption) Doer {
	o := ClientOptions{Timeout: defaultTimeout}
	for _, opt := range opts {
		opt(&o)
	}
	var d Doer = httplib.NewClient(httplib.WithTimeout(o.Timeout))
	if o.Retries > 0 {
		d = &retryDoer{next: d, retries: o.Retries, base: 100 * time.Millisecond}
	}
	return d
}
