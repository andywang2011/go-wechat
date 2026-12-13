package pay

import (
	"context"
	"fmt"
	"net/http"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth/verifiers"
	"github.com/wechatpay-apiv3/wechatpay-go/core/downloader"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/wechatpay-apiv3/wechatpay-go/core/option"
	"github.com/wechatpay-apiv3/wechatpay-go/utils"
)

// Client implements API using wechatpay-go under the hood.
type Client struct {
	cfg    Config
	gw     paymentGateway
	notify *notify.Handler
}

// NewClient builds a production client from Config.
//
// With AuthModeAutoCert the SDK downloads platform certificates through a
// process-wide manager that lives until the process exits; there is nothing to
// close. Use AuthModePublicKey when the lifetime has to be controlled.
func NewClient(cfg Config) (API, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	privateKey, err := utils.LoadPrivateKey(cfg.MchPrivateKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("pay: load private key: %w", err)
	}
	opts := []core.ClientOption{
		option.WithMerchantCredential(cfg.MchID, cfg.MchCertSerialNo, privateKey),
	}
	var verifier auth.Verifier
	switch cfg.AuthMode {
	case AuthModeAutoCert:
		opts = append(opts, option.WithWechatPayAutoAuthCipher(
			cfg.MchID, cfg.MchCertSerialNo, privateKey, cfg.APIv3Key,
		))
		certVisitor := downloader.MgrInstance().GetCertificateVisitor(cfg.MchID)
		verifier = verifiers.NewSHA256WithRSAVerifier(certVisitor)
	case AuthModePublicKey:
		publicKey, err := utils.LoadPublicKey(cfg.WechatPayPublicKeyPEM)
		if err != nil {
			return nil, fmt.Errorf("pay: load public key: %w", err)
		}
		opts = append(opts, option.WithWechatPayPublicKeyAuthCipher(
			cfg.MchID, cfg.MchCertSerialNo, privateKey, cfg.WechatPayPublicKeyID, publicKey,
		))
		verifier = verifiers.NewSHA256WithRSAPubkeyVerifier(cfg.WechatPayPublicKeyID, *publicKey)
	default:
		return nil, fmt.Errorf("pay: unsupported auth mode %d", cfg.AuthMode)
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	opts = append(opts, option.WithHTTPClient(&http.Client{Timeout: timeout}))
	coreClient, err := core.NewClient(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("pay: create core client: %w", err)
	}
	notifyHandler, err := notify.NewRSANotifyHandler(cfg.APIv3Key, verifier)
	if err != nil {
		return nil, fmt.Errorf("pay: create notify handler: %w", err)
	}
	return &Client{
		cfg:    cfg,
		gw:     newSDKGateway(coreClient),
		notify: notifyHandler,
	}, nil
}

// NewClientWithGateway injects a gateway for tests.
func NewClientWithGateway(cfg Config, gw paymentGateway, notifyHandler *notify.Handler) API {
	return &Client{cfg: cfg, gw: gw, notify: notifyHandler}
}
