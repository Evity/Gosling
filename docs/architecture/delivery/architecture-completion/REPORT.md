# Gosling 架构完善与复核报告

日期：2026-10-12。范围：已有 all-in-one 学习工作台的认证与支付分层完善。blog 接入已取消。

## 结论

已完成上一轮评审指出的两处分层改造：Supabase 会话策略由应用用例负责，订单支付状态与事件匹配由领域方法负责。现有 19 个 Provider、REST 路径、订单状态和 JSON schema 保持兼容，新增第三方依赖为零。

最终源码通过全量构建、vet、race/shuffle 测试和 lint。本地 HTTP、真实浏览器、独立 QA 与重启持久化检查通过。项目适合本地 API 学习；整体覆盖率、多实例能力和真实云端验收仍有缺口。

## 实现与简化

| 范围 | 本轮结果 | 主要文件 |
| --- | --- | --- |
| 认证端口 | 领域定义 `AuthGateway` 与带类型的会话 context，Supabase 客户端实现端口 | `internal/domain/platform/auth.go`、`internal/infrastructure/client/supabaselearning/client.go` |
| 认证应用用例 | 登录、Demo/Live 策略、过期、容量、随机 ID、退出与并发保护集中管理；时钟与 ID 生成器可注入 | `internal/application/platformauth/service.go` |
| 认证传输 | REST 绑定输入、设置 cookie、映射错误，经 assembler 输出安全 DTO；移除 handler 的会话 map 与具体客户端依赖 | `internal/infrastructure/interfaces/rest/supabase_auth.go`、`internal/application/{dto,assembler}/auth.go` |
| 支付领域 | `ReserveCheckout`、`AttachCheckout`、`PayDemo`、`Cancel`、`ApplyPayment` 决定状态转换及金额/币种/订单/intent/session/test-mode 匹配 | `internal/domain/platform/order.go` |
| 事务存储 | JSON store 保留锁、去重、库存恢复、原子持久化和失败回滚，调用领域方法；删除未使用的 `intentFor` | `internal/infrastructure/persistence/platformfile/{store,payments,persistence}.go` |
| 分层约束 | AST 回归测试阻止 domain 向外层依赖、application 依赖 infrastructure、认证 REST 导入具体基础设施客户端 | `test/architecture/layers_test.go` |

完整的 **23 个本轮新增或修改源码/文档路径**及校验值见[变更清单](evidence/changed-files.json)。交付报告、计划和执行证据另行保存。决策见 [ADR 0003](../../adr/0003-auth-application-and-payment-domain.md)，接口与配置见 [API 文档](../../../api/platform.md)和 [Supabase 设置](../../../setup/supabase.md)。

### 会话行为

- Demo 会话有效期一小时。Live 有效期取上游正数 `expires_in` 与本地 24 小时上限的较短者；先截断整数，再转换为 `time.Duration`，到达过期时刻即失效。
- 最多保存 1024 个会话。清理过期项后仍满时返回 `503 SESSION_CAPACITY_REACHED`，保留已有有效会话；随机 ID 失败保留 `503 SESSION_ID_UNAVAILABLE`。
- 退出先删除本地会话，始终清除 cookie。远程退出失败返回 `502 REMOTE_LOGOUT_FAILED`，不能据此宣称远程 token 已撤销。
- access/refresh token 不进入浏览器 JSON；Demo 会话不能用于 Live Supabase 动作。本轮没有实现 refresh 或跨进程会话。

### 支付与兼容性

订单状态仍为 `pending`、`paid`、`canceled`，持久化 schema 仍为版本 1。基础事件校验先于 event-ID 去重，保留错误优先级；取消只恢复一次库存，已支付订单不能取消，已取消订单不能重新支付。

已预留 checkout intent、已支付 Demo 订单、已取消订单和重复支付事件的幂等重试不额外写盘。`AttachCheckout` 保留原有成功时持久化行为。领域转换返回新的值，库存与取消结果在存储事务中一起提交，失败时回滚。

## 验证结果

| 验证 | 结果 | 本轮证据 |
| --- | --- | --- |
| `GOTOOLCHAIN=go1.26.4 go build ./...` | exit 0，最终源码绑定 | [receipt](evidence/final-go-build.json)、[输出](evidence/final-go-build.txt) |
| `GOTOOLCHAIN=go1.26.4 go vet ./...` | exit 0，最终源码绑定 | [receipt](evidence/final-go-vet.json)、[输出](evidence/final-go-vet.txt) |
| `GOTOOLCHAIN=go1.26.4 go test -race -shuffle=on -count=1 ./...` | exit 0，最终源码绑定 | [receipt](evidence/final-go-race.json)、[输出](evidence/final-go-race.txt) |
| `GOTOOLCHAIN=go1.26.4 make lint` | exit 0，0 issues，最终源码绑定 | [receipt](evidence/final-go-lint.json)、[输出](evidence/final-go-lint.txt) |
| 本地 HTTP | **126/126**；19 Provider Demo、商品/订单、签名支付 fixture、认证、上传下载及错误边界 | [receipt](evidence/http-smoke.json) |
| 根代理真实浏览器 | **93 个成功命令 + 13 个通过断言，共 106 条记录**；游戏、订单、通知、AI、Supabase、集成、文件、Activity、移动端和退出 | [receipt](evidence/browser-smoke.json)、[移动端截图](evidence/supabase-mobile.png) |
| 独立 QA | **33/33 HTTP + 10/10 浏览器检查，共 43/43**；独立受保护服务，375×900，未观察到横向溢出或 console/page error | [报告](manual-qa.md)、[HTTP](evidence/independent-qa-http.json)、[浏览器](evidence/independent-qa-browser.json) |
| 重启持久化 | **14/14**；9 商品、6 订单、37 运行记录、2 文件、4 支付事件的序列化结果一致，文件下载校验通过 | [receipt](evidence/persistence-restart.json) |
| CLI | `-help` exit 0，非法参数 exit 2 | [receipt](evidence/cli-smoke.json) |
| 资源清理 | 仅关闭本轮两个浏览器会话和精确登记的服务，释放 19094/19095，删除临时目录及调试日志 | [receipt](evidence/cleanup.json)、[登记](evidence/runtime-ownership.json) |

根代理浏览器第一次等待 GitHub 结果时使用了不匹配 Demo 文本的 harness 条件而超时。实际结果已在 DOM 中确认，随后从成功前缀继续执行；最终 receipt 明确记录续跑，原始[失败 receipt](evidence/browser-smoke-initial.json)和[输出](evidence/browser-smoke.txt)保留。这里不将其描述为一次无中断的成功运行。

支付回归的真实失败与修复记录见 [red](evidence/payment-domain-red.txt)、[green](evidence/payment-domain-green.txt)。另用临时去除三个幂等提前返回的方式验证测试确实捕获写盘回归，原始失败输出见[负向对照](evidence/payment-noop-negative-control.txt)，随后恢复精确源码并通过全量 race 测试。`payment-noop-red.txt` 是摘要，不作为原始执行日志计数。认证首轮 app 测试的 415 来自测试遗漏 JSON Content-Type，已修正调用设置并保留[原始输出](evidence/app-auth-flow-first.txt)。

本机默认 Go 1.27.2 与已安装、基于 Go 1.26.4 构建的 golangci-lint 2.12.2 存在 export-data 格式不兼容。本轮通过命令级 `GOTOOLCHAIN=go1.26.4` 完成验证，未更改全局工具链；原始失败见 [lint 输出](auth-final-lint.txt)。LSP daemon 无法连接，未宣称 LSP clean；使用编译、vet、lint、race 作替代检查，见 [LSP 缺口](evidence/lsp-gap.json)。

全工作区 `git diff --check` 仍报告 `.golangci.yml:62` 末尾空行，exit 2，见[原始输出](evidence/worktree-diff-check.txt)。该文件 SHA-256 与上一轮交付清单一致，本轮未改动；未把既有脏工作区宣称为 clean。

### 覆盖率

| 测量范围 | 实测 statements |
| --- | --- |
| `cmd` / `internal` / `pkg` 整体 | **40.9%** |
| `application/platformauth` | **80.0%** |
| `domain/platform` | **86.3%** |
| `infrastructure/persistence/platformfile` | **63.9%** |
| `infrastructure/interfaces/rest` | **28.7%** |

数据来自本轮 [coverage profile](evidence/coverage.out)、[包输出](evidence/coverage.txt)与[函数汇总](evidence/coverage-functions.txt)。整体仍低于 80% 目标，`domain/platform` 低于领域 90% 目标。旧 code review 中的 35.5% 属于历史基线，当前测量为 40.9%；本轮不宣称覆盖率达标。

## 评审与源码身份

当前完整 Git HEAD 为 `a16e4fee52cf44cf6a974e605e68f47c8f98249b`。工作区有大量既有未提交内容，单用 HEAD 不能标识交付源码，因此同时使用 185 文件清单：

`03d84d63a47831d7cf5d6902b0d0cf6bf76807fc7e4c702b98b95d6397308a3d`

见[源码绑定](evidence/source-binding.json)、[逐文件清单](evidence/source-manifest.txt)和[评审 ledger](review-ledger.jsonl)。最终四项 Go 检查、浏览器最终 receipt、独立 QA、重启和清理均绑定该清单。

初轮 code/goal/security 评审和 HTTP 126 检查绑定 `f94500cb2f2dcc165f13925e051fceb669bb3addd8407ed00c1647882645b4d6`。context 初评发现 ADR 对幂等写盘描述过宽，保留于[驳回记录](context-review-rejected.md)。修正后，185 项中**仅 ADR 0003 一项文档变化**，所有 Go/前端/配置/API 源文件不变；[独立增量评审](current-review.md)复核 context/code/goal/security，零 findings，通过并保留学习范围限制。

`current-review.md` 写作时独立 QA 尚在进行，其 pending 表述是当时的快照。其后当前绑定的 [manual QA 报告](manual-qa.md)和 ledger 已记录 PASS 并关闭会话；旧报告保持原样。上一轮 all-in-one 交付清单 `8af9dcca...` 与[历史报告](../all-in-one/REPORT.md)保留原身份。

## 剩余限制与后续优先级

1. **覆盖率仍低于目标。** 优先补齐 REST 错误路径、平台存储失败回滚及未覆盖基础设施行为，避免用无业务断言的测试堆数字。
2. **仍为单进程学习存储。** JSON 单写者、内存会话以及游戏 memory/noop 路径保持现状。重启检查确认游戏数据丢失符合该内存路径；不能据此支持多实例部署。
3. **DDD 尚未覆盖全仓库。** Order 仍是公开结构体，商品定价/库存校验仍部分位于应用与存储边界。此次解决明确的认证与支付规则归属问题。
4. **外部验收未完成。** 本轮只运行本地 Demo、受保护本地服务和 Stripe 签名 fixture，没有真实 SaaS 账号写入、远程 JWT 撤销、真实支付、订阅、退款或 Supabase RLS 部署验收。
5. **Docker 本轮未构建或启动。** 原 Docker 代理问题的诊断见历史报告；本轮没有新的网络探测，不能把旧网络状态当作当前事实，也不能宣称 Docker 已修复。

## 本地运行

```bash
make frontend-build
GOTOOLCHAIN=go1.26.4 PORT=8081 make run
```

按根目录 README 与各 Provider setup 文档配置。默认 Demo 可无云凭据学习；需要 Live 时显式启用并提供对应学习/测试账号配置。本轮验收临时服务已停止，未改动用户云资源或全局 Docker 配置。
