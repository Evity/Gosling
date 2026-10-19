# Gosling Learning Workspace API

## 概述

学习工作台 API 与游戏 API 运行在同一个 Go 服务中。默认 Base URL 为：

```
http://localhost:8080/api/v1
```

默认使用本地 JSON 文件和本地上传目录持久化工作台状态：`GOSLING_DATA_DIR/platform.json` 与 `GOSLING_DATA_DIR/uploads/`。默认 `GOSLING_DATA_DIR=data`。该实现面向单进程、单写者的学习和演示场景。

公开端点为 `GET /health`、`GET /metrics` 和 `GET /api/v1/platform/meta`。设置 `GOSLING_ADMIN_TOKEN` 后，其他受保护的 `/api/v1` 请求都必须带：

```http
Authorization: Bearer <GOSLING_ADMIN_TOKEN>
```

Admin token 是共享工作台的访问控制。它不是 Supabase 用户身份，也不替代 Supabase Auth 和 RLS。Stripe webhook 使用签名认证，不使用这个 token。写请求提供 `Origin` 时会检查来源；允许配置的 `GOSLING_APP_URL` 以及 loopback origin。

## Demo 与 Live

所有平台动作都要求 `mode` 为 `demo` 或 `live`。Demo 不发出外部请求，不需要凭据，并返回确定的样例数据。Live 只有在 `GOSLING_ALLOW_LIVE=true` 时才会执行；非 loopback 监听地址同时要求 `GOSLING_ADMIN_TOKEN` 至少 16 个字符。缺少 provider 环境变量时返回 `not_configured`。

GitHub 的 releases 读取动作可以访问公开仓库，即使没有 `GITHUB_TOKEN`；未配置时，集成目录会将该 provider 标记为 `public`。其他 live 动作仍需要目录返回的 `required_env`。

## 认证会话

### Demo 登录

```http
POST /api/v1/platform/auth/login
Content-Type: application/json

{"mode":"demo","email":"learner@example.test","password":"demo-password"}
```

成功响应为 `200 OK`，服务设置 HttpOnly、SameSite=Lax 的 `gosling_supabase_session` cookie：

```json
{
  "authenticated": true,
  "mode": "demo",
  "user": {"id": "demo-user", "email": "learner@example.test"},
  "expires_at": "2026-10-02T12:00:00Z"
}
```

Demo 会话有效期为一小时。服务端保存会话和外部 token，响应不会返回 access token 或 refresh token。Demo 登录失败返回 `401` 和 `{"code":"INVALID_CREDENTIALS","message":"invalid demo credentials"}`。

Live 会话有效期为上游 access token 的 `expires_in` 秒数，最长 24 小时，不支持 refresh 自动续期。缺少或非正上游有效期返回 `502 AUTHENTICATION_FAILED`，不会创建延长有效期的本地会话。到达 `expires_at` 即失效。最多保存 1024 个有效会话；清理过期项后仍满时返回 `503 SESSION_CAPACITY_REACHED`，已有有效会话保留。生成会话 ID 失败返回 `503 SESSION_ID_UNAVAILABLE`。

### 会话查询和退出

```http
GET /api/v1/platform/auth/session
POST /api/v1/platform/auth/logout
```

浏览器会自动携带 cookie；命令行客户端应保存 cookie，例如 `curl -c cookies.txt -b cookies.txt`。`GET /session` 未登录时返回 `200`、`authenticated:false`。Live 登录使用同一登录端点的 `mode:live`，由 Supabase password grant 完成，并且仍只在 `GOSLING_ALLOW_LIVE=true` 时可用。Supabase live 数据动作需要当前会话中的用户 JWT，或服务端配置的 `SUPABASE_ACCESS_TOKEN`。

退出请求使用 `Content-Type: application/json` 和 `{}` 请求体。退出总是先清除本地会话与 cookie；远程退出失败返回 `502 REMOTE_LOGOUT_FAILED`，表示远程撤销未获确认，本地旧 cookie 已不可用于该会话。没有会话的重复退出返回 `200`、`authenticated:false`。

## 工作台元数据和集成

### `GET /platform/meta`

无需工作台访问 token。返回当前开关和存储模式：

```json
{"allow_live":false,"auth_required":false,"persistence":"json_file","game_storage":"memory"}
```

`auth_required:true` 表示配置了 `GOSLING_ADMIN_TOKEN`。

### `GET /platform/integrations`

返回集成目录。当前目录包含 19 个 provider 的代表性动作：GitHub releases、Shopify products、Stripe balance、Supabase Auth/records/storage、IGDB games、TMDB popular、YouTube search、Notion search、Resend email、Slack notify、Discord notify、Twilio account、Cloudinary resources、OpenAI summarize、Google Calendar events、Google Drive files、S3 objects、Cloudflare R2 objects 和 PayPal sandbox token。每个 provider 的响应包含 `required_env`、`missing_env`、`configuration` 和 `actions`；这里的动作是学习工作台的代表性封装，不是对应平台的完整 API。

### `POST /platform/integrations/:provider/run`

请求体：

```json
{
  "action":"releases",
  "mode":"demo",
  "input":{"repo":"golang/go"},
  "idempotency_key":"optional-key"
}
```

路径中的 `:provider` 决定 provider；`provider` 字段即使存在也会被路径覆盖。成功响应为 `200 OK`：

```json
{
  "id":"run-…",
  "provider":"github",
  "action":"releases",
  "mode":"demo",
  "status":"succeeded",
  "started_at":"2026-10-02T00:00:00Z",
  "duration_ms":0,
  "summary":"demo: github/releases",
  "items":[{"id":"demo-releases","title":"GitHub demo result","subtitle":"sample data","url":""}],
  "text":"",
  "error":""
}
```

失败动作也会写入执行记录，并返回对应错误码。`POST /platform/notifications` 是 Resend、Slack、Discord 的便捷入口；`POST /platform/ai/summarize` 是 OpenAI summarize 的便捷入口。Demo 下邮件和通知只返回 accepted，不发送消息。

### `GET /platform/runs`

返回执行记录。文件存储最多保留最近 300 条记录；`GET /platform/overview` 返回商品、订单、执行、provider 数量、已支付收入汇总和最近 10 条执行记录。

## 商品、订单和支付

金额使用最小货币单位，不能使用浮点金额。商品支持 `USD`、`EUR`、`GBP`，`mode` 为 `demo` 或 `live`。首次创建数据目录时会写入三个 Demo 商品：

| ID | 商品 | 金额 | 货币 |
|---|---|---:|---|
| `demo-stardew` | Stardew Valley | 1499 | USD |
| `demo-hades` | Hades | 2499 | USD |
| `demo-celeste` | Celeste | 1999 | EUR |

```http
GET /api/v1/platform/products
POST /api/v1/platform/products
Content-Type: application/json

{"title":"Demo course","description":"Learning item","amount_minor":999,"currency":"USD","stock":10,"mode":"demo"}
```

创建订单会校验商品模式、货币和库存，并立即扣减库存：

```http
POST /api/v1/platform/orders
Content-Type: application/json

{"mode":"demo","items":[{"product_id":"demo-stardew","quantity":1}]}
```

Demo 订单使用 `POST /platform/orders/:id/demo-pay` 标记为 `paid`。Live 订单使用 `POST /platform/orders/:id/checkout` 创建 Stripe Checkout Session；该 POST 请求使用 `Content-Type: application/json` 和 `{}` 请求体。该流程只接受 `sk_test_` 或 `rk_test_`，响应中的 `environment` 为 `test`。Webhook 地址为：

```http
POST /api/v1/platform/webhooks/stripe
Stripe-Signature: t=<unix-seconds>,v1=<hex-signature>
Content-Type: application/json
```

Stripe webhook 路由使用签名作为请求认证，不经过工作台 Admin token 中间件。Webhook 必须使用 `STRIPE_WEBHOOK_SECRET` 验签，时间窗口为 ±5 分钟，只接受 test event。按 Stripe event ID 去重；重复事件返回 `{"accepted":false}`，不会重复应用支付。当前实现覆盖一次性测试 Checkout 和签名 webhook 幂等处理，不代表订阅、退款或完整生产支付流程。

Shopify 导入使用 `POST /platform/import/shopify`，请求体为 `{"mode":"demo"}` 或 `{"mode":"live"}`。Live 读取商店 GraphQL API 的首 10 个商品并写入本地产品列表，不是全量同步。

## Supabase、文件和活动记录

Supabase 的配置和 SQL 初始化说明见 [`docs/setup/supabase.md`](../setup/supabase.md)。服务只使用 `SUPABASE_PUBLISHABLE_KEY` 和用户 JWT，不支持 `service_role` key；`docs/setup/supabase.sql` 不会自动执行到用户的云项目。

```http
POST /api/v1/platform/files
Content-Type: multipart/form-data

file=@notes.txt
```

文件接口包括 `GET /platform/files`、`POST /platform/files` 和 `GET /platform/files/:id`。本地上传单文件上限为 8 MiB。Supabase provider 的动作则是 `profile`、`list_records`、`create_record`、`list_files` 和 `upload_text`；所有 Live Supabase 动作都需要会话中的用户 JWT，或服务端配置的 `SUPABASE_ACCESS_TOKEN`。

上传文件使用 multipart 表单：

```bash
curl -fsS -F 'file=@notes.txt' \
  http://localhost:8080/api/v1/platform/files
```

## 错误码

平台动作和商品/订单接口返回统一结构：`{"code":"...","message":"..."}`。

| HTTP | `code` | 含义 |
|---:|---|---|
| 400 | `invalid_input` | JSON、mode、字段或动作输入无效 |
| 404 | `not_found` | provider、动作、商品、订单或文件不存在 |
| 409 | `conflict` | 库存、模式、货币、订单或支付状态冲突 |
| 401 | `unauthorized` | 外部身份或共享访问未通过 |
| 403 | `live_disabled` | 未开启 `GOSLING_ALLOW_LIVE` |
| 502 | `not_configured` | provider、Stripe 或 Supabase 配置不完整 |
| 504 | `timeout` | 外部请求超时 |
| 502 | `upstream_error` | 外部 provider 请求失败 |

其他边界：

- 缺少或错误的 Admin token 返回 `401 UNAUTHORIZED`。
- 不允许的跨域写请求返回 `403 ORIGIN_REJECTED`。
- 非 JSON 写请求返回 `415 UNSUPPORTED_MEDIA_TYPE`；文件上传使用 multipart。
- 认证登录使用自己的响应：无效请求 `400`，错误 Demo 凭据 `401`（`INVALID_CREDENTIALS`），Live 关闭 `403`，provider 未配置 `503`。
- 文件过大或无效返回 `400 INVALID_REQUEST`；文件存储故障返回 `500 STORAGE_ERROR`。

服务启动时会打开并解析 `GOSLING_DATA_DIR/platform.json`。如果 JSON 损坏、schema 版本不支持或目录无法创建，启动会失败并记录 `Initialize learning workspace` 错误；不会自动覆盖或修复已有数据。日志只记录通用请求/存储错误，不记录 Authorization、cookie、API key、密码或上游响应正文。

## 手动验收

在没有任何 provider 凭据的情况下：

```bash
curl -fsS http://localhost:8080/health
curl -fsS http://localhost:8080/api/v1/platform/meta
curl -fsS http://localhost:8080/api/v1/platform/integrations
curl -fsS -c cookies.txt -H 'Content-Type: application/json' \
  -d '{"mode":"demo","email":"learner@example.test","password":"demo-password"}' \
  http://localhost:8080/api/v1/platform/auth/login
curl -fsS -b cookies.txt http://localhost:8080/api/v1/platform/products
curl -fsS -b cookies.txt -H 'Content-Type: application/json' \
  -d '{"provider":"github","action":"releases","mode":"demo","input":{"repo":"golang/go"}}' \
  http://localhost:8080/api/v1/platform/integrations/github/run
```

若设置了 `GOSLING_ADMIN_TOKEN`，为以上受保护请求追加 `-H "Authorization: Bearer $GOSLING_ADMIN_TOKEN"`。这些命令只验证本地 Demo 和路由行为；没有真实第三方凭据时，不宣称已验证真实 SaaS 账号调用。
