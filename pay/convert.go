package pay

import (
	"fmt"
	"time"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
)

func resolveAppID(base PrepayBase, cfg Config) string {
	if base.AppID != "" {
		return base.AppID
	}
	return cfg.DefaultAppID
}

func parseTimeExpire(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, fmt.Errorf("pay: time_expire must be RFC3339: %w", err)
	}
	return &t, nil
}

func toSDKAmount(a Amount) (total int64, currency *string) {
	total = a.Total
	cur := a.Currency
	if cur == "" {
		cur = "CNY"
	}
	return total, core.String(cur)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefInt(i *int64) int64 {
	if i == nil {
		return 0
	}
	return *i
}
