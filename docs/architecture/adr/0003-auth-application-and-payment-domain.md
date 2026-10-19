# ADR 0003：认证应用用例与支付领域规则

- 日期：2026-10-12
- 状态：Accepted，承接 ADR 0002 的本地学习范围

## 背景

上一轮评审发现两个具体分层问题：REST 认证 handler 直接持有 Supabase 客户端与会话 map，JSON 存储实现同时决定支付状态规则。这样更换协议或存储时容易复制业务行为，也难以确定性验证会话过期。

## 决策

1. `domain/platform.AuthGateway` 定义登录与退出端口，Supabase 客户端实现该接口；认证应用用例位于 `application/platformauth`，负责 Demo/Live 策略、会话生命周期、时钟/随机 ID 与有界并发存储。REST 只绑定输入、设置 cookie、调用应用用例、通过 assembler 输出安全 DTO。
2. 会话 token 和 mode 使用同一个带类型的请求 context 值传给 connector。Demo 会话不能用于 Live Supabase 动作。浏览器只能收到用户元数据和过期时间，不收到 access/refresh token。
3. Demo 会话一小时；Live 会话最多为上游 `expires_in` 秒与本地 24 小时上限中的较短者。在转换为 `time.Duration` 前截断大整数，拒绝无效或非正上游有效期。到达过期时刻即失效。
4. 会话上限 1024。先清理过期会话；仍满时拒绝新登录并返回 `503 SESSION_CAPACITY_REACHED`，不再随机驱逐仍有效的会话。随机 ID 失败沿用 `503 SESSION_ID_UNAVAILABLE`。
5. 退出先删除本地会话，再调用远程网关；无论远程成功与否均清除浏览器 cookie。远程失败仍返回 `502 REMOTE_LOGOUT_FAILED`，只保证本地失效，不声称远程撤销成功。
6. `domain/platform.Order` 提供 checkout 预留/绑定、Demo 支付、支付事件匹配和取消方法；返回新的订单状态及是否恢复库存。状态仍为 `pending`、`paid`、`canceled`，JSON schema 仍为版本 1。
7. 存储实现负责锁、查找、去重、库存更新、收据记录、原子持久化和失败回滚。基础事件校验先于去重，保留错误优先级。已预留的 checkout intent、已支付的 Demo 订单、已取消订单以及重复事件的幂等重试不额外写盘；Checkout Session 绑定沿用原有持久化行为。库存释放与取消状态在同一次提交中完成。
8. 增加架构测试，禁止 domain 依赖 application/infrastructure、application 依赖 infrastructure，以及认证 transport 导入具体基础设施客户端。

## 结果与限制

认证与支付的业务规则可脱离 Gin 和文件系统独立测试，原有 API 与数据文件继续工作。标准库和已有依赖足够，不引入新认证框架、数据库或运行时服务。

本项目仍使用单进程 JSON 和内存会话，未实现多租户、跨实例会话、refresh、生产支付、订阅或退款。订单建模仍为公开结构体，商品价格/库存校验仍分布于应用边界与事务存储；本决策解决明确的两处分层问题，不代表整个仓库严格 DDD 已达标。

## 外部依据

2026-10-10 已核对官方 changelog 和 Auth 文档。`expires_in` 表示 access token 秒数；Supabase 会话可通过 refresh 延续，本项目不实现 refresh。[会话文档](https://supabase.com/docs/guides/auth/sessions)

Supabase 成功退出撤销 refresh token，已签发的 access JWT 仍可能有效至 `exp`；网络失败不能证明远程撤销成功。[退出文档](https://supabase.com/docs/guides/auth/signout)

publishable key 与用户 JWT 分别承担项目标识和用户授权，secret/service-role 凭据具有不同权限，不适用于普通用户动作。[API key 文档](https://supabase.com/docs/guides/api/api-keys)
