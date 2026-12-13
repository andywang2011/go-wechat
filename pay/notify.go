package pay

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// NotifySummary is the outer notification envelope after verification.
type NotifySummary struct {
	// ID is the notification ID from WeChat Pay.
	ID string
	// CreateTime is when the notification was created.
	CreateTime time.Time
	// EventType is the event type (e.g. TRANSACTION.SUCCESS).
	EventType string
	// ResourceType is the encrypted resource type.
	ResourceType string
	// Summary is a short human-readable summary.
	Summary string
}

// MaxNotifyBodyBytes caps the body of an incoming payment notification. Real
// notifications are a few KiB; the limit is applied before any verification,
// so an unsigned POST cannot make the process buffer arbitrarily large bodies.
const MaxNotifyBodyBytes int64 = 1 << 20

// ErrNotifyBodyTooLarge is returned when a notification body exceeds MaxNotifyBodyBytes.
var ErrNotifyBodyTooLarge = errors.New("pay: notify body too large")

// requestDumpMarker is where the SDK's ParseNotifyRequest error starts embedding
// the whole *http.Request ("..., request: %+v"). Everything from there on is dropped.
const requestDumpMarker = ", request: "

// ParseNotify verifies the signature, decrypts the resource, and unmarshals into dst.
// The body is read at most MaxNotifyBodyBytes before the SDK verifies it.
func (c *Client) ParseNotify(ctx context.Context, r *http.Request, dst any) (*NotifySummary, error) {
	if c.notify == nil {
		return nil, fmt.Errorf("pay: notify handler not configured")
	}
	if dst == nil {
		return nil, fmt.Errorf("pay: dst is required")
	}
	if r == nil || r.Body == nil {
		return nil, fmt.Errorf("pay: notify request has no body")
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxNotifyBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("pay: read notify body: %w", err)
	}
	if int64(len(body)) > MaxNotifyBodyBytes {
		return nil, ErrNotifyBodyTooLarge
	}
	_ = r.Body.Close()

	req := r.Clone(ctx)
	req.Body = io.NopCloser(bytes.NewReader(body))
	req.ContentLength = int64(len(body))

	nreq, err := c.notify.ParseNotifyRequest(ctx, req, dst)
	if err != nil {
		return nil, sanitizeNotifyError(err)
	}
	summary := &NotifySummary{
		ID:           nreq.ID,
		EventType:    nreq.EventType,
		ResourceType: nreq.ResourceType,
		Summary:      nreq.Summary,
	}
	if nreq.CreateTime != nil {
		summary.CreateTime = *nreq.CreateTime
	}
	return summary, nil
}

// sanitizeNotifyError keeps the SDK's reason and drops the request dump, which
// would otherwise include every header (signature, serial) of the request.
func sanitizeNotifyError(err error) error {
	msg := err.Error()
	if i := strings.Index(msg, requestDumpMarker); i >= 0 {
		msg = msg[:i]
	}
	return fmt.Errorf("pay: verify notify: %s", msg)
}
