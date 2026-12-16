---
name: go-wechat-dev
description: >-
  Modify, extend, or fix the go-wechat multi-package SDK (common, login, user,
  qrcode, subscribe, lbs, pay, coupon). Use when changing go-wechat itself or
  fixing SDK defects. Not for wiring WeChat in demo-* apps (that is app-layer
  work).
---

# Working on the go-wechat SDK

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- Multi-package: change the subpackage that owns the capability, and that subpackage's `doc.go`. The root `doc.go` carries only the subpackage list and the global constraints.
- Config and ConfigProvider are injected. No viper, no environment reads, no Fatal, no singletons. I/O takes a `context.Context`.
- `NewClient` returns an interface or `(API, error)`, and offers `NewClientWithDoer` — or, for `pay`, the Gateway hook — so httptest can inject HTTP.
- `access_token` caching belongs to the application layer; never hide a Redis dependency inside the SDK.
- A breaking public-API change takes CHANGELOG plus a major version. Ask the maintainer to tag; do not touch the application side's `go.mod`.

## Procedure

1. Read the target subpackage's `doc.go` and `go doc ./<subpackage>`.
2. Implement, with unit tests using `httptest` and `WithDoer`, covering non-2xx and the `common.ReadBody` limit.
3. Keep the subpackage and root `doc.go`, `example_test.go`, the root README Quick start if it changed, and `CHANGELOG.md` in step.
4. Run `go build ./... && go test ./...`.
5. Ask the maintainer to tag; if `common` or a dependency version changed, list the affected subpackages.

## Done checklist

- [ ] No environment read and no Fatal inside the library
- [ ] New exported symbols carry English godoc, and official API paths carry a doc URL where useful
- [ ] non-2xx and the body limit are covered by tests
- [ ] CHANGELOG and examples are in step, and a tag has been requested
