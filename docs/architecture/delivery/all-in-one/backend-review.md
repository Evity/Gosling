# All-in-one backend code review

只读审查范围：`domain/platform`、应用编排、JSON 持久化、外部 connectors、Stripe、Supabase、local files、REST、启动配置和学习版 Docker。当前报告是对工作区最终审查 stamp 的结果。

## Code Review Summary

**Files Reviewed:** 27 个后端/运行时文件（见 SHA-256 清单）

**Total Issues:** 1

### By Severity

- CRITICAL: 0
- HIGH: 0
- MEDIUM: 1
- LOW: 0

### Recommendation

**REQUEST CHANGES**，修复下列导入执行记录状态问题后再批准。

## Issue

### [MEDIUM] Shopify 导入在本地写入失败时已经记录为 succeeded

文件：`internal/application/service/platform_runs.go:105-121`

外部 Shopify 动作成功后，代码先在第 115 行写入 `Status: "succeeded"` 的执行记录，之后才在第 119 行调用 `ImportProducts`。当 JSON 文件写入失败、磁盘满或导入校验失败时，接口会返回错误，但 `GET /platform/runs` 永久显示该 Shopify run 成功，活动记录与实际结果相反，排障和重试也会被误导。

修复：只有 `ImportProducts` 成功后才保存 succeeded 记录；或者先保存 pending，再在导入成功/失败路径更新为 succeeded/failed。保存失败必须保持明确错误，不能留下成功状态。补充一个让 `ImportProducts` 返回错误的 fixture，断言执行记录不是 succeeded。

## 已复核且通过的跨层链路

- Stripe 币种现在统一为大写，真实 adapter → service → file Store 的 paid/expired/async-failure fixture 通过；未付款 `checkout.session.completed` 保持 ignored，不会错误写入 paid。
- Shopify live 查询现在从 `shop { currencyCode }` 读取商店币种，并拒绝不支持的币种；请求 fixture 已检查不再查询 `Product.currencyCode`。
- overview 的 `Revenue` 已初始化为空数组，空收入响应为 `[]`。
- Store 订单预留、幂等 payment event、取消恢复库存和原子 JSON 替换链路通过现有测试。
- 文件上传的名称/路径/8 MiB 边界、Supabase live JWT header/RLS 路径、Admin token/origin/content-type 边界、外部响应大小限制和 Stripe test-key 限制未发现阻塞问题。

## Verification

审查范围测试通过：

```text
GOTOOLCHAIN=go1.26.4 go test ./internal/application/service ./internal/infrastructure/client/stripelearning ./internal/infrastructure/persistence/platformfile ./internal/infrastructure/client/connectors ./internal/infrastructure/client/supabaselearning ./internal/infrastructure/interfaces/rest
ok  GList/internal/application/service
ok  GList/internal/infrastructure/client/stripelearning
ok  GList/internal/infrastructure/persistence/platformfile
ok  GList/internal/infrastructure/client/connectors
ok  GList/internal/infrastructure/client/supabaselearning
ok  GList/internal/infrastructure/interfaces/rest
```

未使用真实云凭据、Stripe 真实付款或远程 Supabase/Shopify 项目；live 连接器审查依靠本地 HTTP fixtures 和静态跨层检查。

## Review binding

- Git HEAD：`a16e4fee52cf44cf6a974e605e68f47c8f98249b`
- 审查时间：2026-10-02（Asia/Shanghai）
- 下列文件按列出顺序执行 `sha256sum`，再对输出执行 `sha256sum`，得到清单聚合 SHA-256：`c1f7059871b1aa64e736a58ae94c63e9368e76b71e5bdbeb0c5ab1e16aaf2b42`

```text
522bb9eb50edf74181fad31e5acff2fb2c59fec1eeb8fc0ffd9289e5d100b94e  internal/domain/platform/model.go
cdf46abcc7ba41241a35fc0e4476b3c528bb39721f91819d9096f59a2cf14e38  internal/domain/platform/ports.go
2d17d3d4f26a2b0a77c87953cf8becd914ed02e4af0de7f93c7e573e9f6498ee  internal/application/service/platform.go
52fd0cb2e887a497afbf6407c032954f6150f9540965458df085a2b046743c7c  internal/application/service/platform_orders.go
4407c360c2d7891de852da1ba0e09739c8ac39d044f8be9fcd44c12d6f6069c4  internal/application/service/platform_payments.go
3b13273aeccb4ea5243e080beee6309ed0ca50e3cb18a7a734902d9481c7d2f9  internal/application/service/platform_runs.go
6761ee8511768bcbad0705e6a4b51f0a5d4889780bef5e1a725c3a78e17fdc6e  internal/infrastructure/persistence/platformfile/store.go
9f5a6b2dc17519c841aa4f5cc03eec62eae824a6c3f01322b496000f1739ab8b  internal/infrastructure/persistence/platformfile/persistence.go
68d5ccafce4e28ca29a63a34c9dbf3623b4ea934096fa8ad65a70452ef8bf95c  internal/infrastructure/persistence/platformfile/orders.go
6f0790bb905e6f4b4e2f6c054933ae90e15c78893fe72db31b22db39fb99e7e6  internal/infrastructure/persistence/platformfile/payments.go
72d96c38fb4ccf02ec3e81f5eb3c9644939178251c838180bd4843e71ae8227f  internal/infrastructure/client/connectors/catalog.go
a6fcd5a1277d72c216cb1c2308f5e04278e76f06a8b47c96cc7785e64dfc1db5  internal/infrastructure/client/connectors/catalog_live.go
f619285df81301c06a07b182fde5fce9eea2b9b40756c91f1728a208b88d9b22  internal/infrastructure/client/connectors/execute.go
70014409ae81afe93970a5a730696eac7f2d70fa8e218fdc63265b0e32d8d4ea  internal/infrastructure/client/connectors/http.go
7c371b506269d682b822f09eba59f3203f8406418c51dbc8c8d58699a22c11ba  internal/infrastructure/client/connectors/misc.go
bc0336722cc71fd1a4811b3aebec539694ef28aff3039297a16f2b0ee30055ab  internal/infrastructure/client/connectors/objects.go
433d14f330317ca834e50005bc79a2d774ab00da4ae8f715801ccd020e6067fe  internal/infrastructure/client/stripelearning/stripe.go
2daa4b235235aac3d409189151eac2a63d2ccfc8b62ef2541a08805289a8e794  internal/infrastructure/client/supabaselearning/client.go
252660d87ae1ca636da4dc7c519e3879ac2031e64fc2adebc372a3d8b9f882d3  internal/infrastructure/client/supabaselearning/actions.go
c4fb7f1d40972da6eed418f9faab181484e1680dac8d718a235305ef590d8c9c  internal/infrastructure/interfaces/rest/platform.go
cdca94428738fa151da3afa4b8d001da18b63ac71c527a0c3daadc9b5f8410d4  internal/infrastructure/interfaces/rest/learning_access.go
b001b5275197243d66a385f6b6fec226579ad60764b23ca5ec395ff1fa923d2e  internal/infrastructure/interfaces/rest/files_handler.go
a7506ca43fcde9f0182476051842cb78f6b11d80cef741b027c61b7aba493c  internal/infrastructure/interfaces/rest/supabase_auth.go
762a97d8625849ae4bbed5b614ebea9542f99979bffbb0c0cf7786f45deb7c75  internal/app/learning.go
463b44fee82ae2c3ac2d217bcf077260bf411bea1ed33f2aca11bc15a0876170  internal/app/router.go
a7cc5660d9b5e41d27daa9e41c8414a3595f254675e153748624030d5b94f0  internal/infrastructure/config/learning.go
68c0dacdcfee71f5f9458ede0e6ecf4cfd0e7f5f21cbe2702e4adf2b4fdd9dad  internal/infrastructure/persistence/localfiles/store.go
65eef6483521fb82ae8c4d86f048ec063b6e398627a08e6a142665a4ffbe58eb  Dockerfile
178d3fc4abf65cc920af606de135a5dbf970b48a197a331302cc97a12b94ed38  docker-compose.learning.yml
```
