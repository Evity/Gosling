# 游戏聚合第二阶段交付报告

- 日期：2026-10-18
- 范围：按已批准的多来源设计，实现 IGDB 和 Steam Live 目录、后台同步与页面闭环。
- 共享工作区：保留第一阶段和此前 all-in-one 改动，没有创建提交、增加第三方依赖或接入 blog 项目。

## 交付内容

| 区域 | 本阶段结果 |
| --- | --- |
| IGDB | 名称搜索、修订确认导入、资料、用户评分和媒体汇总评分；Twitch token 缓存、校验和失效刷新，与原工作台动作复用客户端 |
| Steam | 明确 AppID 导入或关联；官方评论摘要、当前玩家数和新闻；公共读取不需要 API key |
| 来源真实性 | Steam 本地候选显示未验证名称与版本；IGDB 的 Steam ID 仅作为建议，必须确认。多评分指标独立保存，缺失与真实 0 分开 |
| 后台任务 | 原子持久化入队和幂等记录、两个本地 worker、同游戏串行、逐能力结果、取消、启动恢复、90 秒总预算 / 15 秒读取预算 |
| 一致性 | 入队校验映射和人工修订；读取前与提交时再次校验，迟到结果不能覆盖人工修改或新映射。提交成功后才发布本地任务修订 |
| Games 页面 | 来源选择和配置状态、Steam 显式确认、异步轮询和取消、多评分原始样本、玩家数、新闻、逐来源状态及错误 |

保持 Demo / Live 文件和身份隔离，沿用 schema 1 的可选字段扩展。原 `/api/v1/games` 和内存装配路径继续保留。

主要实现文件：

- `internal/domain/aggregate/game/catalog*.go`、`internal/domain/repo/game_sources.go`
- `internal/application/gamecatalog/{service,imports,live_jobs,worker*}.go`、DTO 与 assembler
- `internal/infrastructure/client/igdbclient/`、`client/gamesources/`、共享 connectors IGDB 动作
- `internal/app/learning.go`、`internal/infrastructure/interfaces/rest/game_catalog.go`
- `web/frontend/src/pages/games/`、`GamesPage.tsx`、`api/gameCatalogApi.ts`、`types/gameCatalog.ts` 与目录样式

配置见 [来源设置](../../../setup/game-sources.md)，契约见 [API](../../../api/games.md)，模型见 [领域说明](../../../domain/game.md)，架构见 [ADR 0005](../../adr/0005-live-game-source-workers.md)。

## 接入与验证状态

| 来源 | 实现状态 | 实际验证 |
| --- | --- | --- |
| Demo | 保留完整本地闭环 | HTTP 驱动验证隔离、确认导入、同 provider 目标关联及重放 |
| IGDB | 已实现，需 `TWITCH_CLIENT_ID` / `TWITCH_CLIENT_SECRET` | 实际适配器对本地 HTTP fixture 验证认证、字段解析、两个评分、合法零值、候选修订及 Steam 建议；未使用真实账号验证 |
| Steam | 已实现公开评论、人数、新闻；名称搜索、商店资料与报价不支持 | 实际公共 API、实际 HTTP 服务及 Firefox 页面通过 |
| ITAD | 后续阶段 | 未接入 |
| OpenCritic / Metacritic | 仍待访问授权及端点核实 | 未接入；IGDB 媒体汇总没有冒称其评分 |
| SteamDB | 未接入 | 无网页抓取 |

Steam 评论使用官方替代的 `IUserReviewsService/GetAppReviews/v1`，没有以已弃用的 `/appreviews` 作为实现核心。公开新闻中的已知 Steam CDN 路径经精确匹配转换为官网新闻路径，其他不受信任 URL 不直接展示。来源依据和官方文档链接保存在来源设置中。

## 手工验收证据

### 适配器与真实 HTTP fixture

使用临时 Go 驱动，实际调用源适配器、文件仓储、应用服务和 Gin HTTP 路由，最后一次以 `go run -race` 运行通过，没有竞态报告。fixture 明确是本地构造数据，不计为真实 IGDB 接通。

| 场景 | 观察结果 |
| --- | --- |
| IGDB 搜索与读取 | 用户评分 0、媒体汇总 88 为两个指标；Steam 570 只是建议；重复请求共用一次缓存 token；真实来源 URL 保留 |
| 导入及重放 | 首次与原键重放均保持 201 / created:true；明确关联已有目标返回 200 / false，重放一致 |
| 同 provider 关联 | 目标仅一个当前映射，修订递增；换为零分样例后评分 0 仍可见 |
| IGDB + Steam 异步同步 | 8 个能力结果独立保存；支持与不支持混合为 partial；详情 3 个评分、0 个当前玩家、1 条新闻 |
| 来源执行中编辑 | 人工名称保留，迟到的玩家数 33 被拒绝，原 0 样本仍可见 |
| 运行中取消 | HTTP 返回 canceled，迟到结果不再写入；Close 正常结束 |
| 旧进程恢复 | 旧 running 任务启动后变为 interrupted；Live 游戏未进入 Demo 文件 |

另一个临时 SDK 驱动使用两个慢来源、八项读取，实际运行完整的内部预算：`duration=1m30s status=partial results=8`。剩余未执行项记录 `SOURCE_TIMEOUT`，未被误报为 succeeded，Close 无错误。随后将请求自身的 deadline 错误也归类为 SOURCE_TIMEOUT，并通过最终 build / vet / lint。

### 真实服务与浏览器

独立临时数据目录、`127.0.0.1:19134`、Live 开启；仅为验收进程清空 Twitch 凭据，未改变用户环境或项目凭据。浏览器使用已有 Playwright / Firefox，无新增依赖。

- Steam AppID 570：在页面搜索、确认导入、同步后，显示好评率约 **80.43%**、**993,579** 名在线玩家和 **3** 条新闻。这些是验收当时的动态观测，不是固定产品数据。
- 同一目录重启后，Live 仍有 1 个游戏、Demo 仍为空；再次仅请求 Steam 新闻、玩家数、评分，三项均成功，任务 succeeded，没有重复当前快照。见 [重启 HTTP 记录](artifacts/restart-http.json)。
- 最终真实页面点击 Sync jobs 取消按钮返回并显示 canceled，未捕获异常 0，见 [取消操作记录](artifacts/cancel-ui.json)。
- 页面实际操作通过：编辑与恢复资料、更换候选后 Escape 不写入、Demo 空目录隔离、IGDB 缺配置提示、AppID 0 被拒绝。
- Library / Discover / Jobs / Detail 在 1280、768、375 宽度下均无横向溢出，共 12 项检查。未捕获异常 0，console error 0。
- HTTP 明确观察：健康检查 200；IGDB 缺配置 412 / SOURCE_NOT_CONFIGURED；Steam AppID 0 为 400 / SOURCE_INVALID_QUERY。

已人工查看 [桌面详情](artifacts/detail-1280.png) 与 [手机详情](artifacts/detail-375.png)。另保留 [手机任务](artifacts/jobs-375.png)、[非法 AppID](artifacts/discover-invalid-appid-375.png) 和 [浏览器观测 JSON](artifacts/browser-qa.json)。

### 静态检查与测试边界

使用 Go 1.26.4，最终 `go build ./...`、`go vet ./...`、`make lint` 通过，lint 为 0 issues；前端 `npm run build` 和 `npm run lint` 通过。本阶段涉及文件的空白检查通过。当前无新增自动化测试；本轮主要使用手工适配器 / HTTP / 浏览器驱动和静态检查，不声明自动化覆盖率或全量测试通过。实现中一次既有定向测试暴露目标关联兼容性回归，已修复并以 HTTP 目标关联及重放场景确认；既有测试没有删除或改弱，本轮未再执行全量测试。

### 复核中修复的问题

- 关闭 worker 时 channel 字段提前清空导致的 panic，改为捕获本地完成通道并等待。
- 入队请求幂等指纹和活动任务工作指纹分开；补齐映射、人工修订 CAS。
- 来源读取前后均校验映射；保留 Retry-After、真实来源 URL 与成功数据时间。
- 同 provider 目标关联保持原 200 / created:false 语义和单一当前映射。
- 真实 IGDB `www.igdb.com` 来源链接加入精确白名单，不扩大为任意子域。
- 90 秒预算耗尽不会误报成功，剩余能力保存超时结果。
- 未确认的 Steam 版本不再显示为标准版；前端类型和异步回调防止模式切换后的旧结果覆盖。
- 真实页面取消请求因空 POST 缺少 JSON Content-Type 被原写入校验拒绝为 415；取消动作改发空 JSON，保留服务端校验。

独立只读复核已确认本阶段所报告阻断关闭。

## 剩余边界与下一阶段

- IGDB 缺少真实凭据验收，尚不能声明账号权限或实际网络已接通；配置齐全状态与连接验证状态分别显示。
- 文件队列适用于本机单实例学习；未实现多实例租约、定时调度、历史压缩、数据库迁移或完整历史趋势页。历史仍受现有 64 MiB 文件上限约束。
- 下一阶段是 ITAD 地区与币种报价、明确版本 / 商店范围、价格历史；其他评分源需先核实访问条件。
- 本轮没有重新验收 Docker 基础设施、生产部署或外部写入，也没有修改 blog 项目。
- 共享工作区有此前未提交内容；全局空白检查已有 `.golangci.yml` 末尾空行提示，本阶段涉及文件单独检查。

本阶段已完成。验收服务已正常退出，临时数据、驱动和调试记录已清理；报告、截图与脱敏观测记录保留在本目录。
