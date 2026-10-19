# 游戏聚合第一阶段交付报告

- 日期：2026-10-18
- 范围：已批准设计中的 Demo 游戏聚合闭环；保留原 all-in-one 学习工作台。
- 工作方式：在已有未提交改动的共享工作区中实现，未创建提交。

## 已交付

| 区域 | 实现 |
| --- | --- |
| 游戏目录 | 稳定的本地游戏 ID；来源 ID 单独映射，确认导入、映射冲突和修订校验 |
| 来源观测 | 带来源与映射修订的资料、评分、报价、玩家样本和来源状态模型；当前详情取有效映射的最新观测，旧观测留在持久化历史中 |
| 数据持久化 | Demo / Live 独立 JSON 文件，进程写锁、大小上限、原子替换；损坏文件或未知 schema 启动失败 |
| 应用与 API | 发现候选、确认导入、分页查询、人工字段覆盖与恢复、来源更换、同步任务及幂等记录 |
| Games 页面 | Library、Discover、Sync jobs、游戏详情、来源确认、更换链接、地区报价筛选、错误重试和模式切换 |
| 兼容路径 | 旧 `/api/v1/games` 使用同一 Demo 文件仓储，保留旧 DTO；`NewApp` 保留内存装配路径 |

实现沿用 domain → port、application 编排、infrastructure 适配的分层，没有新增第三方依赖。主要文件：

- `internal/domain/aggregate/game/catalog*.go`、`internal/domain/repo/game_{catalog,sources}.go`
- `internal/application/gamecatalog/`、`internal/application/{dto,assembler}/game_catalog.go`
- `internal/infrastructure/persistence/gamefile/`、`internal/infrastructure/client/gamesources/`
- `internal/infrastructure/interfaces/rest/game_catalog.go`、`internal/app/{learning,router}.go`
- `web/frontend/src/{api/gameCatalogApi.ts,types/gameCatalog.ts,pages/GamesPage.tsx,pages/games/}`、`web/frontend/src/App.css`

API 契约见 [游戏 API](../../../api/games.md)，存储与来源设计见 [ADR 0004](../../adr/0004-game-catalog-source-provenance.md)。

## 来源接入的实际状态

| 来源 | 本阶段状态 |
| --- | --- |
| Demo | 可用：3 个明确标记的虚构候选，搜索、导入、资料、评分、报价及同步；不调用外部 API |
| IGDB / Steam / ITAD | 游戏聚合适配器尚未实现；工作台已有的独立 IGDB 代表性动作继续保留 |
| OpenCritic / Metacritic | 授权、接口或数据访问方式仍待核实；当前没有实际评分抓取 |
| SteamDB | 未接入 |

Live 默认关闭；来源清单仍可查询。打开 Live 开关也不会自动获得尚未实现的适配器，Demo 数据不会回填到 Live。真实来源的凭据、网络、账号权限与数据均未做端到端验证。

## 验证结果

本机使用 Go 1.26.4。已执行并通过：全量 `go test ./...`、核心目录包 `go test -race`、`go build ./...`、`go vet ./...`、`make lint`（0 issues）；前端 `npm run build` 和 `npm run lint` 通过。

最终资料类型与平台同步补丁后，再次通过 Go build / vet / lint 和完整浏览器流程；该补丁未新增或重跑自动化测试。未测量本阶段覆盖率，不声明达到项目覆盖率目标。

### 实际服务与浏览器

服务使用独立临时数据目录和 `127.0.0.1:19133`，不触碰使用者已有目录。浏览器通过本机现有 Playwright / Firefox 驱动，没有增加项目依赖；仅在验收客户端绕过本机代理访问 loopback。

| 场景 | 观察结果 |
| --- | --- |
| HTTP 搜索 → 导入 → 详情 → 同步 → 任务列表 | 分别返回 200 / 201 / 200 / 202 / 200 |
| 导入幂等重放 | 保留首次状态码与 `created` 语义；冲突规则经应用测试与独立复核 |
| 旧路由与 Live 开关 | 旧路由返回 200，带 Demo 标识；Live 来源清单 200，关闭状态下 Live 查询 403 |
| 重启读取 | 目录、评分 0 与两条同步记录保留，评分 0 未被转换为缺失值 |
| 浏览器操作 | 搜索、确认对话框及 Escape、导入、编辑恢复、来源更换、两次同步、地区筛选、Live 隔离、503 后重试均通过 |
| 更换来源后的资料 | 名称、描述、类型与平台更新；已有人工覆盖保留；本地版本身份不被自动改写 |
| 重复同步 | 当前详情仍为 1 张评分卡与 1 条报价，未重复堆叠历史记录 |
| 最终 HTTP 跨来源资料同步 | 更换为 Zero Signal 后平台为 PC / Linux、类型为 Strategy、评分为 0、报价为空；包含合法 `no_data` 的任务为 `succeeded`，共保留三条任务 |
| 响应式页面 | Library / Discover / Jobs / Detail 在 1280、768、375 三种宽度下 `documentWidth == viewportWidth` |
| 浏览器错误 | 未捕获异常 0，console error 0 |

同步任务准确区分 `succeeded`、`partial`、`failed`：Demo 不支持玩家数，页面同时请求四类能力时显示“部分完成”；合法 `no_data` 不会伪造最近有数据的时间。第一阶段任务在请求内完成，返回 202 时已是终态。

已人工查看最终截图：[桌面详情](artifacts/detail-1280.png)、[手机详情](artifacts/detail-375.png)、[手机同步任务](artifacts/jobs-375.png)。

### 复核中修正的问题

- 幂等导入重放的 `created` 与状态码保持一致。
- 来源无数据时保留真实的上次数据时间。
- 部分能力不支持时显示部分完成。
- 资料同步保留手动覆盖，并补齐类型、平台的数据链和切片深拷贝。
- 来源更换使用映射修订与真实候选修订，避免把游戏修订当作映射修订。
- 修复 Library 重试、跨模式旧详情残留和手机任务 ID 横向溢出。

独立只读复核已检查上述后端行为、最后的切片数据链及 API 文档一致性，没有剩余阻断发现。

## 边界与后续阶段

- 文件仓储适用于本机学习与单实例运行；历史持续增长，当前文件大小上限为 64 MiB，未实现历史压缩或数据库迁移。
- 同步记录已持久化，但没有独立后台 worker、真实来源限流与重试，也未验证生产多实例运行。
- 旧观测保存在文件历史中，当前 UI 展示有效映射的最新数据；完整历史查询与趋势页面属于后续阶段。
- 下一阶段按原设计接入 IGDB，再实现 Steam / ITAD；OpenCritic / Metacritic 需先核实访问授权。设计中的后续阶段没有在本报告中标为完成。
- 本阶段没有重新启动或验收 Docker 基础设施栈，也没有改动部署环境。
- 本阶段涉及的文件通过空白检查。整个共享工作区仍有先前 `.golangci.yml` 的文件末尾空行提示，该无关改动未修改。

本阶段实现与验收完成；临时服务、验收数据、浏览器脚本及调试记录在报告保存后清理，保留以上截图证据。
