# Gosling 架构梳理结论（重构输入）

- 日期：2026-12-18
- 范围：Go 后端全量 + `web/frontend` 引用关系 + 构建/测试/默认 demo 运行路径
- 性质：只读梳理，未修改任何业务代码（`git status` 干净）
- 用途：作为后续重构的输入清单；每条结论都带文件路径，可直接定位

## 0. 结论摘要

1. **分层方向没有被反向依赖**：`internal/domain` 不 import `application/infrastructure/app`，且不 import 任何第三方包；`internal/application` 生产代码不 import `internal/infrastructure`。这条约束由 `test/architecture/layers_test.go` 自动守护。
2. **真正的问题不是分层，而是"两套并行实现"**：旧的 `GameAgg`+`GameStore`+`/api/v1/games` 与新的 `CatalogState`+`CatalogStore`+`/api/v1/game-catalog` 同时存在、同时注册、共用同一个 JSON 文件。这是最大的重复与认知成本来源。
3. **默认 demo 运行路径完整可用**：无任何外部凭据即可启动；health / 目录搜索 / 导入 / 同步任务 / 平台集成 / 商品订单 / 测试支付 / metrics 全部实测通过，数据落盘并在重启后保留。唯一前置条件是前端需先 `make frontend-build`，否则 `GET /` 返回 503 `FRONTEND_NOT_BUILT`。
4. **CI 当前是红的（按仓库自己的门槛）**：`go tool cover` 实测总覆盖率 **35.8%**，而 `.github/workflows/ci.yml` 的 gate 是 **≥80%**；同时 CI 用 Go 1.23，`go.mod` 声明 Go 1.24.1。
5. **大量"未接入"基础设施仍在仓库里编译**：`persistence/{mysql,es,redis,clickhouse}`、`database`、`cache`、`api`、`wire`、`domain/{event,factory}` 都不在 `cmd` 的依赖图里，却占据了约 3.4k 行源码，并把相关驱动在 `go.mod` 中变成直接依赖。
6. **文档与运行态已经漂移**：`/api/v1/platform/meta` 仍上报 `game_storage: "memory"`，ADR 0002 §7 与 `AGENTS.md` 仍描述"游戏由 app.NewApp 的 memory repository 承载"，而实际运行的是 `gamefile` JSON store，且 `app.NewApp` 已无任何调用方。

## 1. 模块地图

源码行数（不含 `_test.go`）：domain 2,095 / application 3,648 / infrastructure 9,443 / app 200 / cmd 73 / pkg 80。

| 层 | 包 | 行数 | 运行态 | 说明 |
|---|---|---|---|---|
| 入口 | `cmd/main.go` | 73 | 是 | 读配置 → `app.NewLearningApp` → `Router` → 优雅退出 |
| 装配 | `internal/app` | 200 | 是 | `learning.go` 是唯一实际装配点；`app.go` 的 `NewApp` 无调用方 |
| 领域 | `domain/aggregate/game` | 1,122 | 是 | 双模型：`GameAgg`（game.go）+ `CatalogState`（catalog_types.go/catalog.go/catalog_live.go） |
| 领域 | `domain/platform` | 327 | 是 | 工作台端口与模型（ports.go/model.go/auth.go/files.go/order.go） |
| 领域 | `domain/repo` | 217 | 是 | 4 组仓储接口：GameStore、CatalogStore、GameCatalogSource、Cache |
| 领域 | `domain/value/game` | 194 | 是 | Currency / PriceHistory 值对象 |
| 领域 | `domain/service` | 101 | 是 | 价格比较、Steam 合并领域服务 |
| 应用 | `application/gamecatalog` | 1,881 | 是 | 目录核心用例：搜索/导入/字段覆盖/来源映射/同步任务/worker |
| 应用 | `application/service` | 650 | 是 | 平台服务 + 旧游戏服务（`GameService`） |
| 应用 | `application/dto`+`assembler` | 925 | 是 | 两套 DTO/装配：`game_dto.go`/`game_assembler.go` 与 `game_catalog.go` 系列 |
| 应用 | `application/platformauth`/`platformfiles` | 192 | 是 | 会话登录、上传服务 |
| 适配 | `infrastructure/interfaces/rest` | 1,173 | 是 | 4 组路由 + 3 套错误映射 |
| 适配 | `infrastructure/client/{connectors,gamesources,igdbclient,stripelearning,supabaselearning}` | ~2,940 | 是 | 19 个集成 + 2 个目录来源 + 2 个外部客户端 |
| 适配 | `persistence/{gamefile,platformfile,localfiles}` | 1,335 | 是 | JSON/文件原子持久化 + 进程锁（仅 gamefile） |
| 适配 | `persistence/memory` | 342 | 部分 | 被 `gamefile.Query` 复用；其余经 `NewApp`（死路径） |
| 适配 | `mq`/`client`(noop)/`observability` | ~200 | 部分/是 | noop 仅被死路径使用；observability 在生产链路 |
| 适配 | `persistence/{mysql,es,redis,clickhouse}`+`database`+`cache`+`api`+`wire` | ~3,200 | **否** | 均不在 `go list -deps ./cmd` 内 |
| 域辅助 | `domain/{event,factory}` | 134 | **否** | 无任何 importer |
| 公共 | `pkg/errors` | 80 | 是 | 哨兵错误 + 包装/判定 |

依赖图（实测）：

```
cmd → app → {application/*, infrastructure/{client,config,interfaces/rest,persistence/{gamefile,platformfile,localfiles,memory},mq,observability}}
application/* → domain/{aggregate,platform,repo,service,value}   (生产代码不再向内之外引用)
infrastructure/* → domain/* (+ infrastructure 内部组合)
```

## 2. 依赖方向核对

### 2.1 结论：domain 未被反向依赖

- `internal/domain` 对 `application` / `infrastructure` / `app` 的 import：**0 处**（全仓 grep 验证）。
- `internal/domain` 的第三方 import：**0 处**，仅 stdlib 与 `GList/internal/domain/...` 内部引用。
- `internal/application` 生产代码对 `infrastructure` 的 import：**0 处**。
- 守护测试：`test/architecture/layers_test.go` 双向校验（domain 禁外层+禁第三方；application 禁 infrastructure/app），并单独校验 `rest/supabase_auth.go` 不 import 具体基础设施。

### 2.2 边界隐患（不是违规，但会腐化）

| 位置 | 现象 | 影响 |
|---|---|---|
| `internal/application/service/*_test.go`、`application/gamecatalog/service_test.go` | 应用层测试直接 import `infrastructure/persistence/{memory,gamefile,platformfile}`、`infrastructure/client`、`infrastructure/mq` | 架构测试排除了 `_test.go`，所以"应用层可被基础设施替换"这一价值在测试层面没有被验证；应用层行为绑定具体实现 |
| `internal/infrastructure/persistence/gamefile/legacy.go:188-192` | 基础设施实现内部 `new(memory.NewMemoryGameRepository())` 来复用查询逻辑 | infrastructure → infrastructure 组合；每次 `Query` 全量重建仓储 |
| `internal/infrastructure/interfaces/rest/game_catalog.go:198-249` | handler 直接依赖 `domain/repo.GameSourceError` 做状态码映射 | 方向仍向内，但传输层承担了领域错误语义翻译，与 `application/gamecatalog/errors.go` 的职责重叠 |
| `internal/application/gamecatalog/game_updates.go:177-217` | `sourceField`/`setCatalogField` 重新实现 domain 私有逻辑（`catalog.go:225-233` 的 `currentLinks` + `validSourceStamp` 语义） | 领域规则外溢到应用层，两处实现会漂移 |

## 3. 默认 demo 运行路径核对

### 3.1 链路

`cmd/main.go:23-38` → `config.Load(configs/config.yaml)`（无 `learning` 段，`LearningSettings` 回落 `DataDir="data"`，`config/learning.go:19-34`）→ `app.NewLearningApp`（`internal/app/learning.go:30-69`）：

1. `supabaselearning.New` / `stripelearning.New`：空凭据不报错（`stripe.go:42-67` 仅在 key 非 test 前缀时报错）；
2. `platformfile.New(data/platform.json)` + `localfiles.New(data/uploads)`；
3. `gamefile.New(data, demo)` + `gamefile.New(data, live)`：分别建 `game-catalog-demo.json` / `game-catalog-live.json` 并加 flock；
4. `connectors.New`（19 个集成）+ `gamecatalog.NewService(...).Start(...)`；
5. `newApp(cfg, demoGames)` 把 `GameHandler` 的 store 也指向 demo JSON store（`learning.go:63`）；
6. `Router()` 注册 `/health`、`/metrics`、`/api/v1/{games,game-catalog,platform,auth,files}` 与前端静态托管（`internal/app/router.go:33-67`）。

### 3.2 实测结果（无任何环境变量凭据，`PORT=181xx`，`GOSLING_DATA_DIR=/tmp/...`）

| 检查项 | 结果 |
|---|---|
| `go build ./...` | 通过 |
| `go test ./...` | 全部通过（43 个测试文件） |
| `GET /health` | 200，`{"status":"ok","mode":"learning"}` |
| `GET /api/v1/platform/meta` | 200，`allow_live=false`、`auth_required=false` |
| `GET /api/v1/game-catalog/sources?mode=demo` | 200，demo 来源 `built_in`；igdb `not_configured`；steam `public` |
| `GET /api/v1/game-catalog/search?mode=demo&query=Gosling` | 200，返回 3 条仓库内虚构候选（`client/gamesources/demo.go:98-120`） |
| `POST /api/v1/game-catalog/imports`（带 `Idempotency-Key`） | 201，`created=true` |
| `GET /api/v1/game-catalog/games?mode=demo` | 200，含 metadata/links/来源状态 |
| `POST /api/v1/game-catalog/games/{id}/sync-jobs` | 200，`status=succeeded`，写入 source_results |
| `GET /api/v1/game-catalog/jobs?mode=demo` | 200，任务可查 |
| 重启进程后再次 `GET .../games` | 数据保留（`game-catalog-demo.json` 落盘） |
| 旧 `POST/GET/PUT /api/v1/games` + `/price` + `/sync` + `/on-sale` + `/top-rated` | 全部可用，写入同一 JSON 的 `legacy_games` |
| `GET /api/v1/platform/products`、`POST /orders`、`POST /orders/{id}/demo-pay` | 200，订单 `pending → paid`，overview 收入 2998 USD |
| `GET /api/v1/platform/overview` | `provider_count=19`，与 ADR 0002 §6 一致 |
| `GET /metrics` | 输出 `gosling_http_requests_total` 等指标 |
| `GET /`（未构建前端） | 503 `FRONTEND_NOT_BUILT` |
| `GET /`（`npm ci && npm run build` 后） | 200 HTML；`/games` 深链 200；`/assets/*` 200 |

### 3.3 demo 路径的前置条件与边界

- **前端必须先构建**：`web/frontend/dist` 被 `.gitignore` 忽略，未构建时只有 API 可用（`internal/app/router.go:51-59`）。
- **默认只监听回环**：`config.ServerHost` 默认 `127.0.0.1`（`config/learning.go:61-69`）；`LearningAccess` 在未设置 `GOSLING_ADMIN_TOKEN` 时不做鉴权，只校验写请求 Origin/Content-Type（`rest/learning_access.go:15-41`）。因此"任何人都可写"只在回环内成立，属于本机演示预期。
- **live 默认关闭**：`allow_live=false`，非回环 live 强制要求 ≥16 字符 `GOSLING_ADMIN_TOKEN`（`config/learning.go:34-43`）。
- **旧 `/games/{id}/sync` 会写入模拟数据**：`client/noop_steam.go:18-33` 返回 `"Mock Developer"` 等字段，实测该数据被真实写入 demo store。与 ADR 0004 "不把 demo 样例伪装成 Steam 数据" 的原则存在张力。

## 4. 热点（改动风险与阅读成本集中处）

| 文件 | 行数 | 热度原因 |
|---|---|---|
| `internal/domain/aggregate/game/catalog.go` | 465 | 整个目录状态的不变量都在这一个 `Validate`（275-406）+ 大量 `Clone` 分支；任何字段新增都要改 3 处 |
| `internal/infrastructure/persistence/mysql/game_repository.go` | 471 | 未接入运行路径，仍维护完整 GORM 实现 |
| `internal/infrastructure/persistence/mysql/review_repository.go` | 399 | 同上，且对应领域 `aggregate/review` 已不存在 |
| `internal/infrastructure/interfaces/rest/game_handler.go` | 337 | 旧路由 + 自带错误映射 + swagger 注释，与 `game_catalog.go` 功能重叠 |
| `internal/infrastructure/persistence/clickhouse/analytics_repository.go` | 322 | 未接入 |
| `internal/application/gamecatalog/imports.go` | 311 | 单个 `Transact` 闭包内完成游戏/映射/元数据/评分/报价/来源状态/幂等 7 类写入（94-228） |
| `internal/infrastructure/database/elasticsearch.go` | 307 | 未接入，且 `manager.go` 与各 client 存在初始化样板重复 |
| `internal/infrastructure/client/gamesources/steam_http.go` | 268 | live 抓取 + 解析 + 限流错误码，无单测（0% 覆盖） |
| `internal/application/dto/game_catalog.go` | 265 | DTO 与 domain 类型几乎一一对应，转换成本高 |
| `internal/infrastructure/interfaces/rest/game_catalog.go` | 250 | 错误映射分支 14 路 + 分页解析 |

结构热点（比行数更值得优先处理）：

- **一次 `Transact` 干 7 件事**：`imports.go:94-228`，失败回滚粒度太粗，改动任一段都影响幂等与唯一性约束。
- **全量快照读写**：每次变更 `cloneDiskState` + 全文件重写（`gamefile/store.go:136-151`），每次读 `Clone()`（`store.go:104`）；上限 64MiB（`store.go:16`）。数据量增长后是线性放大。
- **旧查询路径 O(n)+二次仓储**：`gamefile/legacy.go:163-193` 每条 Query 都重建 memory repo。

## 5. 重复实现清单

| # | 重复项 | 位置 | 建议 |
|---|---|---|---|
| 1 | 两套游戏模型 | `GameAgg`（`aggregate/game/game.go`）+ `GameRecord`（`persistence.go`） vs `CatalogState`/`CatalogGame`（`catalog_types.go:67,222`） | 明确单一"记录真相"，旧模型降级为只读适配或删除 |
| 2 | 两套仓储接口 | `repo/game_repository.go`+`game_store.go` vs `repo/game_catalog.go`；`gamefile.Store` 同时实现两者（`gamefile/store.go:40-43`） | 先收敛到 CatalogStore，留下一个兼容层 |
| 3 | 两套应用服务/端口 | `application/service`（GameService/PlatformService） vs `application/gamecatalog` | 保留各自职责，但删除 GameService 的死路由后再合并错误语义 |
| 4 | 两套 DTO/装配 | `dto/game_dto.go`+`assembler/game_assembler.go` vs `dto/game_catalog.go`+`assembler/game_catalog.go` | 随 #1 一起收敛 |
| 5 | 3 套 REST 错误映射 | `rest/game_handler.go:294-337`（UPPER_SNAKE）、`rest/platform_errors.go:13-59`（lower_snake）、`rest/game_catalog.go:198-249`（第三种） | 合并为一个 `rest/errors.go`，统一 code 命名 |
| 6 | 领域事件定义两份 | `aggregate/game/game.go:29-48` vs `domain/event/event.go`（后者零引用） | 删除未使用的一份，或统一为 domain 端口 |
| 7 | 原子写实现 3 份 | `gamefile/format.go:82-128`、`platformfile/persistence.go:20-54`、`localfiles/store.go:95-127` | 抽 `persistence/atomicfile` 小工具（唯一必要抽象） |
| 8 | 目录字段规则两份 | domain `catalog.go:225-233,408-415` vs app `game_updates.go:177-217` | 规则下沉为 `CatalogState` 方法，app 只调用 |
| 9 | 手动覆盖字段名散落 | `catalog.go:125-147`、`game_updates.go:43-56,190-215`、`dto/game_catalog.go` | 定义 `catalogField` 常量集 |
| 10 | `parseMode` / ID 生成各 2-3 份 | `service/platform.go:24-41`、`gamecatalog/service.go:250-258`、`gamecatalog/imports.go:269-275`、`platformauth/service.go:156-162` | 收拢到一个 `application/internal` 辅助（不跨层） |
| 11 | 未接入的"第二个 handler" | `infrastructure/api/handler.go` vs `rest/game_handler.go`；仅被 `wire.go` 引用 | 与 #12 一起清理 |
| 12 | 前端 dead 代码对应旧后端 | `web/frontend/src/api/gameApi.ts`、`hooks/useGames.ts`、`components/{GameCard,GameForm,PriceModal}.tsx`、`types/game.ts` 均无引用 | 与旧 `/api/v1/games` 路由一并决策去留 |

## 6. 风险点

### P0（会直接阻塞交付）

1. **覆盖率门槛与现状不符**：实测 `total: 35.8%`，CI 要求 ≥80%（`.github/workflows/ci.yml:24-33`）。0% 覆盖的包包括 `gamecatalog` 之外的 `gamesources`、`igdbclient`、`rest` 仅 21.9%、`gamecatalog` 33.1%、`app` 76.5%。当前 `main` 上 CI 的 test job 应失败。
2. **Go 版本不一致**：`go.mod:3` 为 `go 1.24.1`，CI 三个 job 都用 `1.23`（`ci.yml:15,41,60`）。依赖 toolchain 自动下载才能跑，离线/受限网络会失败。

### P1（结构性风险）

3. **双模型共用同一文件**：`diskState` 同时存 `Catalog` 与 `LegacyGames`（`gamefile/store.go:23-29`），两条写路径（`Save/Mutate` 与 `Transact`）都走 `commit`。语义正确但耦合：任一模型的校验失败会让另一模型的写入也失败（`format.go:64-80`）。
4. **`platform.json` 没有跨进程锁**：`platformfile.Store` 只有 `sync.RWMutex`（`platformfile/store.go:28-32`），而 gamefile 用 flock（`gamefile/file_lock_linux.go:10-24`）。两个实例指向同一 `GOSLING_DATA_DIR` 时，目录会拒绝第二个进程，但订单/支付会静默丢更新。ADR 0002 §3 承认单写者假设，但两处行为不对称仍是隐患。
5. **运行态元数据错误**：`rest/platform.go:20` 仍返回 `"game_storage":"memory"`；ADR 0002 §7（`docs/architecture/adr/0002-...md:18`）与 `AGENTS.md:77-84` 同口径过时。会误导运维与后续重构判断。
6. **旧同步端点写入伪数据**：`/api/v1/games/{id}/sync` 实测把 `Mock Developer` 写进 demo store（`client/noop_steam.go`）。
7. **死代码占用真实维护成本**：`mysql`/`es`/`clickhouse`/`redis`/`database`/`cache`/`api`/`wire`/`domain/{event,factory}` 均不在 `cmd` 依赖图；`go build` 时会把 `clickhouse-go`、`go-elasticsearch`、`mysql`、`migrate`、`redis` 提升为 `go.mod` 直接依赖（本次构建已复现该 `go.mod` 变更，已还原）。`review`/`user` 仓储对应领域聚合已不在代码中。

### P2（一致性与体验）

8. **错误码风格不统一**：`GAME_NOT_FOUND`/`INVALID_REQUEST` 与 `not_found`/`invalid_input` 并存，前端需要两套解析（`web/frontend/src/api/platformParsers.ts` vs `gameCatalogApi`）。
9. **幂等键最小长度 16，但错误映射为 `INVALID_QUERY`**：`gamecatalog/idempotency.go:14-25` → `rest/game_catalog.go:227-228`，实测传入 13 字符 key 得到"目录请求参数无效"，对调用方不可诊断。
10. **同步 worker 空转**：2 个 worker × 100ms ticker（`gamecatalog/worker.go:10-14,128-142`），空闲时 20 次/秒唤醒；live 关闭时仍会启动（因 `liveSources` 含 steam）。
11. **前端与后端双轨**：`GamesPage` 用 `gameCatalogApi`，`useGames`/`gameApi` 无人引用；旧路由仍在服务，形成"永久兼容层"。
12. **`AGENTS.md` 目录说明漂移**：提到 `pkg/{esclient,steamapi,utils}` 与 `aggregate/{review,user}`，实际 `pkg` 只有 `errors`，review/user 已无实现。

## 7. 重构建议（小步、可验证）

> 原则：先"减少并存"，再"补测试"，最后才考虑替换存储实现。不建议现在把 `CatalogStore` 换成数据库。

| 步骤 | 改动 | 验证判据 |
|---|---|---|
| S0 | 对齐构建基线：`ci.yml` 的 Go 版本改为 `1.24.1`；覆盖率 job 先按实际口径统计（见 S6） | CI test/lint/build 三个 job 能跑通；`go build ./...`、`go test ./...` 本地通过 |
| S1 | 处置未接入基础设施：删除或移入 `internal/experimental`（用 build tag 隔离），同步清理 `wire.go`/`api/handler.go` | `go list -deps ./cmd` 输出不变；`go build ./...` 通过；`go.mod` 不再被自动提权（构建后 `git diff go.mod` 为空） |
| S2 | 收敛游戏模型：给旧路由加显式 `Deprecated` 标记并统计真实调用；确认无线下依赖后删除 `GameService`/`GameAgg` 写入路径与前端 `gameApi` 死代码 | 路由清单只剩一套 games API；`grep -r "gameApi" web/frontend/src` 为空；domain/application 测试数不减少 |
| S3 | 目录规则下沉：把 `UpdateFields`/`UpdateLink`/`Import` 中的字段与映射规则改为 `CatalogState.Apply*` 方法，删除 `game_updates.go:177-217` 的重复实现 | application 层不再直接赋值 `CatalogGame` 字段；新增 domain 单测覆盖覆盖/清除/修订冲突 |
| S4 | 持久化收口：抽 `persistence/atomicfile`（临时文件+Sync+Rename），并给 `platformfile` 加与 gamefile 一致的 flock | 双进程启动第二个实例失败并返回明确错误；`platformfile` 单测覆盖锁冲突与写失败回滚 |
| S5 | 统一错误映射与 code 风格，删除三套 mapper 中的两套 | `rest` 新增表驱动测试：每个 sentinel error → 固定 (status, code)；前端只需一套解析 |
| S6 | 补测试到门槛：优先 `gamecatalog`（导入/幂等/修订/任务）、`rest`（错误映射/分页）、`persistence`（写失败/损坏文件/锁冲突）；对确认不再维护的包先删除而非补测 | `go tool cover -func` 总计 ≥80%，且 CI gate 与口径一致 |
| S7 | 文档回写：`meta.game_storage` 改为 `json_file`；修订 ADR 0002 §7、`AGENTS.md` 当前接线段 | `curl /api/v1/platform/meta` 与文档一致；ADR 里不再出现已删除的实现 |

执行顺序建议：S0 → S1 → S3 → S4 → S5 → S6 → S2 → S7。S2 放后面是因为它需要确认前端/外部调用方，删除不可逆；S3/S4/S5 可以独立小 PR，每步都能单独跑 `go build ./... && go test ./...`。

## 8. 验证附录

环境说明：本机 Go 工具链为 1.25.1；默认 `/home/trae/.cache/go-mod` 存在损坏（stale file handle / 缺子目录），因此所有验证使用 `GOMODCACHE=/tmp/gomodcache`、`GOCACHE=/tmp/gocache`、`GOFLAGS=-mod=mod`。这不影响结论，但复现时需同样处理。

```
go build ./...            # 通过
go test ./...             # 全部通过（43 个测试文件）
go test -coverprofile=/tmp/cover.out ./...
go tool cover -func=/tmp/cover.out | tail -1   # total: 35.8%
go vet ./...              # 无输出
git status --short        # 干净
```

未能执行：`go test -race ./...`（环境无 C 编译器，`-race requires cgo`）。建议在 CI（ubuntu-latest 自带 gcc）补一次 race 运行，尤其是 `gamecatalog` worker 与 `platformfile` 并发路径。

运行验证（每次脚本内启停，避免遗留进程）：`PORT=18101..18106`、`GOSLING_DATA_DIR=/tmp/gosling-demo*`，覆盖 health / meta / 目录 sources/search/import/list/jobs / 旧 games CRUD+price+sync+on-sale+top-rated / platform products+orders+demo-pay+overview+integrations / metrics / 前端首页与深链。
