# go-wechat

Tencent WeChat product SDKs for Go (multi-package module).
Subpackages: `common` (access_token fetch), `coupon` (reserved), `lbs` (geocoding), `login` (mini program login), `miniprogram` (shared config via `subscribe`), `pay` (WeChat Pay API v3, a separate module: `go get github.com/andywang2011/go-wechat/pay`), `qrcode` (codes and links), `subscribe` (subscribe messages), `user` (user info).

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-wechat.svg)](https://pkg.go.dev/github.com/andywang2011/go-wechat)
[![test](https://github.com/andywang2011/go-wechat/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-wechat/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Install

```bash
go get github.com/andywang2011/go-wechat@latest
```

## Quick start

```go
// One client per process. The ConfigProvider is keyed by app, so a single
// client serves several mini programs; implement the interface to read
// credentials from your own config store.
client := login.NewClient(login.MapConfigProvider{
	"my-app": {AppID: os.Getenv("WX_APPID"), Secret: os.Getenv("WX_SECRET")},
})

// Exchange the js_code the mini program obtained from wx.login().
resp, err := client.Jscode2session(ctx, "my-app", jsCode)
if err != nil {
	// A non-2xx reply is a *common.HTTPStatusError; a WeChat business error
	// carries Errcode and Errmsg.
	return err
}
log.Printf("openid=%s unionid=%s", resp.Openid, resp.Unionid)
// SessionKey is credential material: store it server-side, never return it
// to the client.
```

## Examples

Runnable examples are the `Example*` functions in `example_test.go`; they compile and run with the test suite and render on [pkg.go.dev](https://pkg.go.dev/github.com/andywang2011/go-wechat#pkg-examples).

## License

MIT — see [LICENSE](LICENSE).
