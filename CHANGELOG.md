# Changelog

## [Unreleased]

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
