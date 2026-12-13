package login

import (
	"errors"
	"fmt"
	"log/slog"

	libcommon "github.com/andywang2011/go-wechat/common"
)

// DefaultHost is the WeChat API host.
const DefaultHost = libcommon.DefaultAPIHost

// Config holds credentials for one mini program (keyed by appkey in the app layer).
type Config struct {
	// Host overrides DefaultHost when set.
	Host string
	// AppID is the WeChat mini program application ID.
	AppID string
	// Secret is the WeChat mini program application secret.
	Secret string
}

// ConfigProvider resolves config by appkey.
type ConfigProvider interface {
	GetConfig(appkey string) (Config, error)
}

// MapConfigProvider is a static map for tests or simple setups.
type MapConfigProvider map[string]Config

// GetConfig returns the Config registered for appkey.
func (m MapConfigProvider) GetConfig(appkey string) (Config, error) {
	if appkey == "" {
		return Config{}, errors.New("login: appkey is required")
	}
	cfg, ok := m[appkey]
	if !ok {
		return Config{}, fmt.Errorf("login: config not found for appkey %s", appkey)
	}
	if cfg.Host == "" {
		cfg.Host = DefaultHost
	}
	return cfg, nil
}

// String hides Secret so formatting a Config (%v, %+v) cannot leak it.
func (c Config) String() string {
	return fmt.Sprintf("login.Config{Host:%q AppID:%q Secret:%q}", c.Host, c.AppID, libcommon.Mask(c.Secret))
}

// GoString implements fmt.GoStringer (%#v) with the same redaction as String.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer with Secret redacted.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("host", c.Host),
		slog.String("app_id", c.AppID),
		slog.String("secret", libcommon.Mask(c.Secret)),
	)
}
