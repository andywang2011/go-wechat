package pay

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/wechatpay-apiv3/wechatpay-go/utils"
)

// AuthMode selects how outbound requests and notify verification authenticate.
type AuthMode int

const (
	// AuthModeAutoCert uses platform certificates auto-fetched by the SDK.
	AuthModeAutoCert AuthMode = iota
	// AuthModePublicKey uses the WeChat Pay merchant public key (recommended for new merchants).
	AuthModePublicKey
)

// Config holds merchant credentials injected by the application (no viper, no file paths).
type Config struct {
	// MchID is the WeChat Pay merchant ID.
	MchID string
	// MchCertSerialNo is the merchant API certificate serial number.
	MchCertSerialNo string
	// MchPrivateKeyPEM is the merchant API private key PEM.
	MchPrivateKeyPEM string
	// APIv3Key is the 32-byte API v3 key for decrypting callbacks.
	APIv3Key string
	// DefaultAppID is the default WeChat app ID for prepay when AppID is omitted.
	DefaultAppID string

	// AuthMode selects platform certificate auto-fetch or merchant public key auth.
	AuthMode AuthMode
	// WechatPayPublicKeyID is required when AuthMode is AuthModePublicKey.
	WechatPayPublicKeyID string
	// WechatPayPublicKeyPEM is required when AuthMode is AuthModePublicKey.
	WechatPayPublicKeyPEM string

	// Timeout is the HTTP client timeout for Pay API calls; defaults to 10s when zero.
	Timeout time.Duration
}

// Validate checks required fields for the selected auth mode.
func (c Config) Validate() error {
	if strings.TrimSpace(c.MchID) == "" {
		return errors.New("pay: mch_id is required")
	}
	if strings.TrimSpace(c.MchCertSerialNo) == "" {
		return errors.New("pay: mch_cert_serial_no is required")
	}
	if strings.TrimSpace(c.MchPrivateKeyPEM) == "" {
		return errors.New("pay: mch_private_key_pem is required")
	}
	if _, err := utils.LoadPrivateKey(c.MchPrivateKeyPEM); err != nil {
		return fmt.Errorf("pay: invalid mch_private_key_pem: %w", err)
	}
	if strings.TrimSpace(c.APIv3Key) == "" {
		return errors.New("pay: api_v3_key is required")
	}
	if len(c.APIv3Key) != 32 {
		return errors.New("pay: api_v3_key must be 32 bytes")
	}
	switch c.AuthMode {
	case AuthModeAutoCert:
		// no extra fields
	case AuthModePublicKey:
		if strings.TrimSpace(c.WechatPayPublicKeyID) == "" {
			return errors.New("pay: wechat_pay_public_key_id is required for public key auth")
		}
		if strings.TrimSpace(c.WechatPayPublicKeyPEM) == "" {
			return errors.New("pay: wechat_pay_public_key_pem is required for public key auth")
		}
		if _, err := utils.LoadPublicKey(c.WechatPayPublicKeyPEM); err != nil {
			return fmt.Errorf("pay: invalid wechat_pay_public_key_pem: %w", err)
		}
	default:
		return fmt.Errorf("pay: unsupported auth mode %d", c.AuthMode)
	}
	return nil
}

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

// defaultTimeout bounds Pay API calls when Config.Timeout is zero; the SDK's own
// default client has no timeout at all.
const defaultTimeout = 10 * time.Second
