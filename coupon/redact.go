package coupon

import (
	"fmt"
	"log/slog"

	"github.com/andywang2011/go-wechat/common"
)

// String hides Secret so formatting a Config (%v, %+v) cannot leak it.
func (c Config) String() string {
	return fmt.Sprintf("coupon.Config{Host:%q AppID:%q Secret:%q}", c.Host, c.AppID, common.Mask(c.Secret))
}

// GoString implements fmt.GoStringer (%#v) with the same redaction as String.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer with Secret redacted.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("host", c.Host),
		slog.String("app_id", c.AppID),
		slog.String("secret", common.Mask(c.Secret)),
	)
}
