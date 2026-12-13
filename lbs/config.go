package lbs

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/andywang2011/go-wechat/common"
)

const defaultTimeout = 10 * time.Second

// Config Tencent Location Service API configuration.
type Config struct {
	// AppKey is the Tencent LBS API key.
	AppKey string
	// Timeout is the HTTP client timeout; defaults to 10s when zero.
	Timeout time.Duration
}

// Validate checks required fields.
func (c Config) Validate() error {
	if c.AppKey == "" {
		return errors.New("lbs: app key is required")
	}
	return nil
}

func (c Config) timeout() time.Duration {
	if c.Timeout > 0 {
		return c.Timeout
	}
	return defaultTimeout
}

// String hides AppKey so formatting a Config (%v, %+v) cannot leak it.
func (c Config) String() string {
	return fmt.Sprintf("lbs.Config{AppKey:%q Timeout:%s}", common.Mask(c.AppKey), c.Timeout)
}

// GoString implements fmt.GoStringer (%#v) with the same redaction as String.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer with AppKey redacted.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("app_key", common.Mask(c.AppKey)),
		slog.Duration("timeout", c.Timeout),
	)
}
