# 代码质量评审

- 日期：2026-10-01，Asia/Shanghai。
- HEAD：`a16e4fee52cf44cf6a974e605e68f47c8f98249b`。
- 源快照 SHA-256：`c6b61938b897de4fc75e2d5f4581ac3af82553cbb35c80776e4e5933a1202cec`。
- diff SHA-256：`05b3222a1de9c9265571134780f35b9b8f3a9ec45f111adea402f081c11cf665`。
- 来源：原生 `code-reviewer` 子代理 `/root/final_code_review`，含其后续基线分类校正；主代理整合。
- Verdict：**FAIL**；recommendation：**REQUEST_CHANGES**。
- 范围：36 个 tracked 改动文件及调用方，只读静态评审；动态结果引用独立 QA，未作为该子代理独立执行证据。

## K1：HIGH，新增搜索截断；打折截断来源继承

[SearchGames](/home/evity/Repos/Gosling/internal/application/service/game_service.go:109) 固定读取 10,000 条，随后筛选分页；超过上限时后续页为空，结构化筛选 total 不完整。该路径本轮新增。打折查询还依赖 [FindOnSale](/home/evity/Repos/Gosling/internal/infrastructure/persistence/memory/game_repository.go:235) 原有的 1,000 条限制，应分开归因。

建议仓储实现完整筛选、计数和稳定分页，移除应用层固定预取。

## K2：HIGH，原有，超大页码整数溢出

[offset 计算](/home/evity/Repos/Gosling/internal/application/service/game_service.go:105) 使用 int 乘法，[pageBounds](/home/evity/Repos/Gosling/internal/application/service/game_service.go:171) 没有检查负值。[DTO 校验](/home/evity/Repos/Gosling/internal/application/dto/game_dto.go:78) 未限制正页码上界。接近 int 最大值的 page 造成负 offset 和负切片边界；Gin Recovery 只能把 panic 转为 500。

HEAD 已有相同 offset 算式及内存仓储负偏移风险，所以属于原有边界缺陷。本轮未修复。建议校验乘法上界或使用溢出安全的分页计算；无效请求应明确返回 400。

## K3：HIGH，混合且未装配，适配器失败被跳过并返回成功

[MySQL 查询列表](/home/evity/Repos/Gosling/internal/infrastructure/persistence/mysql/game_repository.go:126) 新增 getGameGenres/getGameTags 错误检查后直接 continue。原先转换失败的 continue 也继续存在。[MySQL 恢复](/home/evity/Repos/Gosling/internal/infrastructure/persistence/mysql/game_repository.go:404) 和 [ES 恢复](/home/evity/Repos/Gosling/internal/infrastructure/persistence/es/game_document.go:91) 将原先忽略 setter 错误改为 return nil, err，但 [ES 查询](/home/evity/Repos/Gosling/internal/infrastructure/persistence/es/es_game_repo.go:89) 与 MySQL 调用方继续跳过失败记录。

触发场景包括标签/类型查询失败、持久化记录发布日期超出未来十年或评分超出合法范围。列表仍可能报告成功，总数包含被丢弃记录。新增触发条件叠加继承的错误处理，不能归为全新 continue 模式；当前 NewApp 没有装配这些适配器。

建议返回带记录 ID 与操作上下文的错误，或明确设计可观测的部分成功协议。静态 diff 能确定路径，未执行真实数据库故障注入。

## K4：HIGH，原有，内存聚合共享指针竞态

[内存仓储](/home/evity/Repos/Gosling/internal/infrastructure/persistence/memory/game_repository.go:25) 返回同一聚合指针，锁只覆盖 map。应用更新在锁外改写聚合，查询同时读取字段和切片。当前 app 默认装配该实现；这是当前运行路径的原有债务，不能称本轮新引入或扩大。

建议建立原子更新边界及版本/锁保护，读取和缓存返回深拷贝快照，并执行 race 验证。只有快照而没有写入冲突控制仍可能丢失更新。

## K5：MEDIUM，原有、未装配，ES 恢复重放事件和更改时间

[GameDocument.ToAggregate](/home/evity/Repos/Gosling/internal/infrastructure/persistence/es/game_document.go:79) 不恢复 UpdatedAt，并通过 UpdatePrice 回放历史，产生旧事件。建议使用无业务副作用的聚合恢复入口。接入 ES 前验证 round trip；当前 memory 模式不受该适配器直接影响。

## K6：MEDIUM，混合，前端打包与端口覆盖没有完成集成

[main.go](/home/evity/Repos/Gosling/cmd/main.go:41) 新增依赖 web/frontend/dist 的静态服务；[Dockerfile](/home/evity/Repos/Gosling/Dockerfile:28) 只复制二进制和 configs 的行为在 HEAD 已存在。新增静态路径暴露了原有镜像打包缺口，最终镜像不会含 dist。

[Vite 代理](/home/evity/Repos/Gosling/web/frontend/vite.config.ts:9) 原有固定 localhost:8080，与本轮新增 GOSLING_PORT 覆盖组合后不能自动跟随宿主机端口。GOSLING_PORT 用于 Compose 发布，应用原生端口通过 PORT 设置，make run GOSLING_PORT 并非已承诺的功能，不能把它单独报成回归。

建议明确静态发布方式并把前端构建产物纳入镜像或独立静态服务；允许 Vite 后端地址配置。镜像未构建成功，镜像内缺资产属于 Dockerfile 静态证明，不写成已完成容器实测。

## 严重度与验证说明

子代理使用 HIGH/MEDIUM，架构分项使用 P1/P2；汇总报告按实际运行影响、触发前提和来源重新排序，不直接相加重复发现。Go build/vet/test、coverage、HTTP、race、lint 等见 [QA](qa.md) 与 [运行审计](runtime-audit.md)。
