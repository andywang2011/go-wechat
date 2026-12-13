package pay

import (
	"fmt"
	"log/slog"
)

// String hides the merchant private key and APIv3 key so formatting a Config
// (%v, %+v) cannot leak them.
func (c Config) String() string {
	return fmt.Sprintf("pay.Config{MchID:%q MchCertSerialNo:%q MchPrivateKeyPEM:%q APIv3Key:%q AuthMode:%d WechatPayPublicKeyID:%q Timeout:%s}",
		c.MchID, c.MchCertSerialNo, mask(c.MchPrivateKeyPEM), mask(c.APIv3Key),
		c.AuthMode, c.WechatPayPublicKeyID, c.Timeout)
}

// GoString implements fmt.GoStringer (%#v) with the same redaction as String.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer with the secrets redacted.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("mch_id", c.MchID),
		slog.String("mch_cert_serial_no", c.MchCertSerialNo),
		slog.String("mch_private_key_pem", mask(c.MchPrivateKeyPEM)),
		slog.String("api_v3_key", mask(c.APIv3Key)),
		slog.Int("auth_mode", int(c.AuthMode)),
		slog.String("wechat_pay_public_key_id", c.WechatPayPublicKeyID),
		slog.Duration("timeout", c.Timeout),
	)
}

// mask is local on purpose: pay is a nested module pinned to a released
// go-wechat, so it cannot rely on helpers added to common after that release.
func mask(s string) string {
	if s == "" {
		return ""
	}
	return "[REDACTED]"
}
