## Gosling All-in-One 学习工作台

Gosling 当前同时提供游戏数据 API 和一个可本地运行的 all-in-one 学习工作台。工作台把游戏、第三方集成、商品与订单、测试支付、通知、AI 摘要、Supabase 学习数据和文件上传放在同一个 Go 服务中。默认使用 `demo` 模式，不需要任何第三方凭据即可启动和验收；游戏目录使用按模式隔离的本地 JSON 持久化。现有 MySQL、Redis、Elasticsearch、RabbitMQ 和 ClickHouse 代码仍是基础设施骨架，学习工作台启动时不会自动连接它们。

工作台的默认 HTTP 地址是 `http://localhost:8080`。数据写入 `GOSLING_DATA_DIR` 下的 `platform.json`、`uploads/` 和 `game-catalog-{demo,live}.json`，默认目录为 `data`。游戏目录的固定 `.lock` 文件用于阻止同一目录的多个写者。这是单进程、单写者的本地持久化实现。API 说明见 [平台 API](docs/api/platform.md) 与 [游戏 API](docs/api/games.md)，架构决策见 [ADR 0002](docs/architecture/adr/0002-all-in-one-learning-workspace.md) 和 [ADR 0004](docs/architecture/adr/0004-game-catalog-source-provenance.md)。

### 快速启动

1. 复制环境变量模板。程序不会自动读取 `.env`，Linux/macOS 下需要显式导出：

   ```bash
   cp .env.example .env
   set -a; source .env; set +a
   ```

   没有第三方凭据也可以继续启动 Demo。

2. 启动 API：

   ```bash
   GOTOOLCHAIN=go1.26.4 make run
   ```

   `PORT` 默认为 `8080`；端口冲突时使用 `PORT=8081 GOTOOLCHAIN=go1.26.4 make run`。健康检查地址为 `http://localhost:8080/health`。

   本地构建要求 Go 工具链能够运行 `go.mod` 声明的 Go 1.24.1；当前仓库验证命令使用 `GOTOOLCHAIN=go1.26.4`。

3. 使用原生前端时，先构建静态文件，再启动 Go 服务：

   ```bash
   make frontend-build
   GOTOOLCHAIN=go1.26.4 make run
   ```

   未构建前端时，API 仍可用，访问根路径会返回 `FRONTEND_NOT_BUILT`。前端构建使用 Node.js 22+ 和 npm；脚本直接调用本地 `node_modules` 中的工具。开发服务器的 `/api` 和 `/health` 通过 Vite proxy 转发到后端，例如：

   ```bash
   VITE_API_TARGET=http://127.0.0.1:8081 make frontend-dev
   ```

   `VITE_API_TARGET` 只用于本地 Vite 开发代理。生产构建由 Go 服务以同源路径提供 API，不要把它设置为生产环境的跨域 API 地址。

4. 只启动学习工作台容器：

   ```bash
   docker compose -f docker-compose.learning.yml up -d --build
   ```

   这个 Compose 文件只负责 Gosling 应用，不会自动启动原有完整基础设施 Compose 中的 MySQL、Redis、RabbitMQ 或其他服务。

`GOSLING_ALLOW_LIVE` 默认为 `false`。只有显式设置为 `true` 才允许第三方 live 请求；当监听地址不是 loopback 时，还必须设置至少 16 个字符的 `GOSLING_ADMIN_TOKEN`。Admin token 只是共享工作台访问控制，不替代 Supabase Auth 用户权限。Stripe 只接受 test key；Shopify 导入只读取首 10 个商品；每个集成提供一个或少量代表性动作，并不覆盖对应平台的全部 API。日志和平台错误不会输出凭据或上游响应正文。

配置齐全只表示本地目录显示为 configured，不表示远程账号、权限或网络连接已经验证。Supabase SQL、第三方 live 请求和 Stripe Checkout 都需要使用者自行选择项目或测试账号；Demo 模式不会访问外部服务。

## 当前架构

Go 模块名是 `GList`。保留 DDD 分层，使用 `internal/app` 显式装配，Wire 仍是未生成的骨架。

```text
cmd/main.go                         启动、监听和优雅退出
internal/app/                       游戏 + 学习工作台装配与路由
internal/domain/platform/           平台数据模型与端口，无外部依赖
internal/domain/aggregate/game/     游戏、来源映射与来源观测模型
internal/application/               用例、DTO、assembler
  gamecatalog/                      游戏发现、导入、资料与同步任务
internal/infrastructure/
  client/connectors/                19 个集成的目录和代表性动作
  client/stripelearning/            Stripe 测试 Checkout 与签名 webhook
  client/supabaselearning/          用户 Auth、记录与私有 Storage
  persistence/platformfile/        平台 JSON 原子持久化
  persistence/gamefile/            Demo/Live 游戏目录和旧游戏仓储
  persistence/localfiles/          本地文件上传与下载
  interfaces/rest/                 Gin handler、认证与错误映射
web/frontend/                      React + TypeScript + Vite 工作台
```

```mermaid
flowchart LR
    UI[React 工作台] --> REST[Gin REST]
    REST --> APP[应用用例]
    APP --> DOMAIN[领域模型与端口]
    ADAPTER[JSON / 文件 / 外部 API 适配器] --> DOMAIN
    APP --> ADAPTER
```

平台商品、订单、执行日志、webhook 收据、文件和游戏目录持久化到本地。游戏的评分、报价和来源状态保留历史观察值，详情只展示当前映射的最新值；旧 `/api/v1/games` 使用 Demo 文件仓储并保留 noop 同步标记。金额使用整数最小货币单位，订单从服务端商品计算金额并预留库存；签名 webhook 校验金额、币种、订单、Checkout intent 和 session 后更新订单。

### 游戏聚合目录

Games 页面提供 Library、Discover 和 Sync jobs。Demo 可搜索虚构样例、确认导入、编辑与恢复来源资料、更换来源映射、按地区查看报价并触发同步；Live 可选择 IGDB 文本搜索或 Steam 数字 AppID，查看独立评分、Steam reviews/players/news、来源状态并异步同步；重启后保留目录与任务记录。新接口位于 `/api/v1/game-catalog`，旧游戏路由继续可用，单元测试保留内存仓储路径。

Phase2 的来源边界是明确可见的：IGDB 目录搜索需要 Twitch credentials，本地未验证真实 IGDB 凭据；Steam 的公开 reviews、players、news 不需要 key，但必须显式绑定数字 AppID，Steam 返回的标题在未完成商店验证前不得视为已验证。ITAD、OpenCritic 和 Metacritic 仍属于后续接入，项目不抓取 SteamDB。配置步骤见 [游戏来源配置](docs/setup/game-sources.md)。工作台集成目录内已有的 IGDB 代表性动作独立保留。

本阶段功能、来源接入边界和浏览器验收截图见 [游戏聚合第一阶段交付报告](docs/architecture/delivery/game-aggregation-phase1/REPORT.md) 与 [游戏聚合第二阶段交付报告](docs/architecture/delivery/game-aggregation-phase2/REPORT.md)。

### 集成目录

| 学习方向 | 已实现的 provider |
| --- | --- |
| 开发与内容 | GitHub、IGDB、TMDB、YouTube、Notion |
| 电商与支付 | Shopify、Stripe、PayPal Sandbox |
| 数据与文件 | Supabase、Amazon S3、Cloudflare R2、Cloudinary |
| 通知 | Resend、Slack、Discord、Twilio |
| AI 与办公 | OpenAI、Google Calendar、Google Drive |

这些是代表性 API 动作。Shopify 导入端点、Stripe 测试付款流程和 Supabase 建表步骤见 [平台 API](docs/api/platform.md) 与 [Supabase 配置](docs/setup/supabase.md)。新增 provider 时扩展目录和基础设施 adapter，沿用 `mode`、安全结果投影和 execution 日志；新增业务用例放入 application，领域层负责业务规则、模型和端口。

Supabase 认证与会话由应用用例管理，REST 通过安全 DTO/assembler 输出；订单支付状态由领域方法决定，文件存储负责并发、去重、原子提交及回滚。见 [ADR 0003](docs/architecture/adr/0003-auth-application-and-payment-domain.md)。

本轮架构完善与验证记录见 [交付报告](docs/architecture/delivery/architecture-completion/REPORT.md)。若本机 Go 已升级到 1.27，而安装的 golangci-lint 基于 Go 1.26 构建，可使用 `GOTOOLCHAIN=go1.26.4 make lint` 匹配分析工具链。

### 验证与报告

```bash
GOTOOLCHAIN=go1.26.4 go build ./...
GOTOOLCHAIN=go1.26.4 go test -race ./...
GOTOOLCHAIN=go1.26.4 go vet ./...
GOTOOLCHAIN=go1.26.4 make lint
make frontend-build
cd web/frontend && npm run lint
```

`make frontend-build` 使用 `npm ci --no-bin-links`，兼容不支持符号链接的 VMware 共享目录。完整巡检与交付证据保存在 [all-in-one 报告目录](docs/architecture/delivery/all-in-one/)。原基础设施栈仍在 `docker-compose.yml`；学习工作台使用独立的 `docker-compose.learning.yml`。
