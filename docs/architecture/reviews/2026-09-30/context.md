# 历史、文档与契约评审

- 评审日期：2026-10-01，Asia/Shanghai。
- HEAD：`a16e4fee52cf44cf6a974e605e68f47c8f98249b`。
- 源快照 SHA-256：`c6b61938b897de4fc75e2d5f4581ac3af82553cbb35c80776e4e5933a1202cec`。
- diff SHA-256：`05b3222a1de9c9265571134780f35b9b8f3a9ec45f111adea402f081c11cf665`。
- 来源：原生 `explore` 子代理 `/root/final_context_review`，主代理转存。
- Verdict：**FAIL**。三项继承问题，未发现本轮新增的确定性文档契约回归。
- 方法：`omo:git-master` HISTORY 模式，读取源码、基线及 diff；未修改源码、运行测试或启动服务。

## C1：P2，继承，前端搜索参数与 API 契约不一致

[gameApi.ts](/home/evity/Repos/Gosling/web/frontend/src/api/gameApi.ts:25) 发送 keyword、genre，[DTO](/home/evity/Repos/Gosling/internal/application/dto/game_dto.go:41) 绑定 query、genres，[API 文档](/home/evity/Repos/Gosling/docs/api/games.md:79) 也公布 query、genres。[REST](/home/evity/Repos/Gosling/internal/infrastructure/interfaces/rest/game_handler.go:75) 直接 ShouldBindQuery，因此前端关键词不能传入实际筛选字段。

该前端文件不在本轮 diff 中，相关实现来自初始导入。建议修正客户端参数映射，并验证界面关键词与类型筛选确实缩小结果集。

## C2：P2，继承，相同价格重复更新不符合领域约束

[AGENTS.md](/home/evity/Repos/Gosling/AGENTS.md:145) 要求仅价格变化时追加历史并产生事件；[UpdatePrice](/home/evity/Repos/Gosling/internal/domain/aggregate/game/game.go:149) 无条件追加历史，只检查旧价格是否零值，未比较金额与币种。重复提交相同价格仍增加历史及变化事件，可能使历史和通知失真。

该方法的关键逻辑在 HEAD 已存在，本轮未改变。建议定义价格相等规则并验证同金额、同币种的重复提交。

## C3：P3，继承，监控端点仅为占位

[instruction.md](/home/evity/Repos/Gosling/instruction.md:302) 要求 Prometheus 指标，[/metrics](/home/evity/Repos/Gosling/cmd/main.go:98) 只输出 TODO 注释，[prometheus.yml](/home/evity/Repos/Gosling/prometheus.yml:4) 没有 Gosling 抓取目标。HTTP 200 无法证明业务或运行时指标可用。

这是原有未完成能力。README 将监控列为实现步骤，未声称已经完成。建议接入真实指标和抓取目标后验证样本。

## 一致项与缺口

- API 文档明确无认证，与当前路由一致；外部可达性的风险见安全分项。
- memory/noop 装配与项目说明一致；取消未使用后端等待合理，不表示 Docker 环境已修复。
- Makefile 已就近说明 docker-app-up 与 GOSLING_PORT，Compose 实现一致；README 启动说明仍可补充。
- OpenSpec 仅有 config 模板，缺少具体 proposal/spec/tasks，OpenSpec 验收为 **INCONCLUSIVE**。
- HEAD 祖先仅包括项目导入和初始化两个提交；其他 refs 的依赖更新没有作为当前改动来源。

以上运行场景是静态及历史结论，运行验证以独立 QA 证据为准。
