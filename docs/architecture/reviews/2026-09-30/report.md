# Gosling 项目巡检与架构评审报告

**评审结论：REQUEST CHANGES。** 本轮评审与报告交付已完成，当前工作区尚不满足变更批准及共享网络部署条件。已复现搜索截断、超大页码 500 和内存聚合竞态；Docker 构建与容器启动仍未验证通过。

| 项目 | 范围 |
|---|---|
| 评审开始／本次验证 | 2026-09-30／2026-10-01，Asia/Shanghai |
| 仓库 | `/home/evity/Repos/Gosling`，Go module `GList` |
| HEAD | `a16e4fee52cf44cf6a974e605e68f47c8f98249b` |
| 工作区 | 相对 HEAD 的 36 个 tracked 改动文件及相关未提交项目配置 |
| 源快照 SHA-256 | `c6b61938b897de4fc75e2d5f4581ac3af82553cbb35c80776e4e5933a1202cec` |
| diff SHA-256 | `05b3222a1de9c9265571134780f35b9b8f3a9ec45f111adea402f081c11cf665` |
| 本轮修改 | 仅评审文档、证据与隔离 QA 产物；未修改产品源码、系统配置或真实业务数据 |

证据采用当前冻结工作区，而非单独 HEAD。各分项及 [证据账本](lane-evidence.jsonl) 均绑定完整 SHA 和快照；已有未提交改动保留。文件行号对应该快照。

## 1. 关键结论

1. **Docker daemon 已运行。** 当前主要阻塞在镜像获取路径：daemon 代理连接 registry 超时；独立限时构建停在基础镜像阶段。8080 已被占用，是后续默认端口发布的独立阻塞。systemd drop-in 格式还存在风险，不能据此说当前 daemon 没运行。
2. **当前应用使用 memory/noop。** MySQL、Redis、ES、RabbitMQ 等未接入实际 NewApp。取消应用对未使用后端的健康等待合理，启动完整 17 服务栈不能替代应用验收。
3. **本轮新增搜索预取上限破坏结果完整性。** 10,001 条数据、第 101 页、每页 100 条，当前返回 0 条，HEAD 基线返回 1 条。
4. **既有并发与边界问题影响当前运行路径。** 内存仓储交付共享聚合指针，race 探针失败；最大 int 页码触发切片 panic 并返回 500。
5. **测试通过不代表巡检通过。** 应用和基础设施层覆盖率为 0%；lint 被工具链阻塞；前端构建和浏览器、容器、真实后端链路均有明确验证缺口。

## 2. Docker 未起来的原因

| 观察 | 当前证据 | 判断与处理顺序 |
|---|---|---|
| daemon 状态 | Docker Server 29.8.1 可响应，systemd active/running | 不是 daemon 未运行 |
| daemon 代理 | 192.168.5.11:7890；访问 registry 两次 HTTP 000、curl exit 28 | 镜像获取受阻，置信度高；检查并修正实际 daemon 代理 |
| shell 对照 | 192.168.5.24:7890；同一 registry 返回 401、exit 0 | shell 路径可收到响应；shell 能联网不能证明 daemon 路径可用 |
| 受限 Docker build | 25 秒停在 FROM golang:1.24-alpine，exit 124，项目镜像不存在 | 构建未通过；超时与代理证据一致，未获取完整 engine 拉取错误栈 |
| 默认端口 | *:8080 已监听；旧 Jenkins Created 状态保留 bind 冲突错误 | 构建后默认发布仍有冲突；当前占用进程未确定，不能断言是 Jenkins |
| systemd 配置 | UnitFileState=bad，proxy drop-in 的 section header 格式不合法 | 后续 reload/restart 风险，需独立修正；不是当前运行状态的反证 |
| Compose 配置 | GOSLING_PORT=8081 解析通过，gosling depends_on 为空 | 单独启动应用的配置有效；8081 可用性与真实容器启动尚需验收 |

旧 Jenkins 容器标签指向 `/home/evity/share/Repos/Gosling`，不应与当前工作区的 Gosling 应用混淆。当前仅执行独立项目的构建诊断，没有启动完整栈、删除旧容器、修改 /etc 或重启 Docker。[完整运行审计](runtime-audit.md)。

建议恢复顺序：修正 daemon 的代理路径及 drop-in 格式，验证基础镜像获取；确认选定宿主机端口空闲；只构建、启动 Gosling；检查容器 health、API 与静态资产。`GOSLING_PORT` 控制 Compose 宿主机发布，原生应用的监听端口使用 `PORT`，Vite 后端代理还需要同步配置。此顺序是后续整改建议，本报告不声称 Docker 已恢复。

## 3. 主要发现与整改优先级

P1 表示当前数据一致性或可达部署的高风险；P2 表示确定性功能缺陷或接入前必须解决的适配器问题；P3 表示巡检能力不足。来源与触发前提均单独列出。

### F1：P1，原有，内存聚合共享指针导致竞态

- **位置：** [内存仓储](/home/evity/Repos/Gosling/internal/infrastructure/persistence/memory/game_repository.go:25)、[缓存](/home/evity/Repos/Gosling/internal/infrastructure/cache/memory_cache.go:34)、[价格更新](/home/evity/Repos/Gosling/internal/domain/aggregate/game/game.go:140)。
- **证据：** FindByID/Save/缓存交付同一对象；map 锁释放后应用修改聚合。`go test -race` 探针报告 UpdatePrice 写入与 PriceHistories/CurrentPrice 读取的数据竞争，exit 1。[当前重跑日志](qa-evidence/60-s24-reconstructed-race-rerun.log)、[对应探针源](qa-evidence/58-reconstructed-race-probe.go.txt)。该探针通过仓储边界获取对象，未进行全量 HTTP 并发压测。
- **影响：** 当前 memory 模式可能出现历史或事件更新丢失、Save 前变更可见及读写竞态。HEAD 已存在，不归因于本轮新增。
- **整改：** 建立受锁或版本比较保护的原子聚合更新边界；读取和缓存返回独立深拷贝快照。仅复制读对象仍不能防止并发写覆盖。
- **验收：** 对同一 ID 并发更新与读取，race 无告警；更新次数、价格历史、版本及事件数符合定义，失败保存不改变可见状态。

### F2：P1，新增可达性叠加原有缺口，默认发布无认证写接口

- **位置：** [Compose 端口](/home/evity/Repos/Gosling/docker-compose.yml:8)、[REST 写路由](/home/evity/Repos/Gosling/internal/infrastructure/interfaces/rest/game_handler.go:24)。
- **证据：** 新增发布语法未指定 host_ip；原有写接口没有认证授权。主代理在隔离 native 服务上，无凭据创建获得 201、删除获得 204。[HTTP 复核](runtime-evidence/08-root-manual-http.txt)。未实测外部网络或容器发布。
- **前提与影响：** 容器启动且宿主机端口可由其他客户端访问时，任意可达客户端可修改运行实例的数据。当前是内存数据，不能夸大为现有生产数据库泄露。
- **整改：** 开发默认发布绑定 127.0.0.1；需要远程访问时显式启用，并为写操作配置认证和操作级授权。
- **验收：** 默认仅本机可达；远程配置下无凭据及无操作权限请求不能写入。

### F3：P2，本轮新增，搜索在筛选分页前被 10,000 条上限截断

- **位置：** [SearchGames](/home/evity/Repos/Gosling/internal/application/service/game_service.go:109)。
- **复现：** 10,001 条匹配记录，page=101、page_size=100；当前 total=10001、total_pages=101、returned=0，基线 returned=1。[当前重跑日志](qa-evidence/59-s22-reconstructed-cap-rerun.log)、[对应探针源](qa-evidence/57-reconstructed-cap-probe.go.txt)、[首次 HEAD 对照](qa-evidence/47-s22-baseline-cap.log)。首次临时探针源码已被删除，重建稿与其重跑证据明确分开标记，见 [复现说明](qa-evidence/README.md)。探针进程 exit 0 表示成功采集结果，不表示该行为符合预期。
- **影响：** 最后一页和超过预取窗口的记录不可获得；结构化筛选 total 仅反映截断子集。每次小页请求还增加应用层处理及分配，预取常量并未限制底层 O(N) 扫描。
- **整改：** 在现有领域查询接口增加独立于 DTO 的筛选条件，仓储执行完整筛选、稳定排序、计数和分页；消除固定全量预取。提高上限仍会截断。
- **验收：** 0、1、10,000、10,001 条场景及筛选子集总数正确；分页可重复且无遗漏或重复；只交付请求窗口。

### F4：P2，原有，超大页码造成整数溢出和 HTTP 500

- **位置：** [offset](/home/evity/Repos/Gosling/internal/application/service/game_service.go:105)、[pageBounds](/home/evity/Repos/Gosling/internal/application/service/game_service.go:171)、[DTO 校验](/home/evity/Repos/Gosling/internal/application/dto/game_dto.go:78)。
- **复现：** `page=9223372036854775807&page_size=100`，HTTP 500；Recovery 报 `slice bounds out of range [:-100]`。主代理再次复核并确认服务仍存活。[QA 请求](qa-evidence/48-s23-huge-page.log)、[主代理复核](runtime-evidence/08-root-manual-http.txt)。
- **分类：** HEAD 已有相同乘法与负偏移风险，本轮 pageBounds 未解决它。
- **整改／验收：** 使用溢出安全的计算及输入上限，无效分页返回明确 400；正常边界页和超出结果范围的空页不 panic。

### F5：P2，混合、尚未装配，适配器错误被静默丢弃

- **位置：** [MySQL 查询](/home/evity/Repos/Gosling/internal/infrastructure/persistence/mysql/game_repository.go:126)、[MySQL 恢复](/home/evity/Repos/Gosling/internal/infrastructure/persistence/mysql/game_repository.go:404)、[ES 调用方](/home/evity/Repos/Gosling/internal/infrastructure/persistence/es/es_game_repo.go:89)。
- **证据：** 本轮标签/类型查询错误新增 continue；日期与评分 setter 错误改为向上返回，但调用方继续沿用跳过失败记录的处理。真实查询可能成功返回不完整列表，total 仍包含丢弃项。
- **触发前提：** 接入对应仓储，且发生标签/类型查询失败或持久化记录违反日期、评分约束。当前 memory/noop 不受该适配器直接影响；未执行真实数据库故障注入。
- **整改／验收：** 返回带 ID 和操作上下文的错误，或明确部分成功协议及可观测信号；通过故障注入验证不会把数据丢失报告成完整成功。

### F6：P2，原有，前端参数名使搜索条件失效

- **位置：** [前端 API](/home/evity/Repos/Gosling/web/frontend/src/api/gameApi.ts:25)、[DTO](/home/evity/Repos/Gosling/internal/application/dto/game_dto.go:41)、[API 契约](/home/evity/Repos/Gosling/docs/api/games.md:79)。
- **证据：** 前端发送 keyword、genre，服务绑定 query、genres。主代理的 `query=DoesNotMatch` 返回 total=0，而 `keyword=DoesNotMatch` 返回 total=1。[HTTP 对照](runtime-evidence/08-root-manual-http.txt)。这是协议复核，未进行浏览器点击验收。
- **整改／验收：** 修正客户端参数映射，验证关键词和类型筛选缩小结果集；加客户端与服务接口契约验证。

### F7：P2，混合，前端静态发布与端口覆盖未完成集成

- **位置：** [静态服务](/home/evity/Repos/Gosling/cmd/main.go:41)、[Dockerfile](/home/evity/Repos/Gosling/Dockerfile:28)、[Vite 代理](/home/evity/Repos/Gosling/web/frontend/vite.config.ts:9)。
- **证据：** 本轮静态服务改为 web/frontend/dist；镜像原有打包过程仅包含二进制及 configs，没有 dist。Vite 固定 8080 是原有配置，本轮宿主机端口覆盖可将应用移到 8081，开发代理不会自动跟随。
- **影响：** 按当前 Dockerfile 构建的镜像不提供前端资产；切换宿主机端口时 Vite 可能仍访问错误后端。此为源码与配置证明，镜像尚未构建成功，不写成容器内实测。
- **整改／验收：** 明确前端纳入应用镜像或独立静态服务；提供可配置的 Vite 后端地址。验收首页与资源 200、浏览器无控制台错误，并在非 8080 端口完成搜索及 CRUD。

## 4. 其他架构债务与巡检缺口

| 项目 | 来源与证据 | 建议与验收 |
|---|---|---|
| 打折列表前置 1,000 条截断 | 原有 [FindOnSale](/home/evity/Repos/Gosling/internal/infrastructure/persistence/memory/game_repository.go:235)。1,001 条打折记录时当前 total=1000、末页为空；HEAD 当前页为空时以页长度返回 total=0，动态 total 对比不能单独证明同一总数算法 | 合并到统一查询接口。独立于搜索 10,000 回归归因，验证 1,001 条完整结果与 total |
| ES 恢复改变时间并重放旧事件 | 原有且未装配 [ToAggregate](/home/evity/Repos/Gosling/internal/infrastructure/persistence/es/game_document.go:79)；未恢复 UpdatedAt，普通 UpdatePrice 回放历史 | 领域提供无业务事件副作用的恢复入口；save/load 状态等价，事件队列为空 |
| 相同价格重复产生历史与事件 | 原有 [UpdatePrice](/home/evity/Repos/Gosling/internal/domain/aggregate/game/game.go:149)，不符合 AGENTS 的仅变化时追加约束；静态确认 | 定义金额与币种相等规则；重复相同价格不产生变化事件 |
| 输入与内存容量预算不足 | 原有 JSON 绑定无字节上限、DTO 无长度预算、内存 Save 无容量配额；未执行资源耗尽攻击 | 增加边界预算、容量及限速，分别验证拒绝条件 |
| 监控和健康语义不完整 | 原有 /metrics 返回 TODO，Prometheus 没有 Gosling 目标；/health 为固定进程响应 | 输出实际指标，配置抓取目标；按启用的运行模式定义 readiness，验证数据而非只检查 200 |
| 完整开发栈的网络默认值 | 原有多项宿主机发布与固定开发凭据，搜索服务关闭安全功能；共享网络可达时有风险 | 通过 profiles 按需启用；容器间服务不发布宿主机端口，开发管理面默认回环绑定 |
| 覆盖率不满足分层目标 | 聚合 97.4%、值对象 97.8%；应用与基础设施相关包 0%，其他领域包也有 0%；未计算整体覆盖率 | 优先补查询、并发、HTTP、适配器失败路径，重新计算各层及整体覆盖率 |

## 5. 架构优化路线

DDD 依赖方向当前符合约束。主要问题在查询接口能力、可变聚合的所有权和恢复语义，优先修复这些边界。

```mermaid
flowchart LR
  REST[REST / Gin] --> APP[Application GameService]
  APP --> DOMAIN[Domain 聚合与仓储接口]
  APP --> MEM[Memory 仓储与缓存]
  APP --> NOOP[Noop Steam / Publisher]
  MEM -. 实现 .-> DOMAIN
  REAL[MySQL / ES / Redis 等适配器] -. 实现但未装配 .-> DOMAIN
```

| 阶段 | 交付内容 | 完成标准 |
|---|---|---|
| 1. 恢复可重复启动 | Docker 代理与 drop-in、可用端口、单独应用入口；固定兼容工具链；开发回环发布 | 镜像构建、容器启动、health/API 通过；lint 能真正执行，记录工具版本 |
| 2. 修复当前查询与一致性 | 完善查询条件和总数接口；稳定分页；安全页码；原子聚合更新及读快照；前端参数对齐 | 大数据集、筛选总数、并发、HTTP 错误及端口变化场景通过 |
| 3. 完成部署与巡检能力 | 前端静态发布、真实指标、模式相关 readiness、资源预算 | 浏览器验收、资产访问、指标抓取和边界拒绝可观察 |
| 4. 按需接入真实后端 | 先选业务实际需要的存储，保留 memory 模式；无副作用聚合恢复、明确错误传播 | 适配器契约和 round trip 测试通过后再替换装配；无需一次启用所有基础设施 |

不建议以提高硬编码上限、立即拆微服务或同时接入所有数据系统解决现有缺陷。Wire 可在装配确实复杂时完成，当前手工 app.go 是清晰的组合点。真实事件发布前应另行定义保存与发布失败的交付语义，避免把 noop 的成功视为真实消息链路验收。

## 6. 验证结果

| 验证 | 结果 | 证据与限制 |
|---|---|---|
| go build ./...、go vet ./... | PASS | [build](qa-evidence/02-go-build.log)、[vet](qa-evidence/03-go-vet.log)，冻结 QA 副本 |
| 现有 go test ./...，重复 3 次 | PASS | [测试](qa-evidence/04-go-test.log)、[重复运行](qa-evidence/53-go-test-repeat.log)；不能覆盖无测试的应用路径 |
| go test -cover ./... | 执行 PASS，目标不足 | [各包覆盖率](qa-evidence/05-go-test-coverage.log)；未给出不存在的整体覆盖数字 |
| native HTTP CRUD、重复创建、坏 JSON、负价格、筛选、删除、noop 同步 | PASS | [QA](qa.md)；同步仅验证 NoopSteamClient 路径 |
| 主代理 HTTP 复核 | 通过基础流，确认缺陷 | [10 次请求](runtime-evidence/08-root-manual-http.txt)，亲自确认无认证写入、参数失配、metrics 占位及页码 500 |
| 10,001 条分页对照 | FAIL | 当前 returned=0，HEAD returned=1；探针命令成功与业务验收失败分别记录 |
| 超大页码 | FAIL | HTTP 500、恢复后的切片 panic，未导致进程退出 |
| 共享聚合 race | FAIL | race detector exit 1，重建源重跑再次失败；这是专门的复现探针，非现有全套测试失败 |
| make lint | BLOCKED | Go 1.27 与 Go 1.26 构建的分析工具不兼容，标准库 typecheck 错误 |
| 前端 npm run build／浏览器 | INCONCLUSIVE | `tsc: command not found`，依赖未安装；未执行浏览器验收 |
| Compose 解析与 Makefile dry-run | PASS | 端口覆盖及无后端 depends_on 正确，不等于服务已启动 |
| Docker 镜像、容器、真实数据库及 Steam 链路 | 未通过／未执行 | 限时构建受阻；未启动完整栈或向外部后端写入 |
| OpenSpec 验收 | INCONCLUSIVE | 只有配置模板，没有具体 proposal/spec/tasks |

## 7. 分项报告与批准条件

| 分项 | Verdict | 报告 |
|---|---|---|
| 目标与架构 | FAIL | [架构评审](goal-architecture.md) |
| 代码质量 | FAIL | [代码评审及来源校正](code-quality.md) |
| 安全 | FAIL | [安全评审](security.md) |
| 历史、文档与契约 | FAIL，均为继承问题 | [契约评审](context.md) |
| QA | FAIL，基础流通过但关键边界失败 | [场景、命令和证据](qa.md) |
| Docker 与运行审计 | FAIL，未确认容器可运行 | [环境审计](runtime-audit.md) |

批准当前搜索变更前，至少消除 F3 并通过完整分页、筛选总数及稳定排序验收；共享网络发布前解决 F2 和输入预算；当前服务运行质量应安排 F1、F4 作为优先整改。Dormant 适配器问题在接入前关闭。Docker、lint、前端与真实后端的缺口需用实际运行证据补齐，不能以配置解析或 native health 代替。

本报告保留已经证明的运行缺陷及环境阻塞，没有在评审中修复业务代码。测试服务已停止；日志、复现脚本和分项记录随报告保存。源代码差异 hash 的最终核对及清理证据见 [交付核验](delivery-check.txt)。
