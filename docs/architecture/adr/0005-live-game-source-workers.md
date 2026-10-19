# ADR 0005：Live 游戏来源与持久化后台任务

- 日期：2026-10-18
- 状态：Accepted，游戏聚合第二阶段

## 背景

Demo 闭环已经可用。真实来源有认证、限流、网络失败和不一致的能力范围，不能在一次 HTTP 请求中串联所有读取，也不能以同名游戏自动连接外部 ID。工作台已有独立 IGDB 动作，需要与目录复用认证客户端。

## 决策

1. 在 domain 定义 `LiveGameSource`，以能力返回资料、多个评分指标、玩家样本或新闻；错误仅暴露安全代码与可选重试时间。application 不依赖外部 SDK 或 HTTP 响应类型。
2. infrastructure 实现共享 IGDB/Twitch 客户端和 Steam 公共读取器。IGDB 区分用户分与媒体汇总；Steam 使用官方 `IUserReviewsService` 替代旧评论端点，并单独读取人数和新闻。固定上游主机、禁止重定向、响应大小上限与超时约束请求。
3. Steam 候选是用户提供正整数 AppID 的本地引用，类型为未知；不声称已读取商店名称或版本。IGDB 提供的 Steam ID 只作为建议，必须明确确认映射。
4. 继续使用独立 Demo / Live 文件。Live 先原子保存任务与幂等记录，再由两个本地 worker 执行；最多 100 个排队任务，同一游戏串行。客户端断开后已接受任务继续执行。
5. 请求指纹只包含稳定请求参数，保证原幂等键重放；工作指纹另包含映射及人工修订快照，用于复用活动任务。入队事务重新校验快照。
6. 请求前、提交时都校验任务归属、状态、任务修订、人工修订和来源映射修订。旧结果不覆盖新映射或人工字段；独立能力逐个提交，部分成功仍可用。
7. 取消先持久化，再中止活动请求。启动将旧 running 任务置为 interrupted，取消意图优先；未过期 queued 任务可以继续执行，超期或关闭 Live 的队列任务结束。
8. 每任务总预算 90 秒，单次来源读取 15 秒；预算耗尽记录超时进度，终态为 partial 或 failed。关闭先等待 worker，再释放文件锁，持久化错误保留并由 Close 返回。

```mermaid
flowchart LR
  UI[Games / REST] --> App[application 目录服务]
  App --> Queue[CatalogStore 任务与幂等记录]
  Queue --> Worker[本地 worker × 2]
  Worker --> Port[domain LiveGameSource 端口]
  Port --> IGDB[IGDB / 共享 Twitch token]
  Port --> Steam[Steam 公共 API]
  Worker --> Fence[映射与人工修订校验]
  Fence --> Queue
```

## 后果

- 无凭据仍能运行 Demo；Steam 公共观测可独立体验。IGDB 配置与连通性分别报告，不以配置存在代替实际验证。
- 沿用单实例文件锁，队列不是分布式执行器。未来数据库迁移应替换 CatalogStore，并重新设计多实例领取与租约。
- 历史观测持续增长，未实现压缩、定时调度、完整趋势页或后台管理；不补造同步前的历史。
- ITAD 报价和有访问条件的评分来源属于后续阶段；不抓取 SteamDB。没有新增第三方依赖。

## 证据

实际 HTTP、源适配器、90 秒预算驱动和浏览器截图见 [第二阶段交付报告](../delivery/game-aggregation-phase2/REPORT.md)。IGDB 使用本地 HTTP fixture 验证协议，未以真实 Twitch 凭据做端到端验证。Steam 的评论、人数与新闻已通过真实公开 API 和 Games 页面观察。
