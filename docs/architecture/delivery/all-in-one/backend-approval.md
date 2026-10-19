# All-in-one backend approval review

这是对 `backend-final-review.md` 中两项 REQUEST CHANGES 的定向复审。复审只读，未修改业务代码；前次 REQUEST CHANGES 报告保留不变。

## Code Review Summary

**Files Reviewed:** 51 个后端、运行时和本次回归边界文件
**Total Issues:** 0

### By Severity

- CRITICAL: 0
- HIGH: 0
- MEDIUM: 0
- LOW: 0

### Recommendation

**APPROVE**（针对本次两项修复）

## 修复复核

### live 订单开关

`internal/application/service/platform_orders.go:57-63` 在解析 mode 后立即拒绝 `platform.Live` 且 `allowLive=false` 的订单创建。检查发生在读取商品和调用 Store 之前，因此已持久化 live 商品不会被扣库存。新增 `TestExistingLiveProductCannotOrderWhenLiveDisabled` 覆盖了该边界。

### 无体 DELETE

`internal/infrastructure/interfaces/rest/learning_access.go:26-37` 继续先执行 Admin token 和 Origin 检查；仅当方法为 DELETE 且 `ContentLength == 0` 时跳过媒体类型要求。带 body 的 DELETE 以及其他非 GET/HEAD 写请求仍必须使用 JSON，multipart 仍只对文件上传路径放行。新增 `TestEmptyDeleteStillChecksOrigin` 同时验证了无 Origin 的 204 和恶意 Origin 的 403。

## Regression evidence

修复前的 failing-first 证据保留在：

- `evidence/live-order-regression-red.txt`：订单创建返回 nil error，预期 `live disabled`。
- `evidence/delete-regression-red.txt`：空体 DELETE 返回 415，预期 204。

修复后的边界证据在 `evidence/boundaries-green.txt`，并由本次复跑确认：

```text
GOTOOLCHAIN=go1.26.4 go test ./internal/application/service ./internal/infrastructure/interfaces/rest
ok   GList/internal/application/service
ok   GList/internal/infrastructure/interfaces/rest

GOTOOLCHAIN=go1.26.4 go test -race ./internal/application/service ./internal/infrastructure/interfaces/rest
ok   GList/internal/application/service
ok   GList/internal/infrastructure/interfaces/rest

GOTOOLCHAIN=go1.26.4 go vet ./internal/application/service ./internal/infrastructure/interfaces/rest
PASS

GOTOOLCHAIN=go1.26.4 go build ./...
PASS

GOTOOLCHAIN=go1.26.4 go test ./internal/application/service ./internal/infrastructure/client/stripelearning ./internal/infrastructure/persistence/platformfile ./internal/infrastructure/client/connectors ./internal/infrastructure/client/supabaselearning ./internal/infrastructure/interfaces/rest ./internal/app ./internal/infrastructure/config ./internal/infrastructure/persistence/localfiles
PASS（全部相关包）

GOTOOLCHAIN=go1.26.4 golangci-lint run ./internal/application/service/... ./internal/infrastructure/client/... ./internal/infrastructure/persistence/platformfile/... ./internal/infrastructure/persistence/localfiles/... ./internal/infrastructure/interfaces/rest/... ./internal/app/... ./internal/infrastructure/config/...
0 issues
```

Docker 网络和镜像构建不作为本次批准的成功依据；`.dockerignore` 已排除 `.codegraph` 等运行锁目录以避免构建上下文竞争。没有使用真实 Stripe、Supabase、Shopify 凭据，也没有创建远程资源或真实付款。

## Review binding

- Git HEAD：`a16e4fee52cf44cf6a974e605e68f47c8f98249b`
- HEAD 未变化；复审绑定该 HEAD 加当前未提交工作树。批准范围不包含把其他未提交改动视为已提交。
- 审查日期：2026-10-03（Asia/Shanghai）
- 51 个实际相关文件按下列顺序执行 `sha256sum`，对输出再执行 `sha256sum`，清单聚合 SHA-256：`6671e778a121822cb0875c2fd9df6cab3247af3eaf33afb174d3f67274fbf04e`

```text
11a7f04b83e43840b4fc7c5859e346a7d11edfe14500fc7b5d448ba98c48a7d5  cmd/main.go
65eef6483521fb82ae8c4d86f048ec063b6e398627a08e6a142665a4ffbe58eb  Dockerfile
178d3fc4abf65cc920af606de135a5dbf970b48a197a331302cc97a12b94ed38  docker-compose.learning.yml
553007fde8b97da3cf1a8bb24d3b8e7afdefbb8d2b85ad12937461c1737ec453  .dockerignore
8620dd19774e481b8aa2f60e0889d4e05c726f88c41c9fec68ab03bb1e7beb1c  internal/app/app.go
762a97d8625849ae4bbed5b614ebea9542f99979bffbb0c0cf7786f45deb7c75  internal/app/learning.go
463b44fee82ae2c3ac2d217bcf077260bf411bea1ed33f2aca11bc15a0876170  internal/app/router.go
b0beb6099c9959b832cb84fdff62a757654024ab96f48c54b2ca21eba0f0ce8d  internal/application/assembler/file_assembler.go
7c4390dd373992b6f271a58aa5ccc27aa61bff0332b3fbe45d5ef2b1e0f11d22  internal/application/assembler/platform.go
e7cd86cc86d350bb707451c4d230749d86d7f80d867f570964b79abddc1756ab  internal/application/dto/platform.go
85da66f4cdf35a4c7220153583763fe9c0e84bb385704b3a6eb78dca6a9d3977  internal/application/platformfiles/service.go
2d17d3d4f26a2b0a77c87953cf8becd914ed02e4af0de7f93c7e573e9f6498ee  internal/application/service/platform.go
ef9004a97739390951b023d22028910becffb0eee2e245a03ccc5fc9412c9474  internal/application/service/platform_orders.go
cfdb81ec673d57283db4229e868cef3cf090c44ee8ed558cd9dc6df3d4621189  internal/application/service/platform_orders_test.go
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
a7cc5660d9b5e41d27daa9e41c8414a3595f254675e15374862403040d5b94f0  internal/infrastructure/config/learning.go
b001b5275197243d66a385f6b6fec226579ad60764b23ca5ec395ff1fa923d2e  internal/infrastructure/interfaces/rest/files_handler.go
14aeab6b5a2ecde3d773e3dcd628dda25e7181b3110b52317323c3de40001077  internal/infrastructure/interfaces/rest/game_handler.go
5a05450a33670194842ec2dcb4a8d397133dbcd1bab2727d38ae500d38074a48  internal/infrastructure/interfaces/rest/learning_access.go
dc9a8b4bf60d35cc2dcac46cd21851e7080392d01b776eece640bb87ee9cac42  internal/infrastructure/interfaces/rest/learning_access_test.go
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
