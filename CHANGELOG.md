# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.6.1] - 2026-12-16

### Documentation

- The README Quick start now shows an application calling `Jscode2session` instead of opening with an `httptest` stub of WeChat's gateway.
- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.
- Added the missing English godoc on `common.HTTPStatusError.Error`, so every exported identifier in this module is documented on pkg.go.dev.
- Added the Keep a Changelog preamble.

## [0.6.0] - 2026-12-14

### Removed

- `common.AccessTokenProvider`: nothing in the SDK or in the applications ever called it. Subpackage APIs take `access_token` as a plain argument; cache `common.FetchAccessToken` results in your application.

### Fixed

- `pay`: responses decoded by the WeChat Pay SDK were wrapped in a plain `io.LimitReader`, so a body over 4 MiB was cut off silently and decoded as if complete. They now fail with `common.ErrResponseTooLarge` through the new `common.LimitBody`.

### Added

- `common.ErrResponseTooLarge` (also returned, wrapped, by `ReadBody`) and `common.LimitBody`. A successful response is never truncated: it is read completely or the call fails. Only the text of a non-2xx `HTTPStatusError` keeps the first 512 bytes of the body.

### Changed

- `pay` types: `NativeResult`, `H5Result`, `APPResult`, `CombinePrepayResult` are now `PrepayNative`, `PrepayH5`, `PrepayAPP`, `PrepayCombine` (parts of `PrepayResp`; the `*Result` suffix clashed with the `*Req`/`*Resp` rule). **Breaking.**
- `pay` internals regrouped by feature (`adapter.go` and the grab-bag `convert.go` are gone); see the file layout in `pay/doc.go`. No behaviour change.

### Changed (breaking, renamed for a uniform `*Req` / `*Resp` convention)

Every third-party API method now takes `XxxReq` and returns `*XxxResp`:

- `common.AccessTokenResult` → `AccessTokenResp`
- `qrcode.ImageResult` → `ImageResp`
- `pay.PrepayRequest` / `PrepayResponse` → `PrepayReq` / `PrepayResp`
- `pay.QueryOrderRequest` / `CloseOrderRequest` / `RefundRequest` / `QueryRefundRequest` → `QueryOrderReq` / `CloseOrderReq` / `RefundReq` / `QueryRefundReq`
- `pay.Transaction` (return of `QueryOrder`) → `QueryOrderResp`; `pay.RefundResult` → `RefundResp`

### Security

- `Config` types that hold secrets (`login`, `user`, `subscribe`, `coupon`, `lbs`, `pay`) now implement `String`, `GoString` and `slog.LogValuer` with the secret redacted, so `%v`, `%+v`, `%#v` and structured logging no longer print `Secret`, `AppKey`, `MchPrivateKeyPEM` or `APIv3Key`. `subscribe` also prints only the size of `SubscribeWhitelist`.
- A configured `Host` is validated (`common.ResolveHost`): https only, plain http only for loopback; userinfo, query and fragment are rejected; a trailing slash is trimmed. Previously an `http://` host sent app secrets and access tokens in clear text. **Behaviour change:** a non-https, non-loopback `Host` now returns an error.

### Fixed

- `common.CacheTTL` no longer returns a TTL longer than the token lifetime. `expires_in` of 240s or less is cached for half its lifetime (it used to be 1800s); an unknown lifetime (<= 0) is cached for 300s.
- `subscribe` and `qrcode` now return `*common.APIError` for a non-zero `errcode`, like `login`, `user` and `coupon`. Before, `subscribe` returned an ad-hoc error and most `qrcode` JSON calls returned the response with the errcode set. **Behaviour change:** error text is now `wechat: errcode N: msg`.
- `qrcode.GetWxaCode*` no longer returns `(nil, nil)` when WeChat answers with a JSON body whose `errcode` is 0.
- `login`, `user`, `coupon`, `subscribe` and `qrcode` methods return a nil response together with an error (they used to return a non-nil, empty response).
- `pay`: `Config.Timeout == 0` now means 10s instead of the SDK default client, which has no timeout.
- `lbs`: dropped the meaningless `Content-Type` header on GET requests.

### Added

- `NewClient(config, opts ...common.ClientOption)` in `login`, `user`, `subscribe`, `coupon` and `qrcode`: `common.WithTimeout(d)` and `common.WithRetry(n)`. Retry is off by default; it covers transport errors, HTTP 502/503/504 and WeChat `errcode -1`, with exponential backoff that honours the context. Do not enable it for non-idempotent calls such as subscribe send.
- `common.ResolveHost`, `common.Mask`, `common.Redacted`, `common.NewHTTPClient`, `common.Doer`, `common.ClientOptions`.

### Removed

- **Breaking:** `login.Jscode2sessionURL`. It put the app secret into a URL string that callers could log. No caller in this repository used it.

### Changed

- `RespErr` in `login`, `user`, `subscribe`, `coupon` and `qrcode` is now an alias of `common.RespErr` (same fields, same JSON; composite literals keep compiling).

## [0.5.0] - 2026-12-12

### Changed

- `subscribe.SubscribeDataItem` is renamed `subscribe.DataItem` (the old name stuttered).

## [0.4.0] - 2026-12-12

### Security

- HTTP failures from `login`, `user`, `qrcode`, `subscribe`, `coupon` and `lbs` no longer carry the request URL. `net/http` prints the URL, and these URLs contain `access_token`, the app `secret` or the map key, so a logged error leaked them. Errors now go through the new `common.StripURLError`, which keeps the operation and cause.

### Added

- `common.StripURLError` (exported; was private in `common`).

### Removed

- The nested `examples` module, `CODE_OF_CONDUCT.md` and `CONTRIBUTING.md`.

### Changed

- `go` directive raised to 1.27.5 (root and `pay`); a test that carried a review id was renamed.

## [0.3.0] - 2026-12-11

### Changed (breaking)

- `pay` is now its own module, `github.com/andywang2011/go-wechat/pay`, so login-only users no longer pull in the WeChat Pay SDK. The import path is unchanged; add `require github.com/andywang2011/go-wechat/pay` and tag it as `pay/vX.Y.Z` after the root module.

### Fixed

- LBS geocoding returns an error for a non-zero `status` (P2 B82).
- Package documentation no longer calls `pay` and `coupon` reserved (P2 B141).

### Documentation

- `pay`: public key mode is the recommended and example mode; the lifetime of the auto-certificate downloader is documented.

### Security

- H5 `client_ip` must parse and must not be loopback or unspecified in any form (SEC-008).
- `pay.ParseNotify` reads at most `MaxNotifyBodyBytes` (1 MiB) of the notification body before verification and returns `ErrNotifyBodyTooLarge` above that. Previously the whole body was buffered before the SDK checked the signature.
- Verification errors from `ParseNotify` no longer include the SDK's dump of the whole `*http.Request` (headers, including signature and serial).

- `login`, `user` and `coupon` clients return `*common.APIError` when the response carries a non-zero `errcode`, and no longer populate `openid`, `session_key`, phone number or card fields in that case. Previously such responses returned a nil error. Callers that read `resp.Errcode` after a nil error must handle the error instead.

- `common.FetchAccessToken` builds its query with `url.Values`, so a secret containing `&` or `=` can no longer split into extra parameters. Transport errors no longer embed the request URL (appid and secret).

## [0.2.2] - 2026-11-30


### Security / Breaking

- H5 / combine-H5 prepay require a real `H5SceneInfo.ClientIP` (loopback `127.0.0.1` / `::1` rejected).


## [0.2.1] - 2026-11-29

### Added

- AI agent scaffolding
- Bump go-httplib to v0.2.1 and go-logging to v0.3.1. (CLAUDE.md, AGENTS.md, .claude skill, .cursor rule).

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).



- All HTTP subpackages check the status code before JSON parsing (`common.HTTPStatusError`) and cap response bodies (`common.ReadBody`, 4 MiB JSON / 10 MiB images).

## [0.1.0]

- Initial release: mini program login, user, qrcode, subscribe, LBS, and WeChat Pay API v3 subpackages.
- Caller-injected credentials; httptest-friendly HTTP hosts per subpackage.
