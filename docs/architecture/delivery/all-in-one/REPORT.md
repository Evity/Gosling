# Gosling all-in-one 学习项目交付与巡检报告

日期：2026-10-09。范围：当前 Gosling 工作区；blog 接入已取消，博客项目未修改。

## 结论

已实现可以无云凭据运行的学习工作台：19 个外部平台的代表性 API 动作、商品与订单、Stripe 测试支付、Supabase、通知、AI、文件、执行记录及原有游戏管理。默认 Demo，Live 必须显式开启。它适合本地学习和 API 实践。

本报告不将真实云账号操作、Docker 镜像运行、完整商业 SaaS 或覆盖率目标写成已完成。最终核验结果见下方证据表。

## 已实现内容

| 方向 | Provider 与实际能力 |
| --- | --- |
| 开发 | GitHub：公开仓库 Releases，令牌可选 |
| 电商 | Shopify：读取首 10 个商品并通过 API 导入本地目录 |
| 支付 | Stripe：测试余额、一次性测试 Checkout、签名 webhook；PayPal：Sandbox token 状态 |
| 数据 | Supabase：Auth 登录/会话、记录列表/创建、私有 Storage 列表/文本上传 |
| 内容 | IGDB 游戏搜索、TMDB 热门电影、YouTube 搜索、Notion 搜索 |
| 通知 | Resend 邮件、Slack/Discord 通知；Twilio 账号状态 |
| 文件与媒体 | S3/R2 对象列表、Cloudinary 资源列表；本地 8 MiB 上传与认证下载 |
| AI 与办公 | OpenAI 摘要、Google Calendar 事件、Google Drive 文件 |

每个 Provider 只实现代表性动作，配置齐全不等于远程账号已连通。Demo 不调用外部服务，Live 失败不会静默改为 Demo。

工作台包含 Overview、Integrations、Commerce / Orders、Billing、Notifications、AI、Supabase、Files、Games、Activity 共 10 个页面。

## 架构与数据边界

保留 Go/Gin、React/TypeScript/Vite 和 `GList` 模块名，使用 `internal/app` 显式装配。领域端口与外部实现分离，新增依赖版本为零。

```mermaid
flowchart LR
    UI[React 工作台] --> REST[Gin REST]
    REST --> APP[应用用例]
    APP --> PORTS[领域模型与端口]
    ADAPTER[JSON / 文件 / 外部 API 实现] --> PORTS
    WIRING[internal/app 装配] --> APP
    WIRING --> ADAPTER
```

- 商品、订单、执行记录和 webhook 收据保存在 `data/platform.json`；文件保存在 `data/uploads/`。写入采用临时文件和原子替换，损坏数据启动报错。
- 这是单进程、单写者存储；没有多实例写锁和多租户隔离。游戏仍在内存中，重启会清空。
- 金额采用整数最小货币单位。订单从服务器商品计算金额并预留库存，支付事件校验订单、intent、session、金额、币种和 test 模式，去重与状态变更共同持久化。
- Supabase 只允许 publishable/anon key 与用户 JWT，拒绝 secret/service_role 等高权限凭据；SQL 包含 owner RLS，但没有替用户执行远程 SQL。
- MySQL、Redis、Elasticsearch、RabbitMQ、ClickHouse 等原基础设施实现仍未接入学习工作台；Wire 仍是骨架。

架构评审为 **WATCH**：Supabase Auth/session 编排仍位于 REST handler，部分支付/库存规则分布于应用层与 JSON store。扩大业务范围前宜将前者移至应用端口，将状态转换集中到领域模型。本次不宣称严格 DDD 已全部达标。

## 巡检中修复的问题

- Shopify GraphQL 币种字段、金额精度/溢出，以及导入持久化失败仍记录成功的问题。
- Stripe 币种大小写、过期/异步失败/零金额状态、test 限制、intent 幂等与签名绑定。
- Supabase PostgREST 创建缺少 `Prefer: return=representation`、Storage folder 空 ID、高权限凭据透传，以及未登录 `user:null` 的前端解析。
- S3 SigV4 根路径和签名密钥派生、R2 bucket 路径；OpenAI Responses 多 output 项解析。
- Live 关闭时创建订单的库存边界、无请求体 DELETE 的媒体类型判断、游戏编辑误传不可变名称。
- 结果弹窗与 Activity 展示、通知 Provider 选择、同文档 hash 导航导致的旧 bundle 巡检误判。
- VMware 共享目录不支持 npm 符号链接：构建改为 `npm ci --no-bin-links`，工具由 Node 显式调用。
- 侧栏按钮对比度、弹窗双向 Tab 边界/禁用控件、原生文件上传的键盘入口，以及手机 Games 中文断行。

## Docker 未启动的原因

2026-10-09 检查仍显示：Docker 守护进程使用 `192.168.5.11:7890`，访问 Registry 失败；当前 shell 的 `192.168.5.24:7890` 可到达 Registry，并得到正常的未认证 `401` challenge。[代理探测证据](evidence/docker-network.json)

镜像构建曾在拉取 `node:22-alpine` 阶段达到 15 秒检查上限；构建日志提示缺少 buildx 后尝试 legacy builder，因此不能把“缺少 buildx”单独当作根因。[构建日志](evidence/docker-compose-build.txt) · [退出记录](evidence/docker-build-status.json)

已提供独立 `docker-compose.learning.yml` 与多阶段 Dockerfile，默认只发布 `127.0.0.1:8081`，避免学习工作台依赖整套重型基础设施。Docker 镜像构建/容器启动仍未通过，本地 Go 服务已通过实际运行检查。未修改全局 Docker 代理或重启守护进程。

## 验证与剩余限制

本轮本地实现评审通过；架构结论仍为 **WATCH**。以下均为实际执行记录，云账号与 Docker 运行的限制单列。

| 验证项 | 结果与证据 |
| --- | --- |
| Go 构建、vet、完整 race/shuffle 测试、lint | 全部退出 0，lint 为 0 issues；[执行记录](evidence/verification.json) |
| 前端 TypeScript / Vite 构建与 ESLint | 最新四个前端修复后重新执行，全部退出 0；[构建](evidence/make-frontend-build.txt)、[lint](evidence/frontend-lint.txt) |
| HTTP 主流程及边界 | **126/126** 检查通过，含 19 Provider Demo、订单支付、签名拒绝/去重、文件字节校验及公开 GitHub Live 只读；[原始记录](evidence/http-smoke.json) |
| 浏览器主流程 | **94 条记录**：83 个成功命令、11 个通过断言，覆盖游戏创建/编辑/价格、商品订单、通知、AI、Supabase、文件及执行结果；[原始记录](evidence/browser-smoke.json) |
| 键盘交互 | **17/17** 断言通过，含双向 Tab、禁用 submit、Escape 焦点恢复及原生上传入口；[原始记录](evidence/keyboard-qa.json) |
| 最终独立 QA | 当前源码 **7/7 HTTP 检查、17/17 移动端浏览器命令**通过；先前 14 项 HTTP 与 28 个浏览器命令仅作为未变后端的历史覆盖复用；[报告](manual-qa-final.md) |
| 响应式与中文视觉复核 | 375/768/1280px 共 **66 张真实截图**，两位独立复核者均 PASS，未发现页面横向溢出或控制台/运行时错误；[Pass A](visual-system-review.md)、[Pass B](visual-cjk-review.md)、[截图清单](evidence/visual-capture.json) |
| 持久化重启 | 9 商品、6 订单、41 执行记录、4 webhook 收据及 2 文件重启后保留，JSON 哈希及文件字节一致；游戏内存数据按预期清空；[重启记录](evidence/persistence-restart.json) |
| CLI 与 Compose | `-help` 退出 0，非法参数退出 2；独立 Compose 配置检查退出 0；[CLI](evidence/cli-verification.json)、[Compose](evidence/docker-compose-config.json) |
| 代码、目标、安全与上下文 | 基线评审加精确差异复核均 PASS，当前 173 文件源码身份已重新核对；[最终差异评审](frontend-final-review.md)、[评审台账](review-ledger.jsonl) |

最终报告经独立证据审计通过：[交付汇总复核](delivery-aggregation-review.md)、[最终核验清单](evidence/final-verification.json)。HTTP 与主浏览器的早期原始记录未嵌入源码身份，其关联依赖连续评审链；当前独立 QA、键盘记录及两轮视觉批准均明确绑定最终源码清单。

前端 LSP 守护进程不可达，未取得完整 LSP 诊断；TypeScript 编译器和 ESLint 的通过结果不能冒充 LSP 通过。[工具缺口记录](evidence/frontend-lsp-gap.json)

最终清理前再次实际打开工作台并进入 Files，四个 HTTP 入口均返回 200，浏览器控制台和页面错误为空。[运行巡检审计](runtime-audit.md)

本次专用浏览器会话、两个验证服务和临时数据目录已清理，19084/19085 已无监听。仅清理登记为本轮所有的资源。[清理记录](evidence/cleanup.json)

已实测的覆盖率为 **35.5%**（`cmd/internal/pkg`），低于项目整体 **80%** 目标。原有未接入基础设施和新集成的异常路径仍需要更多测试；本报告不宣称覆盖率达标。[覆盖率原始输出](evidence/go-coverage.txt) · [函数明细](evidence/go-coverage-functions.txt)

未配置真实 Shopify、Stripe、Supabase 等云账号；除 GitHub 公开只读调用外，真实 SaaS 账号、权限、RLS 部署和远程副作用未端到端验证。Stripe 只支持测试一次性支付，未实现生产支付、订阅、退款和对账。Supabase 会话为内存存储，没有 refresh 自动续期。

## 启动

```bash
make frontend-build
GOTOOLCHAIN=go1.26.4 PORT=8081 make run
```

打开 `http://localhost:8081`。默认无需第三方凭据。可选配置见 [.env.example](../../../../.env.example)、[平台 API](../../../api/platform.md)、[Supabase setup](../../../setup/supabase.md) 与 [README](../../../../README.md)。程序不会自动加载 `.env`。

## 工作区与证据身份

保留用户原有脏工作区，没有提交、重置或清理无关文件。`before.diff` 是本轮 all-in-one 开始前的已跟踪差异快照，未跟踪的用户文件亦未删除。源码清单覆盖 173 个相关文件，不把整个工作区的旧改动归为本次新增。

主要改动入口：

| 模块 | 文件与职责 |
| --- | --- |
| 领域及用例 | `internal/domain/platform/` 定义模型与端口；`internal/application/service/platform*.go` 编排目录、订单、支付及执行记录 |
| 外部 API | `internal/infrastructure/client/{connectors,stripelearning,supabaselearning}/` 实现 Provider 动作与协议校验 |
| 本地存储与 REST | `internal/infrastructure/persistence/{platformfile,localfiles}/` 持久化；`internal/infrastructure/interfaces/rest/` 提供认证、文件和平台入口 |
| 装配与运行 | `internal/app/`、配置、`cmd/main.go`；`Dockerfile`、`docker-compose.learning.yml` 和 `Makefile` 提供运行路径 |
| 工作台 | `web/frontend/src/pages/`、`components/`、`api/`、`App.tsx` 及样式 |
| 学习文档 | `docs/api/platform.md`、`docs/setup/supabase.*`、ADR 0002、README 与 `.env.example` |

- HEAD：`a16e4fee52cf44cf6a974e605e68f47c8f98249b`
- 最终源码清单 SHA-256：`8af9dcca184806828ffbd7596d5b246ef140f116172440d8fde0fc3db2b5a557`
- 截图包清单 SHA-256：`a6e0b567520d0147c4d7c8e13404edf07aff368a701c618b1a4743c8fa565901`
- 最终源码身份：[source-binding.json](evidence/source-binding.json) / [逐文件清单](evidence/source-manifest.txt)
- 原始评审及拒绝报告保留；最终通过报告以最新 source binding 与 review ledger 为准。
