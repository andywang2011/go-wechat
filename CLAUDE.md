# go-wechat AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-wechat`：腾讯 / 微信多产品 SDK（**多子包**，根包 `wechat` 仅 `doc.go` 索引）。
- 依赖 `go-httplib`（HTTP 能力）、`go-logging`（间接）；`pay` 另依赖 `wechatpay-apiv3/wechatpay-go`。
- 消费方：demo-app-api / demo-admin-api 等需小程序登录、订阅消息、支付等能力的应用。
- 已发布 v0.2.0；下一版规划 v0.2.1（AI 脚手架等文档变更不打断 API）。

## Commands

```bash
go build ./... && go test ./...
go doc ./login          # 按子包查 API，优先于读实现
go doc ./common ./pay
```

## API 概览（详见各子包 doc.go / 根 README）

| 子包 | 入口 / 能力 |
|---|---|
| `common` | `FetchAccessToken`（无状态，缓存在应用层）；`HTTPStatusError`、`ReadBody`（响应体上限） |
| `login` | `NewClient(ConfigProvider)` → `Jscode2session` / `CheckSession` / `ResetUserSessionKey` |
| `user` | `NewClient` → 小程序用户信息（如 `GetPhoneNumber`） |
| `qrcode` | `NewClient` → 小程序码、URL Scheme / Link、Short Link |
| `subscribe` | `NewClient` → 订阅消息发送；共享小程序 `ConfigProvider` |
| `lbs` | `NewClient(cfg) (API, error)` → 腾讯位置服务（地理编码等） |
| `pay`（嵌套 module） | `NewClient(cfg) (API, error)` → 微信支付 API v3（预下单、查单、退款、通知）；商户证书签名，不走 `access_token` |
| `coupon` | `NewClient` → 卡券相关（保留/扩展中） |

测试钩子：多数子包提供 `NewClientWithDoer` / `NewClientWithGateway`，便于 `httptest` 注入 HTTP。

边界：**SDK 层无业务编排**；`access_token` 缓存（内存/Redis）由应用层自行缓存，各子包 API 直接接收 `access_token` 字符串。

## 设计约束（根与各子包 doc.go 为事实源）

- 凭证、Host、超时由各子包 `Config` / `ConfigProvider` **调用方注入**；无 viper、不读环境变量、无 `log.Fatal`、无包级单例。
- `NewClient` 类构造返回 **interface（API）** 或 `(API, error)`；连接/配置错误返回 `error`，库内不 Fatal。
- 对外 HTTP I/O 带 `context.Context`；非 2xx 先检状态码再解析 JSON（`common.HTTPStatusError`）。
- 多子包库：子包 API 只写在该子包 `doc.go`；根 README 仅一行列出子包，不展开字段表。

## 改库规则
- 文件边界（详见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md) “File boundaries”）：`config.go` 放 Config/选项/校验/脱敏；`client.go` 只放 Client、`NewClient*`、`API` 接口、内部传输 helper；导出的业务方法一律放功能文件（`subscribe.go`、`session.go`、`order.go` …），不得写进 `client.go`。入参/出参类型与路径常量写在所属方法的功能文件里（方法上方），不要集中到 `types.go` / `paths.go`。

- 公共 API 破坏性变更 → `CHANGELOG.md` + major；行为变更（HTTP 体上限、错误分类、路径常量）→ CHANGELOG + **提醒人打 tag**；不碰应用侧 `go.mod`、不加 `replace`。
- 改 `go-httplib` / 共享 `common` 时先 `grep` 调用方与子包测试。
- README 仅四段（Install / Quick start / Examples / License）；Quick start 与根或子包 `example_test.go` 的 `Example*` 逐字一致。
- 单测：`httptest` + `NewClientWithDoer`；覆盖 non2xx、体上限；`go test ./...` 通过才算完。
- 导出标识符英文 godoc；路径常量附官方文档 URL（按需）。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)