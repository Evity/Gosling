# 安全专项评审

- 评审日期：2026-10-01，Asia/Shanghai。
- HEAD：`a16e4fee52cf44cf6a974e605e68f47c8f98249b`。
- 源快照 SHA-256：`c6b61938b897de4fc75e2d5f4581ac3af82553cbb35c80776e4e5933a1202cec`。
- diff SHA-256：`05b3222a1de9c9265571134780f35b9b8f3a9ec45f111adea402f081c11cf665`。
- 来源：原生 `lazycodex-code-reviewer` 子代理 `/root/final_security_review`，主代理转存。
- Verdict：**FAIL**；codeQualityStatus：**BLOCK**；recommendation：**REQUEST_CHANGES**。
- 范围：静态只读安全检查；没有外部扫描、实际攻击或产品代码修改。风险描述均保留可达性前提。

## S1：HIGH，新增发布路径叠加原有无认证写接口

[Compose](/home/evity/Repos/Gosling/docker-compose.yml:8) 以短端口语法发布 Gosling，未指定 host_ip，默认宿主机所有地址可监听。[写接口](/home/evity/Repos/Gosling/internal/infrastructure/interfaces/rest/game_handler.go:24) 包含创建、更新、删除及价格修改，未配置认证授权。[服务器](/home/evity/Repos/Gosling/cmd/main.go:108) 监听所有地址。

认证缺口和原生监听在 HEAD 已存在；新增的是标准 Compose 启动流程中的宿主机发布。前提是启动 Gosling 容器且网络可达，届时任意可达客户端能修改运行实例的内存数据。当前尚未装配真实仓储，影响不应夸大为现有生产数据库泄露。

建议开发默认绑定 127.0.0.1；远程访问应显式开启并为写接口配置认证和操作级授权。

## S2：MEDIUM，继承，写入缺少资源预算

[JSON 绑定](/home/evity/Repos/Gosling/internal/infrastructure/interfaces/rest/game_handler.go:102) 前没有请求体字节上限，[DTO](/home/evity/Repos/Gosling/internal/application/dto/game_dto.go:50) 缺少字段及数组长度上限，[内存 Save](/home/evity/Repos/Gosling/internal/infrastructure/persistence/memory/game_repository.go:76) 没有容量配额。HTTP 读写超时不能替代这些限制。

接口可达时，大 JSON 或持续创建不同 ID 可使堆内存持续增长。新增网络发布扩大了原有资源控制缺口的可达范围。建议 HTTP 字节上限、字段与数组预算、内存记录容量，以及写入限速或调用方配额。未执行资源耗尽攻击，不声称已观测 OOM。

## S3：MEDIUM，本轮新增，应用层预取放大查询处理

[SearchGames](/home/evity/Repos/Gosling/internal/application/service/game_service.go:99) 每次预取最多 10,000 条并分配筛选切片。[内存 Search](/home/evity/Repos/Gosling/internal/infrastructure/persistence/memory/game_repository.go:49) 原本已遍历并收集全部文本匹配项，预取常量不能限制底层扫描，本轮扩大了应用层处理量。

建议把筛选、计数及分页放在仓储实现，避免为每个小页请求处理固定大窗口；使用安全分页计算并评估公开查询速率限制。没有动态资源基准，本项为代码路径分析。

## S4：MEDIUM，继承，完整开发栈默认对宿主机发布

[docker-compose.yml](/home/evity/Repos/Gosling/docker-compose.yml:26) 多个数据服务、管理面和监控服务使用宿主机短端口发布，包含固定开发凭据，搜索服务关闭安全功能。这些基线配置不适合可达的共享网络主机。当前应用的 memory/noop 路径不会消费真实后端连接配置。

建议仅容器间访问的服务移除宿主机发布，开发服务绑定回环地址，通过 profiles 按需启用；凭据使用未提交的本地配置或 secret 文件。未将固定开发默认值误报为新发现的真实生产密钥。

## 检查结果与限制

MySQL 已检查查询使用参数占位符；ES 查询使用结构化编码，未发现相应注入入口。常见私钥和令牌格式扫描未发现新增真实密钥，未发现本轮新增命令执行、任意文件读取或路径穿越入口。这些是限定范围的静态结果，不构成全面无漏洞证明。

子代理应用了 omo:programming 的 Go 边界检查及 omo:remove-ai-slops 的生产路径检查，缺少输入预算和大窗口预取是主要违反项。没有删除或削弱测试。独立 QA 负责验证无凭据请求的实际行为；完整容器发布和外部网络攻击为验证缺口。
