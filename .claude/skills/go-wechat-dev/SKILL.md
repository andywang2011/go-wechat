---
name: go-wechat-dev
description: >-
  Modify, extend, or fix the go-wechat multi-package SDK (common, login, user,
  qrcode, subscribe, lbs, pay, coupon). Use when changing go-wechat itself or
  fixing SDK defects. Not for wiring WeChat in demo-* apps (that is app-layer
  work).
---

# go-wechat 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- 多子包：动哪个能力就改对应子包 + 其子包 `doc.go`；根 `doc.go` 仅维护子包列表与全局约束。
- Config / ConfigProvider 注入；无 viper / env / Fatal / 单例；IO 带 `context.Context`。
- `NewClient` → interface 或 `(API, error)`；提供 `NewClientWithDoer`（或 pay 的 Gateway 钩子）供 httptest。
- `access_token` 缓存在应用层，勿在 SDK 内藏 Redis。
- 公共 API 破坏 → CHANGELOG + major；提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读目标子包 [doc.go](../../../doc.go) 与 `go doc ./<subpackage>`。
2. 实现 + 单测（`httptest` + `WithDoer`；non2xx、`common.ReadBody` 边界）。
3. 同步子包/根 `doc.go`、`example_test.go`、根 README Quick start（若变动）、`CHANGELOG.md`。
4. `go build ./... && go test ./...`。
5. 提醒打 tag；若改 `common` 或依赖版本，列出受影响子包。

## Done checklist

- [ ] 未在库内读环境变量或 Fatal
- [ ] 新导出符号有英文 godoc；官方 API 路径有 Doc URL（按需）
- [ ] non2xx / 体上限有用例覆盖
- [ ] CHANGELOG / example 已同步；已提醒打 tag