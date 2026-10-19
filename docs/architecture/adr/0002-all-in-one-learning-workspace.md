# ADR 0002：All-in-One 学习工作台的本地持久化与受控外部集成

- 日期：2026-10-02
- 状态：Accepted，适用于当前学习工作台实现

## 背景

Gosling 需要提供一个可以在没有云凭据的情况下运行的 all-in-one 学习工作台，同时保留游戏 API 的现有 memory/noop 运行路径。工作台需要把游戏、集成目录、商品与订单、测试支付、通知、AI、Supabase 和文件上传放在同一个 HTTP 服务中，并让每个外部平台的最小代表性动作可以用同一套界面和 API 演示。

## 决策

1. 使用 `internal/domain/platform` 定义工作台的 provider、action、execution、product、order、payment event 和 file 端口。应用服务负责 mode、库存、订单状态、支付幂等和执行记录；REST 层只负责绑定 DTO、访问控制和错误映射。
2. 默认使用 `data/platform.json` 保存工作台状态，使用 `data/uploads/` 保存本地文件。文件存储采用临时文件、同步写入和原子 rename；JSON schema 当前为版本 1。服务进程启动时解析已有文件，损坏或未知版本直接失败，不自动覆盖数据。
3. 本地存储由一个进程内锁保护，写入模型是单进程、单写者。执行记录最多保留 300 条，概览只展示最近 10 条。该选择适合课程、演示和本机开发，不承诺多进程并发、跨实例一致性或多租户 SaaS 隔离。
4. 所有集成统一通过 `mode:demo|live`。Demo connector 返回确定样例，不发出外部请求；Live 必须显式开启 `GOSLING_ALLOW_LIVE=true`。非 loopback live 服务必须设置至少 16 个字符的 `GOSLING_ADMIN_TOKEN`。provider 凭据只从服务端环境读取。
5. 共享工作台访问使用可选的 Bearer Admin token；Supabase 用户认证使用独立的 HttpOnly session cookie。Supabase live 请求使用 publishable key 和用户 JWT；也允许使用服务端配置的用户 JWT 作为 fallback，不支持 `service_role` key。服务端会话在内存中保存并有上限，不把 access/refresh token 放入响应。
6. Stripe 只允许 test secret key，Checkout 是一次性付款流程；webhook 使用签名、±5 分钟时间窗和 event ID 去重。Shopify live 导入固定读取首 10 个商品。provider 目录共 19 个集成，每个只提供一个或少量代表性动作，不宣称覆盖外部平台完整 API。
7. 游戏仍由 `app.NewApp` 使用 memory repository、noop Steam client 和 noop event publisher 组合；学习工作台在 `NewLearningApp` 中叠加本地平台 store、文件 store、connector registry 和 Stripe/Supabase 客户端。真实数据库基础设施不因工作台启动而自动接入。
8. 访问层公开 health、metrics 和平台 meta；其余 API 受共享 token（若配置）和写请求 Origin 检查保护。错误映射为稳定的 HTTP 状态和 code，外部请求失败只保留通用错误，日志不记录凭据、cookie、密码或上游响应正文。

## 后果

- 新开发者可以在没有第三方账号的情况下运行 Demo、检查路由、创建订单、完成 Demo 支付并查看执行记录。
- 工作台数据会在重启后保留，但默认位于本地工作目录，备份、权限和并发部署由运行者负责。
- 真实 SaaS 调用需要分别配置 provider 环境变量、允许 live，并接受各 provider 的速率限制、权限和上游错误。当前实现没有真实 SaaS 账号的端到端验收结论。
- Stripe test Checkout 和签名 webhook 支持一次性测试及幂等处理；订阅、退款、生产支付、账单对账和完整 webhook 生命周期仍不在范围内。
- Supabase SQL 需要运行者在自己选择的云项目中审阅后执行；程序不会自动修改用户项目。多租户账号、组织和权限模型尚未实现。
- `.env` 不会被程序自动加载。使用者必须通过 shell 或部署系统显式注入环境变量；`.env.example` 只提供空变量名模板。

## 验证边界

本决策以当前源码、Demo 路由、持久化实现和单元测试为依据。文档中的本地启动与 Demo curl 用于手动验收；没有凭据或用户选择的远程项目时，不把真实 Supabase、Shopify、Stripe 或其他 SaaS 调用写成已验证事实。
