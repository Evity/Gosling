# 目标与架构评审

- 评审日期：2026-10-01，Asia/Shanghai。
- 基线 HEAD：`a16e4fee52cf44cf6a974e605e68f47c8f98249b`。
- 冻结源快照 SHA-256：`c6b61938b897de4fc75e2d5f4581ac3af82553cbb35c80776e4e5933a1202cec`。
- 工作区 diff SHA-256：`05b3222a1de9c9265571134780f35b9b8f3a9ec45f111adea402f081c11cf665`。
- 来源：原生 `architect` 子代理 `/root/final_architecture_review`，主代理转存。
- Verdict：**FAIL**；Architectural Status：**BLOCK**。
- 方式：冻结源码、调用链和 HEAD 基线对照；本分项未运行测试或启动服务。动态结论见独立 QA。

## 通过的边界

DDD 导入方向符合约束，检查到的领域源码未导入 application、infrastructure 或第三方框架。[领域仓储接口](/home/evity/Repos/Gosling/internal/domain/repo/game_repository.go:3) 与 [应用服务](/home/evity/Repos/Gosling/internal/application/service/game_service.go:3) 保持依赖方向。

[NewApp](/home/evity/Repos/Gosling/internal/app/app.go:20) 与 HEAD 一致，仍装配 memory/noop；MySQL、Redis、ES 和 RabbitMQ 未参与实际应用路径。[Wire](/home/evity/Repos/Gosling/internal/infrastructure/wire/wire.go:14) provider 仍是注释。独立启动应用并取消未使用后端的健康等待符合当前装配，不需要为了启动应用运行完整基础设施栈。[/health](/home/evity/Repos/Gosling/cmd/main.go:63) 是进程存活响应，不能证明真实数据链路可用。

## 发现

### A1：P2，本轮新增，搜索在筛选和分页前截断

[SearchGames](/home/evity/Repos/Gosling/internal/application/service/game_service.go:105) 固定读取最多 10,000 条，再进行筛选和分页；[内存仓储](/home/evity/Repos/Gosling/internal/infrastructure/persistence/memory/game_repository.go:49) 的 total 仍是全部匹配数量。HEAD 的应用服务直接向仓储传入用户页大小及 offset。

10,001 条记录时，最后一页返回空列表，total 和 total_pages 却仍指示存在该页。结构化过滤只处理截断子集，过滤后的 total 也失真。打折列表另有 [FindOnSale](/home/evity/Repos/Gosling/internal/infrastructure/persistence/memory/game_repository.go:235) 的 1,000 条前置截断，该限制属于原有问题。

根因是现有查询接口没有承载完整筛选、计数和分页，应用层用固定预取补偿。建议完善现有领域查询接口，使用与 DTO 解耦的查询条件，内存实现完成完整筛选、稳定排序、计数和分页。提高预取上限不能保证正确性。本项修复及超过 10,000 条的验证是解除架构阻塞条件。

### A2：P1，原有，共享可变聚合没有原子更新边界

[FindByID/Save](/home/evity/Repos/Gosling/internal/infrastructure/persistence/memory/game_repository.go:25) 返回、保存内部指针，锁仅保护 map。[缓存](/home/evity/Repos/Gosling/internal/infrastructure/cache/memory_cache.go:34) 也直接交付同一对象；[应用价格更新](/home/evity/Repos/Gosling/internal/application/service/game_service.go:267) 在仓储锁之外改变价格、历史和事件。

并发读写访问同一未同步聚合，存在竞态及更新丢失，且变更在 Save 前已经对其他读者可见。该行为在 HEAD 已存在。应明确聚合的原子更新边界，在仓储内执行更新或使用版本比较，并向读取与缓存交付独立快照。仅深拷贝不能防止并发覆盖，仅保护 map 不能保护聚合。

### A3：P2，原有且尚未装配，ES 恢复会重放历史事件并丢失原时间

[ToAggregate](/home/evity/Repos/Gosling/internal/infrastructure/persistence/es/game_document.go:79) 使用普通 setter 和 UpdatePrice 恢复历史，没有恢复文档 UpdatedAt。读回多条价格历史时产生历史事件并把更新时间改为读取时间。HEAD 使用同样路径；当前 NewApp 未装配 ES。

建议在领域内部增加经过校验、无业务事件副作用的恢复入口，保持持久化时间与历史，事件队列为空。真实适配器接入前验证保存/恢复状态等价。

## 建议顺序

先完善现有查询契约和内存实现，再解决原子更新和聚合恢复语义，随后按实际持久化需求接入真实适配器。当前证据不支持为了本轮巡检立即引入微服务或同时连接所有后端。
