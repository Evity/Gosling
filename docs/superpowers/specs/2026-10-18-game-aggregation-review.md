# 游戏聚合设计评审记录

- 日期：2026-10-18
- 设计：[游戏聚合草案](2026-10-18-game-aggregation-design.md)与[根 DESIGN.md](../../../DESIGN.md)
- 独立评审者：`/root/game_aggregation_design_review`，critic 角色，只读评审
- 最终结论：**OKAY**，可进入实施计划阶段

| 发现 | 修正结果 |
| --- | --- |
| 评分和人数没有完整关联映射修订，可能混入旧来源 | 所有观测携带 SourceStamp，当前投影只读取当前链接修订，旧数据只进入明确标注的审计历史 |
| 报价无法区分版本、平台、DRM 和来源商品 | 补全 offer/product 身份、来源 URL、适用范围和价格序列键；未知范围不参与最低价排序 |
| 新内部 ID 与旧同步语义不明确 | 旧接口固定 Demo/legacy-noop，本地 ID 不当作真实 Steam AppID；真实同步从 Live ExternalLink 取 AppID |
| 幂等重放缺少持久化结构 | 定义 IdempotencyRecord、唯一键、请求与工作指纹、原响应、24 小时保留及与业务状态的原子提交 |
| worker 的领取、恢复和退出无法直接实现 | 明确单 dispatcher、独占锁、boot ID、claim CAS、排队过期、单次领取、恢复 gate、取消和迟到结果隔离 |
| 装配顺序先读取文件再加锁，可能覆盖新快照 | 统一为先取得两个固定 .lock 的独占锁，再读取 canonical JSON、恢复和装配；锁文件不参与 JSON rename |

评审按三次读取收敛：初评 REJECT（五项），复核 REJECT（启动顺序），最终 OKAY。最终确认清晰度、可验证性、模型完整性、单进程存储与 worker 一致性，以及 Demo/Live 和来源边界。

根代理另做了本地文档链接、必需章节和 Markdown 代码围栏检查，并对照上一轮 185 文件源码清单检查变更范围。验证仅覆盖设计文本；没有运行应用测试、数据库迁移、浏览器或云 API 验收。

草案推荐方案尚不代表用户已批准实现。OpenCritic、Metacritic、ITAD 的实际账号权限仍按设计中的来源条件处理；后续实现需要独立运行时证据。
