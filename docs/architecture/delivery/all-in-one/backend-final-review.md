# All-in-one backend final review

只读最终复审范围：Stripe gateway → application service → JSON store，Supabase live 请求与路径隔离，Shopify 导入执行记录，订单库存与支付状态，local file store，REST 路由与访问控制，启动配置及学习版 Docker。审查以当前工作树为准；没有修改业务代码。

## Code Review Summary

**Files Reviewed:** 48 个后端及运行时相关源文件（完整 SHA-256 清单见本文末尾）
**Total Issues:** 2

### By Severity

- CRITICAL: 0
- HIGH: 1
- MEDIUM: 1
- LOW: 0

### Recommendation

**REQUEST CHANGES**

## Issues

### [HIGH] `CreateOrder` 没有执行 live 开关检查

File: `internal/application/service/platform_orders.go:56-64`

`CreateOrder` 解析出 `platform.Live` 后直接读取商品并创建订单；同一服务中的 `SaveProduct`、`Run`、`ImportShopify` 和 `Checkout` 都检查 `s.allowLive`，但这里没有检查。只要 JSON store 中存在一个 live 商品（例如先以 `GOSLING_ALLOW_LIVE=true` 创建后重启为 false），`GOSLING_ALLOW_LIVE=false` 时仍可通过 `POST /api/v1/platform/orders` 创建 live 订单并立即扣减库存。这样绕过了文档和 ADR 声明的 live 总开关，也会让关闭 live 后的库存持续被保留。

修复：在 `parseMode` 成功后立即执行 `if mode == platform.Live && !s.allowLive { return ..., platform.ErrLiveDisabled }`，并增加 HTTP/service 回归用例，覆盖已持久化 live 商品在开关关闭后的订单创建必须返回 403 且库存不变。不能只依赖前端隐藏 live 选项。

### [MEDIUM] 访问中间件阻断了文档承诺的无请求体 DELETE

File: `internal/infrastructure/interfaces/rest/learning_access.go:26-35`

`LearningAccess` 对所有非 GET/HEAD 方法强制要求 `Content-Type: application/json`。现有 `DELETE /api/v1/games/{id}` handler 不读取请求体，`docs/api/games.md:184-196` 也没有声明请求体或 JSON Content-Type；标准的 `curl -X DELETE URL` 因而在到达 handler 前收到 415。前端主动加了 JSON header 只能掩盖这个 REST contract 回归，不能修复其他客户端。

修复：对无体 DELETE 放行缺失 Content-Type（仍保留 Origin/Admin token 检查），或明确把 DELETE 改成带 `{}` 的 JSON 合约并同步 API 文档、客户端和测试。建议按现有 handler 保持无体 DELETE，并增加一条真实路由测试。

## 已复核且通过

- 前次唯一问题已修复：`ImportShopify` 在 `ImportProducts` 成功前不会写入 `succeeded` 执行记录；导入失败记录为 `failed`，保存失败向调用方返回错误。
- Stripe gateway 只接受 `sk_test_`/`rk_test_`，Checkout 使用整数最小货币单位和稳定 Idempotency-Key；Webhook 验证原始 body、±5 分钟签名窗口、test event、订单/intent/session/金额/币种绑定，并覆盖 paid、zero no-payment-required、expired、async-payment-failed 与重复 event。
- JSON store 在 reserve、订单库存扣减、取消恢复、支付幂等和原子临时文件替换失败时回滚内存状态；启动遇到损坏 JSON、未知 schema 或目录写入失败会失败退出，不覆盖已有数据。
- Shopify live 查询使用 `shop.currencyCode`，金额解析拒绝负数、超过两位小数和溢出，并只导入首 10 条结果。
- Supabase live 请求使用 publishable key 和当前 JWT 的 `apikey`/`Authorization` header；Storage path 经过路径约束并按 JWT subject 限定前缀；demo session 不会发出 live 请求；public HTTP URL 被拒绝且响应有大小上限。
- 文件名、路径、8 MiB 上限、临时文件权限、随机 ID、下载 attachment/nosniff 和跨层错误映射已核对。
- REST webhook 保留原始 body 并公开签名路由；其余 API 访问控制、Origin 检查、JSON 解析和错误码映射链路清晰。当前复审未发现凭据写入响应、上游响应正文泄漏或明显 SSRF 绕过。

## Verification

执行：

```text
GOTOOLCHAIN=go1.26.4 go test ./internal/application/service ./internal/infrastructure/client/stripelearning ./internal/infrastructure/persistence/platformfile ./internal/infrastructure/client/connectors ./internal/infrastructure/client/supabaselearning ./internal/infrastructure/interfaces/rest ./internal/app ./internal/infrastructure/config ./internal/infrastructure/persistence/localfiles
PASS（全部相关包）

GOTOOLCHAIN=go1.26.4 golangci-lint run ./internal/application/service/... ./internal/infrastructure/client/... ./internal/infrastructure/persistence/platformfile/... ./internal/infrastructure/persistence/localfiles/... ./internal/infrastructure/interfaces/rest/... ./internal/app/... ./internal/infrastructure/config/...
0 issues
```

静态与 fixture 测试没有替代真实 SaaS 验收：本次没有使用真实 Stripe、Supabase、Shopify 凭据，也没有创建远程资源或真实付款。当前工作树另有未提交修改；旧报告的 commit stamp 不能单独代表本次源码状态。

## Review binding

- Git HEAD：`a16e4fee52cf44cf6a974e605e68f47c8f98249b`
- HEAD 状态：commit 未变化，复审针对该 HEAD 加当前未提交工作树；本报告文件本身不计入源码清单。
- 审查日期：2026-10-03（Asia/Shanghai）
- 48 个相关后端/运行时文件按下列顺序执行 `sha256sum`，对输出再执行 `sha256sum`，清单聚合 SHA-256：`df278239d03527461a6077ca8d13441a0502dffc71ffd7c2612cf25025d58caa`

```text
11a7f04b83e43840b4fc7c5859e346a7d11edfe14500fc7b5d448ba98c48a7d5  cmd/main.go
65eef6483521fb82ae8c4d86f048ec063b6e398627a08e6a142665a4ffbe58eb  Dockerfile
178d3fc4abf65cc920af606de135a5dbf970b48a197a331302cc97a12b94ed38  docker-compose.learning.yml
8620dd19774e481b8aa2f60e0889d4e05c726f88c41c9fec68ab03bb1e7beb1c  internal/app/app.go
762a97d8625849ae4bbed5b614ebea9542f99979bffbb0c0cf7786f45deb7c75  internal/app/learning.go
463b44fee82ae2c3ac2d217bcf077260bf411bea1ed33f2aca11bc15a0876170  internal/app/router.go
b0beb6099c9959b832cb84fdff62a757654024ab96f48c54b2ca21eba0f0ce8d  internal/application/assembler/file_assembler.go
7c4390dd373992b6f271a58aa5ccc27aa61bff0332b3fbe45d5ef2b1e0f11d22  internal/application/assembler/platform.go
e7cd86cc86d350bb707451c4d230749d86d7f80d867f570964b79abddc1756ab  internal/application/dto/platform.go
85da66f4cdf35a4c7220153583763fe9c0e84bb385704b3a6eb78dca6a9d3977  internal/application/platformfiles/service.go
2d17d3d4f26a2b0a77c87953cf8becd914ed02e4af0de7f93c7e573e9f6498ee  internal/application/service/platform.go
52fd0cb2e887a497afbf6407c032954f6150f9540965458df085a2b046743c7c  internal/application/service/platform_orders.go
4407c360c2d7891de852da1ba0e09739c8ac39d044f8be9fcd44c12d6f6069c4  internal/application/service/platform_payments.go
47ff36a0fabebd9ac5a2d715feef13fecb00a3207e1f9e4a4109683e4f786f4f  internal/application/service/platform_runs.go
d5cbc74957add8c7d9ced67b47ffa9bcee3e30180f1826a4005b22465465a84a  internal/domain/platform/files.go
522bb9eb50edf74181fad31e5acff2fb2c59fec1eeb8fc0ffd9289e5d100b94e  internal/domain/platform/model.go
cdf46abcc7ba41241a35fc0e4476b3c528bb39721f91819d9096f59a2cf14e38  internal/domain/platform/ports.go
72d96c38fb4ccf02ec3e81f5eb3c9644939178251c838180bd4843e71ae8227f  internal/infrastructure/client/connectors/catalog.go
a6fcd5a1277d72c216cb1c2308f5e04278e76f06a8b47c96cc7785e64dfc1db5  internal/infrastructure/client/connectors/catalog_live.go
062df314d9454c2c7318ff256290bd5f249647922761dde202ecc23c2f1775e0  internal/infrastructure/client/connectors/constants.go
62c3d6dd18ecdb031876128cc12c9fe3464f3d73a10f49e57facb19448e0c128  internal/infrastructure/client/connectors/demo.go
f619285df81301c06a07b182fde5fce9eea2b9b40756c91f1728a208b88d9b22  internal/infrastructure/client/connectors/execute.go
70014409ae81afe93970a5a730696eac7f2d70fa8e218fdc63265b0e32d8d4ea  internal/infrastructure/client/connectors/http.go
7c371b506269d682b822f09eba59f3203f8406418c51dbc8c8d58699a22c11ba  internal/infrastructure/client/connectors/misc.go
bc0336722cc71fd1a4811b3aebec539694ef28aff3039297a16f2b0ee30055ab  internal/infrastructure/client/connectors/objects.go
ced4b12f52312e20e1fe9bdd0772abcc0428a171c0504c6851af64b8bdb12026  internal/infrastructure/client/connectors/types.go
433d14f330317ca834e50005bc79a2d774ab00da4ae8f715801ccd020e6067fe  internal/infrastructure/client/stripelearning/stripe.go
252660d87ae1ca636da4dc7c519e3879ac2031e64fc2adebc372a3d8b9f882d3  internal/infrastructure/client/supabaselearning/actions.go
2daa4b235235aac3d409189151eac2a63d2ccfc8b62ef2541a08805289a8e794  internal/infrastructure/client/supabaselearning/client.go
0d6e37ce92af73020a36aa164419bb1af48bc267e111ed0256d16eb0d7b337eb  internal/infrastructure/client/supabaselearning/demo.go
3ecf90a8da58b73126f442011611033dede8e02628699f1f3d2087ac89013d8e  internal/infrastructure/client/supabaselearning/token.go
8a3f01cb6ea9da9e151f29cbacc56b2995b72aaa8f59fdf0dd072cbc39b7ceca  internal/infrastructure/config/config.go
a7cc5660d9b5e41d27daa9e41c8414a3595f254675e153748624030d5b94f0  internal/infrastructure/config/learning.go
b001b5275197243d66a385f6b6fec226579ad60764b23ca5ec395ff1fa923d2e  internal/infrastructure/interfaces/rest/files_handler.go
14aeab6b5a2ecde3d773e3dcd628dda25e7181b3110b52317323c3de40001077  internal/infrastructure/interfaces/rest/game_handler.go
cdca94428738fa151da3afa4b8d001da18b63ac71c527a0c3daadc9b5f8410d4  internal/infrastructure/interfaces/rest/learning_access.go
7c7a919427f099f276c0d8b7bc5f0f1ce8ae846ea9ce11b1fa21ed371c2e64b1  internal/infrastructure/interfaces/rest/learning_contract.go
c4fb7f1d40972da6eed418f9faab181484e1680dac8d718a235305ef590d8c9c  internal/infrastructure/interfaces/rest/platform.go
b8c6cc17e826146cc7098eba97c5f3b84169bcf5617039d1114b937f5c419bfb  internal/infrastructure/interfaces/rest/platform_errors.go
8d3ad133d75920b2c5e11840e0946bdd4ecc9c9955e6e27b73e0fc524fdcc063  internal/infrastructure/interfaces/rest/supabase_auth.go
9fa34b22018180d8545cc68dc9e9cd7e79f57d5f7db99e9b32e44393eaa56ae5  internal/infrastructure/observability/http_metrics.go
68c0dacdcfee71f5f9458ede0e6ecf4cfd0e7f5f21cbe2702e4adf2b4fdd9dad  internal/infrastructure/persistence/localfiles/store.go
7dc2a80a9fb14f1765edbc2eab649e03a16e15c2ba2060970f64340b1d618d2b  internal/infrastructure/persistence/platformfile/logs.go
68d5ccafce4e28ca29a63a34c9dbf3623b4ea934096fa8ad65a70452ef8bf95c  internal/infrastructure/persistence/platformfile/orders.go
6f0790bb905e6f4b4e2f6c054933ae90e15c78893fe72db31b22db39fb99e7e6  internal/infrastructure/persistence/platformfile/payments.go
9f5a6b2dc17519c841aa4f5cc03eec62eae824a6c3f01322b496000f1739ab8b  internal/infrastructure/persistence/platformfile/persistence.go
071feec2694054e743d28a849d244eb139f68bc229c4bd6af172566926274ff1  internal/infrastructure/persistence/platformfile/products.go
6761ee8511768bcbad0705e6a4b51f0a5d4889780bef5e1a725c3a78e17fdc6e  internal/infrastructure/persistence/platformfile/store.go
```
