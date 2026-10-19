# Gosling 核心架构整改与巡检复核报告

日期：2026-10-02。范围：当前 memory/noop 运行路径的查询、分页和聚合更新。

**结论：本轮核心整改通过。** 已关闭原评审 F1、F3、F4 在当前运行路径中的问题，同时修复打折列表及旧内存查询的 1,000 条截断。项目整体的部署、安全、前端与真实后端验收仍有缺口，不能据此批准共享网络部署。原始 [评审报告](../../reviews/2026-09-30/report.md) 保留，作为整改前的事实记录。

## 1. 缺陷与整改结果

| 原发现 | 根因与改动 | 验收结果 |
|---|---|---|
| F1：内存聚合共享指针、并发丢失更新 | 聚合 slice 与仓储读写都交付独立快照；新增 Mutate，在写锁内读取最新状态、执行领域操作并提交 | 存取隔离、回调失败与取消回滚、重复创建、不同字段并发更新、价格历史及事件计数测试通过；race 检查通过 |
| F3：搜索先取 10,000 条再筛选分页 | GameStore.Query 完整筛选、计数、排序后分页，移除固定预取 | HTTP 写入 10,001 条，搜索与筛选的第 101 页都返回最后一条，total=10001 |
| F4：页码乘法溢出导致 500 | DTO 在乘法前校验；仓储切片长度计算避免加法溢出；REST 映射无效输入为 400 | 搜索与打折入口的最大 int 页码均返回 400；正常超出末页返回空列表及完整 total |
| 打折列表及旧查询 1,000 条截断 | 旧 MemoryGameQueryRepository 的全部查询委托统一 Query | 单测验证 1,001 条末页；HTTP 中 1,001 条新打折记录加一条已有记录，total=1002，末页返回两条 |

修复前先运行回归断言，确认六项业务失败，而非编译失败：[失败日志](evidence/01-red-tests.log)。修复后保留相同断言，并补齐命令、查询、事件、上下文取消和并发边界测试。

## 2. 架构优化

```mermaid
flowchart LR
    REST[REST / Gin] --> APP[GameService]
    APP --> PORT[domain/repo GameStore]
    MEM[MemoryGameRepository] -. 实现 .-> PORT
    MEM --> AGG[GameAgg 独立快照]
    APP --> STEAM[SteamAPIClient / noop]
    APP --> PUB[EventPublisher / noop]
```

- **明确所需能力：** GameStore 在领域层定义完整查询与原子变更契约，应用依赖它；domain 没有反向依赖 application 或 infrastructure。旧 GameRepository 保留给未装配适配器。
- **减少重复状态：** 应用详情直接读取仓储快照，移除冗余聚合缓存与查询仓储依赖。构造依赖从五项收敛到 GameStore、SteamAPIClient、EventPublisher 三项。
- **统一写入边界：** 创建、资料修改、价格更新、删除、同步都进入 Mutate。Steam Fetch 在锁外执行，合并在锁内使用最新本地状态。失败不提交。
- **明确事件所有权：** 存储副本清空待发事件，仅把本次事件作为 MutationResult 返回，应用在提交后、锁外发布，防止读取或后续变更重放旧事件。
- **按职责拆分：** 应用拆为构造与详情、查询、命令、同步；内存实现拆为写入、查询、旧接口适配。没有引入新依赖或接入真实数据库。

契约、取舍和限制见 [ADR 0001](../../adr/0001-memory-game-store.md)。分页协议更新见 [API 文档](../../../api/games.md)。

## 3. 验证证据

下表的 build/vet/race/lint/cover 命令使用 `GOTOOLCHAIN=go1.26.4`。系统默认 Go 1.27.1 与现有 golangci-lint 的构建版本不兼容，因此不能把本轮结果描述为无条件的默认工具链通过；没有改系统安装或 go.mod/go.sum。未在 go.mod 声明的 Go 1.24.1 工具链下独立验证。

| 检查 | 结果 | 证据 |
|---|---|---|
| `go build -p 4 ./...` | exit 0 | [构建](evidence/10-build-final.log) |
| `go vet -p 4 ./...` | exit 0 | [静态检查](evidence/11-vet-final.log) |
| `go test -p 4 -race -shuffle=on -count=1 ./...` | exit 0，无 race 报告 | [最终测试](evidence/19-race-final.log) |
| `make lint` | exit 0，0 issues | [最终 lint](evidence/18-lint-final.log) |
| `go test -p 4 -cover ./...` | exit 0 | [覆盖率](evidence/20-coverage-final.log) |
| LSP 错误诊断 | application、domain、memory、REST 均为 0 错误 | [诊断记录](evidence/21-lsp-final.txt) |
| 原生 code-reviewer 静态复核 | PASS，限本轮核心整改 | [复核记录](code-review.md) |
| 根代理真实 HTTP 验收 | 21 项场景记录全部通过 | [请求与响应](evidence/08-manual-http.jsonl)、[进程摘要](evidence/14-server-summary.log) |

包覆盖率：应用 DTO **90.0%**，应用 service **85.8%**，游戏聚合 **98.6%**，游戏值对象 **97.8%**，内存 persistence **90.1%**，REST **36.8%**。其他多个包仍为 0%；这些包级数据不能证明各层或全项目达到目标，未计算整体覆盖率。

### 真实运行验收

根代理使用系统默认 Go 1.27.1 构建并运行当前源码的独立原生服务，监听 19083，以 HTTP 写入和读取验证。累计 13,048 次响应：200×2039、201×11003、204×1、400×3、404×1、409×1；进程摘要没有 500 或 recovered panic。该二进制不是 race 构建，竞态判断依据上表 Go 1.26.4 下的独立 race 测试。

- 验证 health、创建、重复创建 409、无效 JSON 400、价格变化、组合筛选、分页稳定顺序、删除后 404、noop 同步。
- 10,001 条数据的完整末页与筛选总数通过；同一静止数据集重复请求第一页及下一页，ID 顺序一致。
- 两次初始价格之后，24 次并发价格更新全部成功，最终历史长度为 26；没有丢失这些更新。
- 服务已停止，临时二进制与日志已删除，测试数据随内存进程销毁。清理登记见 [runtime.json](runtime.json)，最终核对见 [交付检查](delivery-check.txt)。

## 4. Docker 启动原因与未关闭事项

本轮没有修改 daemon 配置、重启 Docker 或启动完整基础设施栈。下面沿用 **2026-10-01** 的 [运行审计](../../reviews/2026-09-30/runtime-audit.md)，不是今日重新验证的状态：

1. 当时 Docker daemon 已运行。镜像获取主要受 daemon 代理 `192.168.5.11:7890` 到 registry 的超时阻塞；shell 的 `192.168.5.24:7890` 对照路径可收到 401，不能用 shell 联网推断 daemon 联网。
2. 25 秒独立构建停在 `FROM golang:1.24-alpine`，exit 124，未产生项目镜像或容器。超时与代理证据一致，但没有完整 engine 拉取错误栈。
3. 当时 8080 已占用，旧 Jenkins 容器保留 bind 冲突错误；未确认当前占用进程身份。构建完成后，默认端口发布仍需单独核验。
4. systemd proxy drop-in 还有格式问题。应修正真实 daemon 代理及 drop-in、确认空闲发布端口，再验证基础镜像获取、单独 Gosling 构建、容器 health/API 和静态资源。**Docker 恢复仍未验收通过。**

下列原评审项仍未整改：F2 无认证写接口及默认全接口发布；F5 未装配适配器的错误处理；F6 前端 keyword/genre 与 API query/genres 不一致；F7 静态资源打包及端口覆盖集成；输入/容量预算、真实 metrics/readiness、相同价格重复事件、ES 无副作用恢复、完整栈网络默认值。本轮未修改 UI，未做浏览器验收，也未验证真实 MySQL/ES/Redis/MQ。

### 当前设计的边界

- 全局仓储锁保证单进程提交；完整扫描和持锁排序不是大规模吞吐方案，后续优化需要测量。
- 同一静止数据集有稳定排序；并发增删时，跨请求 offset 翻页没有一致快照保证。
- Save/SaveAll 保留显式 upsert 语义；调用方自行 Find→修改→Save 不具有原子合并保证。
- Mutate 回调只允许可信同步领域操作，不能执行 I/O、仓储重入或异步修改。
- 事件仍是提交后最佳努力发布，没有持久 outbox，不保证外部投递可靠性、跨请求顺序或保存与消息发布的分布式原子性。
- MySQL/ES 尚未实现新 GameStore 契约，不能直接替换内存实现接入当前服务。

## 5. 交付与源码身份

| 文件组 | 主要文件 |
|---|---|
| 领域契约及快照 | [game_store.go](../../../../internal/domain/repo/game_store.go)、[snapshot.go](../../../../internal/domain/aggregate/game/snapshot.go)、game.go |
| 内存查询和变更 | [game_repository.go](../../../../internal/infrastructure/persistence/memory/game_repository.go)、game_query.go、game_query_repository.go |
| 应用与装配 | [game_service.go](../../../../internal/application/service/game_service.go)、game_queries.go、game_commands.go、game_sync.go、game_dto.go、app.go |
| HTTP 边界与测试 | game_handler.go、应用/领域/内存/REST 回归测试 |
| 决策与协议 | ADR 0001、docs/api/games.md、本报告及 evidence |

未提交代码；既有未提交改动保留。执行计划见 [整改计划](../../../superpowers/plans/2026-10-02-game-store-remediation.md)，过程记录见 [journal.md](journal.md)。

- HEAD：`a16e4fee52cf44cf6a974e605e68f47c8f98249b`。
- 最终源码清单 SHA-256：`249aad8e9dbc951f866c91395b9f31f9f2f2823dc3a498e31e1d55d17528f4c6`，覆盖 64 个 Go 与产品配置文件，含新建未跟踪 Go 文件。
- Tracked diff SHA-256：`4af01205a9cea1442b3183cef36e4719d82588aef00ca40b22c7dbfafd9dc637`。
- 子代理复核清单为 `f62b2c5262a842e6170633bd1b4942fef63761f3c5c8d076d8b82853a9e0cd12`；随后仅纠正三处测试失败提示的拼写，产品代码和测试条件未变。根代理另外记录最终验证，未将子代理复核冒充为最终清单审查。

身份与证据关联见 [source-manifest.json](source-manifest.json)、[snapshot.txt](snapshot.txt)、[lane-evidence.jsonl](lane-evidence.jsonl) 和 [review-transition.json](review-transition.json)。
