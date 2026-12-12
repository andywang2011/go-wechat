package subscribe

import (
	"errors"
	"fmt"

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
	// SubscribeWhitelist restricts SendSubscript to listed OpenIDs when non-empty.
	SubscribeWhitelist []string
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
		return Config{}, errors.New("subscribe: appkey is required")
	}
	cfg, ok := m[appkey]
	if !ok {
		return Config{}, fmt.Errorf("subscribe: config not found for appkey %s", appkey)
	}
	if cfg.Host == "" {
		cfg.Host = DefaultHost
	}
	return cfg, nil
}

// Credential maps mini program config to shared WeChat API credentials.
func (c Config) Credential() libcommon.AppCredential {
	return libcommon.AppCredential{
		Host:   c.Host,
		AppID:  c.AppID,
		Secret: c.Secret,
	}
}
