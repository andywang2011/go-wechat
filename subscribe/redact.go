package subscribe

import (
	"fmt"
	"log/slog"

	"github.com/andywang2011/go-wechat/common"
)

// String hides Secret and the OpenID whitelist contents so formatting a Config
// (%v, %+v) cannot leak them.
func (c Config) String() string {
	return fmt.Sprintf("subscribe.Config{Host:%q AppID:%q Secret:%q Whitelist:%d}",
		c.Host, c.AppID, common.Mask(c.Secret), len(c.SubscribeWhitelist))
}

// GoString implements fmt.GoStringer (%#v) with the same redaction as String.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer with Secret redacted.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("host", c.Host),
		slog.String("app_id", c.AppID),
		slog.String("secret", common.Mask(c.Secret)),
		slog.Int("whitelist", len(c.SubscribeWhitelist)),
	)
}
