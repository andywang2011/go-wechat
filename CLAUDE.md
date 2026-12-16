# go-wechat AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in [doc.go](doc.go). The
> monorepo this library is developed in holds a wider authoring standard and a
> module index, but neither is published here and nothing here depends on them.

## Scope

- Standalone module `github.com/andywang2011/go-wechat`: a Tencent and WeChat multi-product SDK. It is a **multi-package library**, and the root package `wechat` holds only the `doc.go` index.
- Depends on `go-httplib` for HTTP and, indirectly, on `go-logging`. `pay` additionally depends on `wechatpay-apiv3/wechatpay-go`.
- Consumers: demo-app-api, demo-admin-api and any other application needing mini-program login, subscription messages or payment.
- `git tag` and the CHANGELOG are authoritative for versions.

## Commands

```bash
go build ./... && go test ./...
go doc ./login          # query the API per subpackage, in preference to reading the implementation
go doc ./common ./pay
```

## API overview (see each subpackage's doc.go and the root README)

| Subpackage | Entry point / capability |
|---|---|
| `common` | `FetchAccessToken` (stateless; caching belongs to the application layer), `HTTPStatusError`, and `ReadBody` with its response-size limit |
| `login` | `NewClient(ConfigProvider)` then `Jscode2session`, `CheckSession`, `ResetUserSessionKey` |
| `user` | `NewClient` then mini-program user information, such as `GetPhoneNumber` |
| `qrcode` | `NewClient` then mini-program codes, URL Scheme, Link and Short Link |
| `subscribe` | `NewClient` then subscription-message sending; shares the mini-program `ConfigProvider` |
| `lbs` | `NewClient(cfg) (API, error)` then Tencent location services, such as geocoding |
| `pay` (nested module) | `NewClient(cfg) (API, error)` then WeChat Pay API v3 — prepay, query, refund, notification. It signs with the merchant certificate and does not use `access_token` |
| `coupon` | `NewClient` then voucher and card features |

Testing hooks: most subpackages offer `NewClientWithDoer` or `NewClientWithGateway`, so HTTP can be injected with `httptest`.

Boundary: **the SDK layer carries no business orchestration.** `access_token` caching, whether in memory or Redis, is the application layer's job, and each subpackage's API takes the `access_token` string directly.

## Design constraints (the root and each subpackage's doc.go are the source of truth)

- Credentials, hosts and timeouts are **injected by the caller** through each subpackage's `Config` or `ConfigProvider`. No viper, no environment reads, no `log.Fatal`, no package-level singletons.
- A `NewClient`-style constructor returns an **interface (`API`)** or `(API, error)`; a connection or configuration problem returns an `error`, and the library never calls Fatal.
- Outbound HTTP I/O takes a `context.Context`. A non-2xx response has its status checked before any JSON parsing (`common.HTTPStatusError`).
- Multi-package library: a subpackage's API is documented only in that subpackage's `doc.go`. The root README lists the subpackages one line each and does not expand the field tables.

## Rules for changing this library

- File boundaries (one file, one job): `config.go` holds Config, options, validation and redaction; `client.go` holds only the Client, the `NewClient*` constructors, the `API` interface and the internal transport helpers. Exported business methods always go in a feature file (`subscribe.go`, `session.go`, `order.go` and so on) and never in `client.go`. Request and response types and path constants live in the feature file of the method that owns them, directly above it, rather than being collected into a `types.go` or `paths.go`.
- A breaking change to the public API takes `CHANGELOG.md` plus a major version. A behaviour change — the HTTP body limit, error classification, a path constant — goes in the CHANGELOG, and then **ask the maintainer to tag**. Do not touch the application side's `go.mod` and do not add a `replace`.
- When changing `go-httplib` or the shared `common`, grep the callers and the subpackage tests first.
- The README has exactly four sections (Install / Quick start / Examples / License). The Quick start shows how an application actually calls the library and must contain no test scaffolding (no `httptest`, no fake server, no recorder); `example_test.go` carries the compiled proof, and the two no longer have to match word for word. Every exported identifier carries English godoc. For a multi-package library this applies to the root README and each subpackage README.
- Unit tests: `httptest` plus `NewClientWithDoer`, covering non-2xx and the body limit. The work is not done until `go test ./...` passes.
- Every exported identifier carries English godoc; a path constant mirroring an official API includes its documentation URL where useful.

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [CONTRIBUTING.md](CONTRIBUTING.md)
