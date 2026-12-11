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
package pay
