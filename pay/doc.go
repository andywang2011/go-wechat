// Package pay wraps WeChat Pay API v3 (github.com/wechatpay-apiv3/wechatpay-go)
// with a unified client for JSAPI, Native, H5, APP, combine prepay, orders,
// refunds, and payment notifications.
//
// Pay uses merchant API certificate signing and does not use miniprogram access_token.
//
// Authentication mode: prefer AuthModePublicKey. AuthModeAutoCert (the zero value)
// registers a platform-certificate downloader in the SDK's process-wide manager:
// it refreshes in the background for the life of the process, is shared by every
// client of the same merchant id, and closing or dropping a client does not stop
// it. Applications that rebuild clients with new credentials, or need a clean
// shutdown, should use public key mode.
//
// File layout: client.go (Client, NewClient*), api.go (the API interface),
// config.go (Config and redaction), gateway.go (SDK services and the two raw
// JSON helpers), then one feature per file with its request/response types,
// validation, Client method and SDK mapping: prepay.go (types, validation,
// Prepay), prepay_sdk.go (per-channel SDK calls), prepay_combine.go (combine
// prepay), order.go, refund.go, notify.go. convert.go holds only helpers shared
// by several features.
package pay
