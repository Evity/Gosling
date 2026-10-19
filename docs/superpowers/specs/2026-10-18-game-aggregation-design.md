# Gosling 游戏聚合设计草案

- 日期：2026-10-18
- 状态：Draft，供评审；本文描述拟实现行为，不代表功能已经接入
- 用户目标：在现有 all-in-one 学习工作台内，设计真实游戏资料、评分、价格与 Steam 数据的聚合闭环
- UI 契约：[根 DESIGN.md](../../../DESIGN.md)
- 本次交付：产品与技术设计、接口草案、实施顺序及验收标准；执行计划在设计确认后编写

## 1. 当前事实与目标

当前注册 19 个通用 Provider。Steam 同步使用 Noop；Metacritic/OpenCritic 只有接口与字段；IGDB 已有搜索适配器，但只输出执行记录。游戏仓储仍为内存，旧 MySQL 实现没有完整 `GameStore.Query/Mutate` 能力，并把聚合 ID 当作 Steam AppID。

依据：[app 装配](../../../internal/app/app.go)、[评分接口](../../../internal/infrastructure/client/interfaces.go)、[IGDB](../../../internal/infrastructure/client/connectors/catalog_live.go)、[平台执行](../../../internal/application/service/platform_runs.go)、[GameStore](../../../internal/domain/repo/game_store.go)、[MySQL 仓储](../../../internal/infrastructure/persistence/mysql/game_repository.go)。源码事实优先于旧文档里的能力描述。

目标闭环：**发现游戏 → 确认版本与来源映射 → 导入本地库 → 按来源同步 → 展示评分/价格/人数及来源 → 重启后继续使用**。已有商品、支付、通知、Supabase 和文件等模块继续作为学习工作台的其他功能。

默认假设：单用户共享工作台、单进程、本地学习、中文内容优先、桌面与 375px 手机可用；无凭据时可以完整操作 Demo。对外部署继续沿用现有 Admin token、Origin 检查与 Live gate。

## 2. 方案比较与推荐

| 方案 | 收益 | 成本与限制 | 结论 |
| --- | --- | --- | --- |
| A. 模块化单体 + 独立游戏文件仓储 | 无新增服务或依赖，Demo 与 Live 都可持久化，容易观察 DDD 与同步行为 | 单写者、数据量有界、历史查询与整文件写入性能有限 | **本草案推荐** |
| B. 模块化单体 + MySQL 游戏仓储 | 事务、索引与历史查询更适合持续采集 | 要先补完整 GameStore 契约、模型映射和迁移；本地启动需要数据库 | 数据量增长后的替换适配器 |
| C. Supabase/PostgreSQL 作为游戏主库 | 可学习云端数据库与 RLS | 增加数据库配置、身份与数据隔离决策；当前 Supabase 笔记功能不等于游戏仓储 | 独立后续设计选项 |

A 与当前本地学习方向一致。文件仓储必须完整实现已有原子更新和查询语义；不能通过 `Find → Save` 拼出伪原子操作。旧 MySQL 仓储不能直接接入新服务。本文不引入新的 SDK、ORM、路由库、队列或图表依赖；当前实际 MySQL 客户端使用 `database/sql`。

## 3. 数据源与能力边界

| 来源 | 本设计用途 | 接入状态与规则 |
| --- | --- | --- |
| IGDB | 文本搜索、名称/简介/封面/平台/发行日期、IGDB 评分、外部 ID | 扩展已有适配器；使用正式 v4 API；Twitch token 缓存；Steam 映射读 `external_game_source`，不依赖已弃用 `category` 枚举 |
| Steam 官方接口 | 当前在线人数、评论汇总与分页、新闻；成就可作为后续能力 | 新增读取适配器；不是 SteamDB；公开方法与需 key 的方法分别描述能力 |
| IsThereAnyDeal（ITAD） | 商店报价、历史低价、价格历史、Steam ID 对应查询 | 新增适配器；所需 API key/端点权限不足时逐能力显示不可用 |
| OpenCritic | 分来源评分与样本数 | 预留评分端口与来源卡；查询服务、授权、套餐和样本响应核实后才启用 Live |
| Metacritic | 分来源、分平台评分 | 本次未核实官方公开数据 API；保留外链与条件能力，不把第三方爬虫当作官方 API |
| SteamDB | 跳转查看对应 Steam App 页面 | 仅外链。官方未公布通用开放 API，且不允许自动抓取 |
| Steam Store 未文档化端点 | 可选的商店元数据补充研究 | 不作为核心资料/价格的可用性前提；若后续采用，单独记录实验性质与失败边界 |

Steam 文本搜索不虚构为现成官方能力：**文本发现主要走 IGDB；Steam 输入以明确 AppID 或已确认映射为入口**。输入 AppID 不会授权读取该账号的私有库。

游戏来源使用专用领域端口。现有通用 Integrations 的动作与 Activity 投影可复用同一基础设施客户端，但游戏同步不能从展示用 `Item.Title/Subtitle` 反向恢复领域数据。新增 Steam/ITAD 后再更新目录数量；当前仍是 19 个。

## 4. 信息架构与页面

保留现有十个顶层页签，增强 Games 内部导航：**我的游戏、发现与导入、同步任务**。详情位于 Games 内，返回时保留搜索与页码。Integrations 显示来源能力与配置，Activity 记录任务摘要。

拟新增 hash 路由：`#games` 兼容入口；`#games/library`、`#games/discover`、`#games/jobs`、`#games/{id}/{overview|ratings|prices|activity}`。`mode`、地区、币种位于 hash query；路由解析需要显式扩展当前 `navigation.ts`。在线人数和新闻是概览区块，来源映射位于详情“数据来源”抽屉。

### 我的游戏

```text
Games       [Demo ▾] [地区 US ▾] [币种 USD ▾]      [发现并导入]
我的游戏 | 发现与导入 | 同步任务
[搜索名称/来源 ID________________] [平台] [来源状态] [搜索]
封面  游戏名 / 版本 / 平台       独立评分摘要      当前报价
      IGDB · Steam 已确认       最近获取时间      [查看详情]
```

卡片显示来源与 mode；未获取的评分显示“暂无评分”，价格显示“暂无报价”。搜索本地库与远程发现是两个明确动作，避免按键输入触发所有外部 API。保留手动添加、编辑和价格输入入口。

在详情切换 Demo/Live 时返回目标模式的库首页，清空候选和详情状态；只保留搜索文本等无数据身份的筛选项。未开启 Live 时明确提示原因，不能悄悄停留在 Demo 结果上。

### 发现与导入

```text
[游戏名称或 Steam AppID________________] [搜索]
候选：名称 / 年份 / 平台 / base、edition 或 DLC / 来源 ID
[查看候选] → [新建游戏 或 关联已有游戏] → [确认映射并导入]
```

候选详情对比版本、平台、来源 ID 与已有链接；标题相似只生成建议。多候选、重制版、豪华版、DLC、bundle 必须人工确认。bundle 不自动作为单款基础游戏导入，保留来源链接说明。

### 游戏详情

```text
[封面] 游戏名 · 版本 · 平台       [Demo] [同步] [编辑] [数据来源]
概览 | 评分 | 价格 | 同步记录
简介/发行信息     Steam 评论好评率+样本数     当前在线人数+采样时间
评分：IGDB 用户 / IGDB 媒体 / OpenCritic / Metacritic，各自独立
价格：同地区同币种报价表 + 历史曲线/数据表 + 数据覆盖范围
来源状态：成功、部分失败、过期、未关联、缺配置、未支持
```

概览先展示已有本地数据；网络错误局限于对应区块。数据来源抽屉允许查看和修正映射，提交前展示受影响的数据；编辑来源关系与删除本地游戏分开处理。

### 响应式与无障碍

沿用 ink/emerald/warm-white、现有 `Surface`、`Dialog`、`StateMessage`、`ModeBadge` 及 SVG 图标。1280px 列表与详情可以并排；768px 堆叠；375px 报价表转卡片、筛选折叠、详情 tab 可换行，文档本身不横向溢出。

新增触控控件目标至少 44px；模式、错误与新鲜度同时有文字。键盘可完成搜索、候选对比、确认、同步和取消；Dialog Escape 关闭并恢复焦点。后台进度用节制的 `aria-live`；图表提供数据表，减少动效时关闭非必要过渡。封面失败使用保持尺寸的文字占位。

## 5. 统一模型与业务规则

| 对象 | 关键字段与约束 |
| --- | --- |
| Game | 不透明内部 `id`、名称、内容类型、版本说明、平台集合、可选 `parent_game_id`、手动字段覆盖、revision；一条记录对应一款明确版本的游戏 |
| ExternalLink | link_id、game_id、mode、provider、external_id、link_revision、确认方式/时间、平台与版本范围、status；同 mode 的有效 `(provider, external_id)` 唯一，冲突返回 409 |
| SourceStamp | game_id、mode、source_link_id、link_revision、provider、external_id、source_url；所有来源观测必须携带并在提交时校验 |
| MetadataSnapshot | SourceStamp、字段值、locale、fetched_at；原始 HTML 和完整评论正文不入库 |
| RatingSnapshot | SourceStamp、metric、平台范围、原始值/量表、可空 normalized_100、sample_count、observed_at、fetched_at |
| PriceObservation | SourceStamp、offer_id、商店商品 ID、版本说明、平台、DRM、商店、地区、币种、整数 amount_minor、可空 regular_minor、观测时间、获取时间、有效期、origin |
| PlayerSample | SourceStamp、Steam AppID、当前人数、sampled_at、fetched_at；不能把采样期峰值叫作全历史峰值 |
| SourceState | 来源/能力、last_attempt_at、last_data_at、最后错误、retry_after、配置状态、连接验证状态 |
| SyncJob | job_id、mode、game_id、请求能力/地区/币种、映射修订快照、每来源结果、job_revision、owner_boot_id、claim_count、状态、创建/开始/结束时间、work_fingerprint |
| IdempotencyRecord | operation、mode、key_hash、request_fingerprint、HTTP 状态/安全响应快照、result_job_id/resource_id、created_at、expires_at；唯一键为 `(operation, mode, key_hash)` |

新建聚合 ID 使用标准库随机生成的 `game_` 前缀不透明标识。**旧记录 ID 保留原值**，即使是数字也不能据此自动建立 Steam 可信映射；旧接口 ID 从此按不透明键解释。IGDB/Steam/ITAD 的 ID 均通过 ExternalLink 关联。

自动匹配仅使用明确的跨源 ID 关联并校验版本、类型与平台；自动展示候选，首次持久化映射仍需确认。同名匹配不能自动合并；重制版、原版和 DLC 保持独立，父子关系仅用于展示。IGDB 以作品为粒度而商店区分多个版本时，只能绑定其中已确认的对应记录，其他版本保留未关联状态。

链接修正递增 link_revision，旧 SourceStamp 的快照不再进入当前资料、评分、报价、人数或峰值计算。历史审计可以按旧 revision 查看并明确标记“旧映射”，禁止把不同 Steam AppID 的人数连成一条曲线。删除来源链接使其快照退出当前投影；重新关联也创建新 revision，不复活旧快照的新鲜度。mode 虽由文件隔离，观测本身仍保留 mode 并交叉校验，防止导入时串库。

### 资料与评分

- 手动字段覆盖 > 明确选择的主来源 > IGDB 默认资料。同步不覆盖手动修改；可逐字段恢复跟随来源。名称更新需要新的领域方法，不能绕过当前名称不可变约束。
- 评分空值与零分分开。`value:null` 表示无数据，0 可以是合法评分；旧 `omitempty int` 不承担新评分模型。
- IGDB 用户、IGDB 媒体、Steam 好评率、Metacritic、OpenCritic 分开存储和展示。100 分归一化只做量表换算，不生成混合总分或跨站平均排名。
- Steam 好评率附带正/负样本数；无样本时是无数据。媒体分按平台/版本展示，缺样本数显示“样本数未知”。
- 原 Noop 的 80 分只属于 Demo 样例；旧记录中来源不明的手动分数标记 `legacy_manual`，不能迁入 Live 后变成已验证评分。
- 旧 GameDTO 的 `metacritic_score/opencritic_score` 只投影对应同名来源或明确标记的旧手动字段；IGDB 或 Steam 的指标不能填入这两个字段。

### 价格与人数

- 地区、币种、版本、商店和 DRM 条件一致时才比较报价，不跨币种计算最低价，不自动换汇。先支持 USD/EUR/GBP/CNY/JPY；上游缺少目标地区时显示不可用，不能偷偷换地区。
- 价格序列键包含 source_link_id/link_revision、offer_id、商店商品 ID、edition、platform、DRM、country 和 currency；观测去重再加上源观测时间。没有稳定 offer ID 时，适配器从这些规范化字段及来源商品 URL 生成稳定键。缺少版本/平台/DRM 证据的报价标为“适用范围未确认”，不参与最低价排名；来源 URL 随报价返回。
- 新模型金额使用整数最小货币单位；JPY exponent=0，其余上述币种 exponent=2。适配器按上游金额定义做精确十进制转换，不能假定所有 `amountInt` 与内部单位一致。旧 PriceDTO 浮点只作为兼容投影。
- 上游 `regular_price` 与当前价决定同一报价的折扣；不能用上一次采样价格推断正在打折。
- “当前最低价”“上游历史低价”“本项目已观测最低价”分别标注。历史低价单点不能补画完整价格曲线；历史接口无权限时只显示实际采集的点与覆盖日期。
- 在线人数为当前快照；历史从本项目第一次采样开始，图表显式展示空档，不插值伪造。初期只在用户同步时采样，自动采样器作为后续独立能力。
- 合法空响应记录本次结果，不用空值抹掉旧有效观测；旧观测保留原时间并显示过期，不能刷新时间冒充新数据。

## 6. DDD 边界与存储

```mermaid
flowchart TD
    UI[Games 页面与原有工作台] --> REST[REST DTO 与 assembler]
    REST --> APP[GameCatalog 应用用例]
    APP --> DOMAIN[Game 聚合与来源合并规则]
    APP --> PORTS[领域仓储与来源端口]
    FILE[gamefile 原子文件仓储] --> PORTS
    SOURCES[IGDB / Steam / ITAD 适配器] --> PORTS
    SOURCES --> REMOTE[外部正式 API]
    APP --> LOG[Activity 摘要投影]
```

领域层定义发现、资料、评分、报价/历史、人数读取的窄端口及规范化快照；应用层负责 Live gate、任务编排、缓存策略与提交；基础设施实现 HTTP、token、限流和磁盘。REST 不持有会话或同步业务状态，领域层不导入 DTO、Gin、文件系统或 SDK。

拟新增职责路径（尚不存在的文件均为设计）：

- `internal/domain/aggregate/game/`：扩展身份、手动覆盖和来源合并方法。
- `internal/domain/value/game/`：来源引用、评分、报价、人数快照值对象。
- `internal/domain/repo/game_catalog.go`、`game_sources.go`：原子 CatalogStore 与专用来源端口。
- `internal/application/gamecatalog/`：发现、确认导入、详情查询、映射修正、任务与部分结果提交。
- `internal/application/dto/`、`assembler/`：新 catalog 契约与旧 GameDTO 投影分离。
- `internal/infrastructure/client/{steamlearning,itadlearning}/`：新读取适配器；已有 IGDB 实现提取共享客户端，避免重复维护 token 与限流。
- `internal/infrastructure/persistence/gamefile/`：同时满足 GameStore 与 CatalogStore；memory 实现保留作确定性测试。
- `internal/infrastructure/interfaces/rest/game_catalog.go`、`internal/app/learning.go`：路由与装配。
- `web/frontend/src/pages/games/`：发现、详情、任务；复用当前 `components/ui.tsx`。

文件分别为 `${GOSLING_DATA_DIR}/game-catalog-demo.json` 和 `game-catalog-live.json`，独立 schema_version=1，不改已有 `platform.json` 的支付 schema。mode 由服务装配决定，文件内部也校验 mode。

CatalogStore 的事务边界覆盖游戏、链接、观测、任务结果和幂等记录：复制候选状态 → 校验 revision → 写临时文件、Sync、Close、原子 rename → 发布新内存快照。错误时不发布修改或事件。外部 HTTP 不在存储锁内执行。未知 schema、损坏或权限错误直接报错，不覆盖文件，不回退到内存。

同文件仅允许一个进程持有写者锁；建议采用已有 `golang.org/x/sys` 的 Linux flock / Windows LockFileEx，并在目标文件系统验收互斥与崩溃释放。锁作用于固定的同目录 `game-catalog-demo.lock`、`game-catalog-live.lock`，这些文件不参与 rename，不在释放锁时删除；不能锁住会被原子替换的 JSON inode。规范化 data_dir，拒绝数据/锁文件符号链接，避免路径别名绕过锁。不支持锁的文件系统直接报错，不能仅靠 PID 文件声称防并发。跨 VMware/Windows 共享目录的跨主机锁不作保证，两个运行时使用独立 data_dir，或共同访问一个 HTTP 服务。MySQL 后续实现需要事务、唯一索引、完整 Query/Mutate 和副作用隔离，再显式切换配置；切换失败不得静默选其他仓储。

快照按序列保留最近 90 天且最多 1000 点，未被有效幂等记录引用的已结束任务最多保留 300 条；未结束任务和仍被引用的任务不能因留存上限被删除。来源历史可能因实际获取范围更短。文件上限建议 64 MiB，超过时先清理过期观测，仍超限返回 `STORE_CAPACITY_REACHED`，不删除主游戏。上述阈值为待测设计预算，不是当前容量或性能实测。

游戏主提交与原有 platform Activity 不做跨文件事务：SyncJob 是执行结果真相；Activity 记录 job_id 摘要，投影失败不回滚已完成的游戏更新，后续按 job_id 去重补投影。

## 7. 同步任务、失败与请求治理

```mermaid
stateDiagram-v2
    [*] --> queued
    queued --> running
    queued --> canceled
    running --> succeeded
    running --> partial
    running --> failed
    running --> canceled
    running --> interrupted
```

默认单进程最多两个活动任务、100 个排队任务（两个 mode 合计），每个游戏同 mode 只运行一个任务；队列满时返回 429 与重试提示。进程内 CatalogWorker 由单个 dispatcher 顺序领取持久化队列，按 created_at、job_id 的稳定顺序在两种 mode 间选择最早的可运行任务；领取事务还要检查同一游戏没有活动任务。正在运行同一游戏时跳过该游戏的后续任务，不阻塞其他游戏。

### 幂等的持久化规则

导入与任务创建的 operation 分别为 `game_import`、`sync_create`。Idempotency-Key 为 16–128 字符的 ASCII 标识，存储 SHA-256，不记录原文。请求指纹由规范化后的 API 输入生成：字段排序、能力去重排序、默认 mode/locale/地区补齐；包含请求中的游戏 ID、目标链接与显式 expected_revision。

唯一键 `(operation, mode, key_hash)` 已存在时，相同 request_fingerprint 重放保存的创建响应，不重复变更；不同指纹返回 409。重放不重新读取当前映射来改变请求指纹。首次任务创建另存 `work_fingerprint`，其中包含本次解析出的 link_revision 快照；不同 key、相同 work_fingerprint 且任务未结束时，记录新的幂等引用并返回已有 job。任务已结束后，用新 key 创建新的刷新任务。

导入的游戏/链接与 IdempotencyRecord 在同一次原子提交中落盘；任务创建的 SyncJob 与记录同样一起提交。导入可在锁外重新获取来源，同 key 的并发调用可能重复读取上游，但提交前再次检查记录与唯一链接，不产生两份游戏。发生持久化失败时二者均不成功；只有成功提交的创建结果被缓存，校验或上游失败允许同 key 再试。

创建响应保存 HTTP 状态和安全响应体，不含凭据；导入保存 resource_id，任务保存 job_id。记录有效期 24 小时，其引用的任务在有效期内保留。到期 key 视为新请求，但来源唯一约束仍阻止重复导入。已删除游戏的历史导入响应可以重放，随后详情返回 404，不能通过重放复活游戏。

### 领取、恢复与退出

1. 启动先校验路径、配置和锁能力，按固定路径顺序取得两个独立 .lock 文件的独占写者锁。取得全部锁后才读取并校验 canonical JSON，再生成本次随机 boot_id。未获得全部锁或文件校验失败时释放已取得的锁并退出，不能启动 worker；加锁前读取的状态不得用于装配或提交。
2. 在持有锁后扫描：旧 `running` 标为 `interrupted`；取消意图已落盘的任务标为 `canceled`；排队超过 24 小时的任务标为 `failed/JOB_EXPIRED`。其余 queued 按原始排序恢复。
3. 领取使用原子状态比较：仅 queued、job_revision 匹配且无取消意图时转 running，写入 owner_boot_id、started_at、claim_count=1。每条 job 只领取一次；中断后重试创建新的 job，不自动重新执行原 job。
4. 每次提交要求当前进程仍持有写者锁、owner_boot_id 等于本进程、job 状态为 running、job_revision 匹配且未取消。此单进程模型不引入分布式 lease/heartbeat；操作系统锁加 boot_id 构成所有权边界，不能据此宣称跨主机 worker 安全。
5. 启动恢复与领取时重新检查 Live gate、来源配置与映射 revision；Live 已关闭的 queued 任务以 `failed/LIVE_DISABLED` 结束，不发请求。排队后映射发生变化时以 `failed/SOURCE_CHANGED` 结束，由用户根据新映射创建任务。
6. 优雅退出先停止接收新导入/任务并停止领取，取消 worker context；未完成任务在短事务中标为 interrupted，已有取消意图者标为 canceled。最多等待 10 秒，worker 退出后才释放写者锁；超时则结束进程，由操作系统释放锁，下一次启动处理仍为 running 的记录。写盘失败也走下次启动恢复，不能提前释放锁让旧 goroutine 继续写。

HTTP 客户端断开不取消已返回 202 的任务；取消必须调用任务取消端点。旧 worker 的迟到结果因状态、boot_id 和 revision 检查被拒绝。每来源网络重试最多三次，任务本身不做无限重领。

每来源请求前读取 `link_revision` 与 `manual_override_revision`；返回后在短事务中比较。它们与存储 CAS revision 分离，一个来源成功提交不能让同任务的另一个来源误判为用户修改。映射已变更或手动编辑冲突时，丢弃过期结果并记录 `SOURCE_CHANGED`，不能覆盖新状态；仅存储 CAS 冲突可重试本地合并，不重复网络调用。每来源成功结果与其任务进度一起提交；整体一个来源失败可得 partial，其余成功数据可用。全部失败为 failed，合法空数据是成功查询且区块显示无数据。

取消需先持久化取消意图，再取消请求 context；每次提交再次检查取消状态与 revision。取消前已提交的来源结果保留，取消后不再提交。取消发生在任务已结束之后时返回原终态。重试创建新任务并复用已经落盘的观测，不能把未知远程结果写成成功。

默认请求 timeout 15 秒、任务总预算 90 秒。只对**明确幂等的读取能力**重试，最多总计三次，处理网络超时、429 与暂时 5xx；IGDB 的只读 POST 按能力语义判断。401/403/无效输入不盲重试；Twitch token 失效最多重新申请一次。遵循 Retry-After，等待超过任务剩余预算时结束对应来源并显示可重试时间。支付、发信、写笔记等动作不套用此规则。

IGDB 官方上限为 4 请求/秒、最多 8 并发；本应用默认 2 请求/秒、最多 2 并发，token 获取去重并在到期前 60 秒更新。其他来源采用各自配置的保守配额，不能把 IGDB 限额套用全平台。

缓存键包含 mode、provider、外部 ID/查询、locale、地区、币种与能力。建议新鲜度：搜索 10 分钟、资料/评分 24 小时、报价 30 分钟、人数 5 分钟；不是承诺上游实时更新。来源失败保留带时间的旧数据，Live 失败不转为 Demo。

## 8. REST 契约草案

新增统一前缀 `/api/v1/game-catalog`，沿用现有访问中间件。mode 默认为 demo；Live 请求读取、搜索、导入与同步均检查 Live gate。GET 只读本地详情时不隐式创建任务。

| 方法与相对路径 | 语义 |
| --- | --- |
| `GET /sources` | 配置、支持能力、授权验证状态、最近成功/错误；本调用不向外部探活 |
| `GET /search` | query 或 steam_app_id、sources、mode、locale；每来源最多 10 候选，独立分页游标；部分失败返回结果与 source_errors |
| `POST /imports` | 提交 provider/external_id、候选 revision、mode、可选 target_game_id；服务端重新确认来源映射，不能信任客户端传入评分/金额；成功创建或关联返回 201/200 |
| `GET /games` | 本地库分页/筛选，默认 20、最多 100，稳定排序 |
| `GET /games/{id}` | 版本化 catalog DTO：资料、独立评分、同地区报价、来源状态、手动覆盖及新鲜度 |
| `PATCH /games/{id}/fields` | 手动字段覆盖与恢复跟随来源，必须带 expected_revision |
| `PUT /games/{id}/links/{provider}` | 确认或修正链接；冲突 409，修正后旧 revision 的快照保留历史但不再进入当前展示 |
| `GET /games/{id}/prices` | country、currency、shop、edition、platform、drm、offer_id、since/until、cursor；返回来源商品/URL、映射 revision、适用范围、实际覆盖日期与历史类型 |
| `GET /games/{id}/players` | 读取已有采样；返回采样起止与空档，不触发补造历史 |
| `POST /games/{id}/sync-jobs` | 显式选能力、地区/币种，持久化排队后返回 202 与 job_id |
| `GET /jobs`、`GET /jobs/{job_id}` | 分页历史与来源级进度；UI 可见期间每 2 秒查询，终态停止 |
| `POST /jobs/{job_id}/cancel` | 幂等取消，返回最新状态；已终态保留原结果 |

Idempotency-Key 对导入和新同步任务必填；导入也要对 `(mode,provider,external_id)` 做唯一检查。外部来源不可用不阻止手动建立明确标注的本地记录。

错误 code 草案：400 `INVALID_QUERY`，403 `LIVE_DISABLED`，404 `GAME_NOT_FOUND`，409 `LINK_CONFLICT/REVISION_CONFLICT/IDEMPOTENCY_CONFLICT`，412 `SOURCE_NOT_CONFIGURED/SOURCE_NOT_VERIFIED`，429 `SOURCE_RATE_LIMITED/QUEUE_FULL`，502 `SOURCE_UNAVAILABLE`，503 `STORE_UNAVAILABLE/STORE_CAPACITY_REACHED`。聚合详情区块错误放在 `source_errors`，不把整页变成 502；发现全部来源失败时返回 502，合法零候选仍为 200。

### 旧接口的明确兼容策略

旧 `/api/v1/games` 固定连接 Demo 游戏文件仓储，路径、GameDTO 字段与旧记录 ID 保持兼容；它不因 Live 已开启而改用真实 Steam。所有旧游戏响应带 `X-Gosling-Data-Mode: demo`，旧 `/games/{id}/sync` 另带 `X-Gosling-Sync-Source: legacy-noop`，保持同步 HTTP 200/原有错误映射。新 catalog 的 202 任务与扩展错误不透传为旧接口响应。

旧路径参数一律是本地不透明 ID，包括原来的数字 ID 和新增 `game_...`。legacy-noop 根据该本地 ID 生成同 ID 的演示结果，不查 Steam、不要求 ID 是有效 AppID；当前 Noop 实现本身即可接收字符串并原样返回 ID。真实 Steam 请求只能从当前 Live ExternalLink 取得 AppID，由新的 catalog 同步任务执行。旧 MySQL 适配器不参与这条装配链路。

新装配顺序是：校验路径/配置/锁能力 → 按固定顺序取得两个独立 .lock 文件的独占锁 → 在锁内读取并校验 canonical JSON、恢复任务状态 → 用 Demo 文件 Store 装配旧 GameService/Handler 与 Noop → 用 Demo/Live Store 和真实来源适配器装配 CatalogService/Handler → 启动 worker → 开放 HTTP。任何初始化失败均释放锁并退出，不使用加锁前的快照。单元测试的 `NewApp` 仍可显式使用 memory/noop；`NewLearningApp` 不先构造另一份内存游戏库再丢弃。两个 API 对 Demo 使用同一 Store 实例。

旧同步的合并入口也要调用新的领域字段合并规则：旧编辑操作标记手动覆盖，Noop 同步遵守该标记；保留请求/响应形状的同时修正“同步覆盖手动资料”的副作用。新增领域字段默认值与旧数据导入规则须有回归场景。新 Games UI 使用 catalog API，旧路径继续供兼容调用。

## 9. 数据保护与迁移

Demo 与 Live 使用不同仓储实例、文件、缓存和幂等域。复制名字等手动资料可以显式操作，但 Demo 评分、报价、人数和“已连接”状态不能复制成 Live 观测。来源配置只来自服务端环境；UI 仅展示配置变量名称与状态，不能展示 key/token。

允许的来源 host 与 URL 模板由适配器固定。用户提交来源 ID，不提交任意抓取 URL；外链与图片 URL 校验 scheme/host，拒绝凭据和脚本协议。任务日志只记录错误分类、来源、耗时与 job_id，不落完整请求头或上游私密响应。沿用既有 SSRF、重定向、响应大小与 Origin 边界。

旧内存游戏没有可自动恢复的磁盘状态。实现时若旧进程仍在运行，代理先通过旧 API 导出并预览导入，保留旧 ID、手动资料与原始历史；来源不明的数据标记 legacy_manual。若旧进程已停止，明确数据不可恢复。MySQL 旧表不自动读取或改写，后续迁移单独提供 dry-run、备份与回滚。

切换前先创建全新的游戏文件，原 platform.json、uploads 与旧报告不改写。新 schema 的备份/迁移需显式版本步骤。文件语法校验、业务约束与模式校验全部成功后才能装配服务。

## 10. 实施顺序与验收条件

这是功能交付顺序，尚不是可执行的任务清单或实现授权。

| 阶段 | 完整可用结果 | 核心验收 |
| --- | --- | --- |
| 1. 模型与 Demo 闭环 | 来源模型、完整 gamefile GameStore、兼容投影、发现/导入/详情/任务 Demo | 无云凭据可操作全部核心流程；重启不丢；mode 隔离；并发与落盘失败不产生半状态 |
| 2. IGDB 与 Steam Live | IGDB 资料/评分/映射，Steam 评论/人数/新闻；来源级错误与 token/限流 | httptest 契约覆盖空值/零分/429/超时/取消；真实账号只验可配置的读取能力；无 key 的公开能力单独标识 |
| 3. ITAD 价格闭环 | 同地区报价、历史低价、实际历史、来源覆盖说明 | 不跨币种比较、不伪造历史；金额精度/JPY/免费/无优惠覆盖；历史无权限可展示有限能力 |
| 4. 条件评分来源 | OpenCritic/Metacritic 的可核实适配器 | 授权、端点、套餐、字段与样本响应逐项确认；条件未满足时保留清晰不可用状态 |

后续可独立设计 MySQL profile、自动采样、愿望单降价通知、Steam 用户库/成就。现阶段不新增账号体系、自动云项目修改或商业支付流程。

实现阶段的验证标准：领域/应用边界回归，文件原子性与完整查询，严格 DTO，build/vet/race/lint；真实 HTTP 覆盖导入幂等/冲突/部分成功/取消/重启；浏览器在 375/768/1280px 验证搜索、确认、详情、错误恢复和键盘。新领域逻辑目标 ≥90%、新应用用例 ≥80%；已有整体 40.9% 是历史测量，必须重新测量，不能据此宣称整仓达到 80%。

关键失败场景：同名不同游戏、重复来源 ID、映射修正期间的旧请求、手动编辑期间同步、零分/免费/零样本、上游无历史权限、地区无报价、token 到期、429 Retry-After、任务取消/崩溃、损坏文件、磁盘满、多进程写者冲突、Live 未开启和 Demo 数据污染。

## 11. 评审决策与验收边界

草案已采用可回退的建议：A 文件主存、原有视觉、来源独立评分、手动确认映射、手动触发同步、默认 Demo。它们等待产品设计评审，本文没有把它们标为用户已批准。

需要后续明确的外部条件：OpenCritic 查询服务授权；Metacritic 数据许可；ITAD 账号实际端点权限。owner 为各来源接入负责人，影响只限对应能力，不阻塞 Demo、IGDB 或 Steam 的独立实现。

本轮仅检查源码与设计文档一致性、链接、模型/接口/状态矛盾；不运行应用测试或服务，不声称页面、API、文件仓储或真实来源已实现。架构子任务提供了现有 MySQL 契约障碍的可核对发现。独立设计初评提出来源修订隔离、报价维度、旧接口、持久化幂等与 worker 生命周期五项问题，复核又指出先读文件后加锁的顺序问题，均已修正。终态为 **OKAY：设计评审通过，可据此编写实施计划**；见[评审记录](2026-10-18-game-aggregation-review.md)。这不代替产品设计确认或实现验收。

## 12. 官方依据（2026-10-18 核对）

- Steam Web API 的公开/受保护方法：[总览](https://partner.steamgames.com/doc/webapi_overview)。
- Steam 当前人数：[ISteamUserStats](https://partner.steamgames.com/doc/webapi/ISteamUserStats)；评论：[用户评论接口](https://partner.steamgames.com/doc/store/getreviews?l=english)；新闻：[ISteamNews](https://partner.steamgames.com/doc/webapi/ISteamNews)。
- IGDB 认证、速率限制、资料与外部 ID：[官方文档](https://api-docs.igdb.com/)。
- ITAD 当前报价、history low 与 history log 是不同端点：[官方文档](https://docs.isthereanydeal.com/)。
- SteamDB 的开放 API 与自动抓取边界：[官方 FAQ](https://steamdb.info/faq/)。
- OpenCritic 的 RapidAPI 条目不等于已经核实当前授权：[listing](https://rapidapi.com/opencritic-opencritic-default/api/opencritic-api)；媒体投稿插件用途：[官方 portal](https://portal.opencritic.com/wordpress-plugin)。
