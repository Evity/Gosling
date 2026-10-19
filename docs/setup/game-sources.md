# 游戏目录真实来源配置

## 启动与模式

游戏目录与工作台其他集成共用 `GOSLING_ALLOW_LIVE`。本机学习时可使用：

```bash
GOSLING_ALLOW_LIVE=true GOSLING_DATA_DIR=data HOST=127.0.0.1 GOTOOLCHAIN=go1.26.4 make run
```

页面 Games → 真实来源模式使用独立的 `game-catalog-live.json`。Demo 仍使用自己的文件；真实请求失败不会填充演示数据。`GET /api/v1/game-catalog/sources?mode=live` 不向上游探活，配置齐全也不表示账号权限或网络已验证。

## IGDB

服务端读取现有环境变量 `TWITCH_CLIENT_ID` 和 `TWITCH_CLIENT_SECRET`。两项都配置后，可在 Discover 选择 IGDB，按名称搜索、确认版本和平台、导入本地游戏；应用会重新读取候选并检查修订，不能直接提交自选评分。

客户端通过 Twitch client credentials 换取 app token，按返回的有效期缓存，启动取得 token 时校验归属和有效期，持续使用时每小时惰性校验，失效后重新申请；不会把 token 输出到目录 DTO 或活动日志。IGDB 要求 `Client-ID` 与 Bearer token；官方限制为每秒 4 个请求、最多 8 个同时打开的请求，本项目使用更低的并发与速率预算。[IGDB 认证与限流](https://api-docs.igdb.com/#authentication)、[Twitch app token](https://dev.twitch.tv/docs/authentication/getting-tokens-oauth/#client-credentials-grant-flow)

用户评分 `rating` 与媒体汇总评分 `aggregated_rating` 是两个指标。页面保持独立来源指标，不将媒体汇总标为 Metacritic。返回的数值 0 与缺失值分别处理。[IGDB Game 字段](https://api-docs.igdb.com/#game)

IGDB 的 `external_games.external_game_source` 提供外部来源标识；`category` 已弃用。Steam AppID 只显示为关联建议，仍需核对和确认，不能通过同名或建议自动建立已确认链接。[IGDB 外部来源迁移](https://api-docs.igdb.com/#migration-enums-to-tables)

## Steam 公共读取

本阶段的评论摘要、当前在线人数和新闻使用公共 `api.steampowered.com`，不发送 `STEAM_API_KEY`，也不需要 publisher key。`partner.steam-api.com` 的认证要求与公共域名不同。[Steam Web API 域名说明](https://partner.steamgames.com/doc/webapi_overview#host)

在 Discover 选择 Steam，输入明确的正整数 AppID，例如 `570`。也可在已有 Live 游戏详情中添加 Steam 来源。候选名称 `Steam App 570` 只是本地 AppID 引用，未核实实际商店标题或版本；确认关联后再同步，以取得真实观测。此路径不使用未文档化的 Store metadata 接口，也不提供 Steam 游戏名称搜索。

| 能力 | 正式读取接口 | 数据含义 |
| --- | --- | --- |
| 评论摘要 | `IUserReviewsService/GetAppReviews/v1` | 正评 / 负评 / 总样本与按样本计算的好评率；无样本时无评分 |
| 当前人数 | `ISteamUserStats/GetNumberOfCurrentPlayers/v1` | 本次在线人数；0 是合法值，不含离线用户 |
| 新闻 | `ISteamNews/GetNewsForApp/v2` | 标题、日期和安全来源链接；页面不渲染上游 HTML |

旧 `/appreviews` 已被官方弃用，本项目采用替代的 `IUserReviewsService` 与其 `response.query_summary` 响应结构。[评论与迁移](https://partner.steamgames.com/doc/webapi/IUserReviewsService)、[旧接口说明](https://partner.steamgames.com/doc/store/getreviews)、[在线人数](https://partner.steamgames.com/doc/webapi/ISteamUserStats#GetNumberOfCurrentPlayers)、[新闻](https://partner.steamgames.com/doc/webapi/ISteamNews#GetNewsForApp)

一次成功公开请求不证明任意 AppID 有效，也不保证下一次可用。非法 ID、上游错误和缺少必要响应字段会保留为来源错误；不会用 0 或空数组伪装成功。Steam 元数据和报价仍是本阶段不支持的能力。

## 本阶段边界

ITAD 价格、OpenCritic / Metacritic 条件评分和 SteamDB 尚未接入。当前在线人数只从实际同步开始采样，不补造历史；IGDB 凭据与实际项目权限需要在使用者选择的账号中验证。每次同步的来源结果以 Sync jobs 和游戏详情的来源状态为准。
