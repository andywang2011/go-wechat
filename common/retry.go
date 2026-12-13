package common

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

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
