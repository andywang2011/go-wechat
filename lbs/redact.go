package lbs

import (
	"fmt"
	"log/slog"

	"github.com/andywang2011/go-wechat/common"
)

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
