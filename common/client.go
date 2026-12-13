package common

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/andywang2011/go-httplib"
)

// Doer is the HTTP seam every sub-package client uses.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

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

type retryDoer struct {
	next    Doer
	retries int
	base    time.Duration
}

type bodyReader struct {
	io.Reader
	io.Closer
}

func (d *retryDoer) Do(req *http.Request) (*http.Response, error) {
	replayable := req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
	for attempt := 0; ; attempt++ {
		r := req
		if attempt > 0 && req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			r = req.Clone(req.Context())
			r.Body = body
		}
		resp, err := d.next.Do(r)
		retry := false
		if err != nil {
			retry = req.Context().Err() == nil
		} else {
			retry = inspectRetry(resp)
		}
		if !retry || !replayable || attempt >= d.retries {
			return resp, err
		}
		if resp != nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
		}
		if sleep(req.Context(), d.base<<attempt) != nil {
			return nil, req.Context().Err()
		}
	}
}

// inspectRetry reports whether resp is a transient failure. It buffers small
// JSON bodies to read errcode and puts them back for the caller.
func inspectRetry(resp *http.Response) bool {
	switch resp.StatusCode {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 ||
		strings.HasPrefix(resp.Header.Get("Content-Type"), "image/") {
		return false
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	resp.Body = bodyReader{Reader: io.MultiReader(bytes.NewReader(b), resp.Body), Closer: resp.Body}
	if err != nil || int64(len(b)) > MaxResponseBytes {
		return false
	}
	var env RespErr
	return json.Unmarshal(b, &env) == nil && env.Errcode == -1
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
