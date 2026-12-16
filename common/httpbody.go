package common

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

const (
	// MaxResponseBytes caps JSON API response bodies (4 MiB).
	MaxResponseBytes int64 = 4 << 20
	// MaxImageResponseBytes caps binary image responses such as QR codes (10 MiB).
	MaxImageResponseBytes int64 = 10 << 20

	statusSnippetBytes = 512
)

// ErrResponseTooLarge is returned (wrapped) when an API response is larger than
// the limit. The body is never cut short: a truncated JSON document or image
// would be decoded as if it were complete.
var ErrResponseTooLarge = errors.New("common: response body too large")

// HTTPStatusError reports a non-2xx HTTP response.
type HTTPStatusError struct {
	// StatusCode is the HTTP status code.
	StatusCode int
	// Body is a truncated copy of the response body.
	Body string
}

// Error returns the HTTP status, followed by the truncated body when there is one.
func (e *HTTPStatusError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("HTTP %d", e.StatusCode)
	}
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Body)
}

// ReadBody checks the HTTP status and then reads the body, limited to limit bytes.
// Non-2xx responses return *HTTPStatusError without being parsed. Bodies larger
// than limit return an error instead of being silently truncated.
func ReadBody(resp *http.Response, limit int64) ([]byte, error) {
	if resp == nil {
		return nil, fmt.Errorf("common: nil response")
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, statusSnippetBytes))
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(snippet)}
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("%w: more than %d bytes", ErrResponseTooLarge, limit)
	}
	return b, nil
}

// LimitBody wraps body so that reading more than limit bytes fails with
// ErrResponseTooLarge instead of ending early with a clean EOF. Use it for
// decoders that read the body themselves (the WeChat Pay SDK); a plain
// io.LimitReader would silently truncate the response.
func LimitBody(body io.ReadCloser, limit int64) io.ReadCloser {
	return &limitedBody{rc: body, left: limit, limit: limit}
}

type limitedBody struct {
	rc    io.ReadCloser
	left  int64 // bytes still allowed
	limit int64
}

func (l *limitedBody) Read(p []byte) (int, error) {
	if l.left < 0 {
		return 0, fmt.Errorf("%w: more than %d bytes", ErrResponseTooLarge, l.limit)
	}
	// Ask for one byte beyond the allowance so an oversized body is noticed.
	if int64(len(p)) > l.left+1 {
		p = p[:l.left+1]
	}
	n, err := l.rc.Read(p)
	l.left -= int64(n)
	if l.left < 0 {
		return n + int(l.left), fmt.Errorf("%w: more than %d bytes", ErrResponseTooLarge, l.limit)
	}
	return n, err
}

func (l *limitedBody) Close() error { return l.rc.Close() }
