# GameStore 缺陷整改 Implementation Plan

> **For agentic workers:** 按任务逐项执行，根代理负责集成与最终 HTTP 验证。用户 AGENTS.md 的自主执行要求优先；不提交已有脏工作区，不请求重复许可。

**Goal:** 修复报告中的搜索截断、分页溢出与内存聚合竞态，并保证当前 memory/noop 启动路径可验收。

**Architecture:** 保留旧 GameRepository 给未装配的 MySQL/ES。新增明确要求完整查询和原子变更的 GameStore；内存实现持有独占快照，应用直接读仓储、在提交后发布本次事件。

**Tech Stack:** Go 1.24.1+、现有 Gin、Go 标准库、当前内存仓储及 noop 客户端；无新依赖。

## Global Constraints

- 保留当前 36 个 tracked 改动及用户未提交文件，不 reset、提交或改写历史评审结论。
- domain 不得导入 application/infrastructure；条件与事务结果类型位于 domain/repo。
- 不装配真实后端，不改 /etc，不重启 Docker，不删除旧容器。
- 原子回调只运行可信领域操作，无 I/O、无仓储重入；事件在锁外发布。
- 创建、修改、价格更新、删除、同步全部使用同一原子边界，失败不改变存储状态。
- 旧 Save/SaveAll 保留初始化/upsert 用途，不把 detached read→save 描述为原子更新。
- 旧缓存接口保持；当前服务移除冗余聚合缓存状态。

## Interfaces

```go
type GameStore interface {
    GameRepository
    Query(context.Context, GameQuery) (GamePage, error)
    Mutate(context.Context, string, GameMutation) (GameMutationResult, error)
}
type GameMutation func(*gameAgg.GameAgg) (*gameAgg.GameAgg, error)
type GameMutationResult struct {
    Game *gameAgg.GameAgg
    Events []gameAgg.DomainEvent
}
```

GameQuery 表达 Text、Genres、MinPrice、MaxPrice、OnSale、Developer、Publisher、Sort、Limit、Offset；默认 ID 升序，评分/时间排序使用 ID 作为决胜。GamePage 提供当前页及完整 total。Mutate 输入 nil 表示缺少记录，成功返回 nil 表示删除；提交副本不携带待发事件，结果携带本次事件及独立快照。

## Task 1: 回归保护

**Files:** `internal/application/service/game_search_test.go`、`internal/application/dto/game_dto_test.go`、`internal/infrastructure/persistence/memory/game_repository_test.go`。

- [x] 写断言：10,001 条第 101 页返回一条；结构化筛选总数完整；1,001 条打折游戏末页可达；最大 int 页码被拒；存取对象与仓储状态隔离。
- [x] 运行 `go test ./internal/application/... ./internal/infrastructure/persistence/memory`，保存明确业务失败日志到本轮 evidence，确认不是导入或编译错误。

示例断言：`len(result.Games) == 1 && result.Total == 10001`；`req.Validate()` 对最大 int 页码返回 InvalidInput；保存后修改传入对象不改变再次读取的内容。

## Task 2: 仓储边界

**Files:** 新建 `internal/domain/repo/game_store.go`、`internal/domain/aggregate/game/snapshot.go`；拆分内存仓储为写入、查询、旧查询适配三个文件。

- [x] 新接口与快照方法落地；复制所有聚合 slice，并保持时间、价格、事件语义。
- [x] 内存入库和读取复制；Mutate 在写锁内复制当前状态、执行领域回调、成功提交；失败丢弃；存储队列为空，返回当次事件。
- [x] Query 在读锁内完整筛选、排序和计数，只克隆当前页；以 `min(limit, len-offset)` 防切片加法溢出，拒绝负 limit/offset。
- [x] 旧 Search 与所有 MemoryGameQueryRepository 方法委托 Query，移除 1000/10000 上限。
- [x] 单测覆盖失败回调回滚、事件不重放、取消上下文、稳定排序及页边界。

## Task 3: 应用迁移与分页

**Files:** `internal/application/service/game_service.go`（保留构造和详情读取）；新增 `game_queries.go`、`game_commands.go`、`game_sync.go`；`internal/application/dto/game_dto.go`、`internal/app/app.go`。

- [x] `NewGameService(store GameStore, steam SteamAPIClient, publisher EventPublisher)` 明确所需能力，移除聚合缓存及冗余 queryRepo。
- [x] DTO 在乘法前检查 `(page-1) > MaxInt/pageSize`，返回 ErrInvalidInput；Sale 入口复用相同校验，REST 映射 400。
- [x] Search/Sale/TopRated 委托 Query；五条写路径全部 Mutate；Steam Fetch 在锁外，Merge 在锁内读取最新状态。
- [x] 事件仅从成功 MutationResult 发布，不从存储快照再次 PullEvents。
- [x] 回归测试及并发服务测试通过，覆盖重复创建、并发更新不同字段、事件数和读取竞态。

## Task 4: 验证与文档

**Files:** ADR、API 分页说明、本轮整改报告及 evidence。

- [x] `go build ./...`、`go vet ./...`、`go test -race -shuffle=on -count=1 ./...`；运行 make lint，环境失败如实记录并采用兼容工具链验证。
- [x] 通过真实 HTTP 进程亲自验证 CRUD、正常分页、最大 int 页码 400、打折列表；已有 noop 同步继续可用。
- [x] 检查改动的职责、DDD 方向、纯 LOC，确保无新依赖或运行产物残留。
- [x] ADR 记录查询与原子更新契约、无详情缓存和事件交付限制；新报告逐项关联旧发现、命令与验证缺口。

## 当前进度

1. 回归保护：completed（六项业务断言失败，日志 01-red-tests.log）。
2. 仓储边界：completed。
3. 应用迁移与分页：completed。
4. 验证与文档：completed（兼容 Go 1.26.4 下 build/vet/race/lint 通过；21 项真实 HTTP 场景通过；ADR、API、整改报告和证据落盘。全项目覆盖率及 Docker/真实后端缺口明确保留）。
