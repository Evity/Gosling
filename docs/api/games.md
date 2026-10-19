# Gosling API 文档

## 概述

Gosling 是一个游戏数据聚合服务 API，提供游戏信息查询、搜索、价格跟踪等功能。

**Base URL**: `http://localhost:8080/api/v1`

## 认证

本地默认配置无需共享 token。设置 `GOSLING_ADMIN_TOKEN` 后，接口需要 `Authorization: Bearer <token>`；写请求遵守学习工作台的 Origin 校验。

---

## 游戏接口

### 聚合目录

聚合目录与兼容接口 `/games` 并存，使用稳定的目录游戏 ID，并用独立来源映射保存各 provider 的外部 ID。`mode` 默认为 `demo`，该模式只使用明确标记的虚构样例，不请求外部 API。Live 提供 IGDB 资料与评分，以及 Steam 公开评论、在线人数、新闻。配置见 [游戏来源设置](../setup/game-sources.md)。

`GET /sources?mode=live` 返回 `200`，可查看 Live 开关和来源能力；Live 关闭时，其余 Live 目录操作返回 `403 LIVE_DISABLED`。来源清单只声明本地支持及配置状态，不隐式探活；真实来源失败不会填充 Demo 数据。ITAD、OpenCritic、Metacritic 仍不可用。

| 方法与路径 | 用途 |
|---|---|
| `GET /api/v1/game-catalog/sources?mode=demo` | 查看模式下可用来源与能力 |
| `GET /api/v1/game-catalog/search?mode=demo&provider=demo&query=starbound` | 搜索候选；结果不自动写入目录 |
| `POST /api/v1/game-catalog/imports` | 确认候选并导入；必须带 `Idempotency-Key` |
| `GET /api/v1/game-catalog/games?mode=demo&page=1&page_size=20&query=` | 分页列出目录游戏 |
| `GET /api/v1/game-catalog/games/{id}?mode=demo` | 查看字段、来源映射、评分、报价和来源状态 |
| `PATCH /api/v1/game-catalog/games/{id}/fields` | 设置手动字段覆盖或恢复当前来源字段 |
| `PUT /api/v1/game-catalog/games/{id}/links/{provider}` | 确认或更换来源映射；更换时需 `expected_revision` |
| `POST /api/v1/game-catalog/games/{id}/sync-jobs` | 创建来源同步记录；必须带 `Idempotency-Key` |
| `GET /api/v1/game-catalog/jobs?mode=demo&page=1&page_size=20` | 查看同步记录 |
| `GET /api/v1/game-catalog/jobs/{job_id}?mode=demo` | 查看同步记录详情 |
| `POST /api/v1/game-catalog/jobs/{job_id}/cancel?mode=demo` | 取消仍在排队或运行中的任务 |

确认导入示例：

```http
POST /api/v1/game-catalog/imports
Idempotency-Key: import-starbound-1
Content-Type: application/json
```

```json
{
  "mode": "demo",
  "provider": "demo",
  "external_id": "sample-starbound-trails",
  "candidate_revision": "demo-v1"
}
```

新建游戏返回 `201 Created` 和 `created: true`；通过 `target_game_id` 关联已有游戏，或重复导入同一来源映射，返回 `200 OK` 和 `created: false`。响应同时包含 `game_id`。相同 `Idempotency-Key` 重放相同请求会保留首次保存的状态码和 `created` 值；同一键提交不同请求返回 `409 IDEMPOTENCY_CONFLICT`。幂等记录有效期为 24 小时。

`target_game_id` 是明确确认关联的操作：目标已有同 provider 的其他链接时，更换其有效映射并保留旧映射历史；每个游戏和 provider 仅保留一个当前已确认链接。提交期间目标已变化会返回修订冲突。来源 ID 已属于另一游戏时返回关联冲突。IGDB 的 `related_sources` 与详情中的 `suggested_sources` 只是建议，不能自动成为已确认 Steam 链接。

候选的 `rating.value` 可以为 `0`；`null` 表示没有评分，两者不会混淆。评分与报价保留 provider、外部 ID 和抓取时间等来源信息。

同步请求示例：

```http
POST /api/v1/game-catalog/games/{id}/sync-jobs?mode=demo
Idempotency-Key: sync-game-1
Content-Type: application/json
```

```json
{
  "mode": "demo",
  "capabilities": ["metadata", "ratings", "offers"],
  "country": "US",
  "currency": "USD"
}
```

创建同步记录返回 `202 Accepted`。Demo 在请求内完成本地同步，响应中的任务已经处于终态；Live 则由后台执行器处理。合法的无数据结果 `no_data` 按成功处理，且保留同一映射和能力上次真正取得数据的 `last_data_at`；第一次没有数据时该字段为空。`not_supported` 不计为成功：全部能力成功或合法无数据时为 `succeeded`，部分成功时为 `partial`，全部不支持或失败时为 `failed`。当前 Demo 不支持 `players`；页面默认同时请求资料、评分、报价和玩家数，因此会显示“部分完成”。

来源映射未确认时返回 `409 SOURCE_NOT_LINKED`。同步记录会绑定当时的来源映射修订号；更换映射后，旧修订的观察值仍保留历史记录，但不会作为当前评分或报价展示。重复同步只展示当前映射各维度的最新值。资料同步保留人工覆盖的字段；清除覆盖后恢复当前来源资料。Demo 同步不代表真实 provider 已接入。

### Live 发现与任务

- `GET /game-catalog/search?mode=live&provider=igdb&query=Halo`：名称搜索，需要 Twitch 凭据；缺配置返回 `412 SOURCE_NOT_CONFIGURED`。
- `GET /game-catalog/search?mode=live&provider=steam&query=570`：明确 AppID 引用候选，不核实商店标题；0、非数字和超出 uint32 的 ID 无效。候选仍需确认导入或关联。
- Live 导入与链接更新请求形状与 Demo 相同，提交查询所得 `candidate_revision`；不能把 Demo 的修订用于 Live。
- Live 同步能力包括 `metadata`、`ratings`、`players`、`news`；本阶段无真实 `offers`。客户端显式请求来源不支持的能力时，该来源结果为 `not_supported`。

Live 创建任务在游戏文件中原子保存队列和幂等记录，返回 `202` 与 `queued`。后台最多同时执行两个任务，同游戏不会同时运行；排队上限 100。相同任务工作快照仍活动时，新幂等键可以引用同一任务；原键重放始终取原任务。轮询详情直到终态，客户端断开不取消已接受任务。

取消通过 `POST /game-catalog/jobs/{id}/cancel?mode=live`，先保存取消状态，再取消上游读取；已保存的数据保留，迟到结果不能继续提交。启动将旧进程的 running 任务标为 interrupted，不自动重做未知结果。任务总预算 90 秒，每个来源读取预算 15 秒。预算超时不会标为成功；未执行能力记录 `SOURCE_TIMEOUT`，已有成功时为 `partial`，否则为 `failed`。映射或人工资料在读取期间变化时丢弃过期结果，任务记录 `SOURCE_CHANGED`。

`ratings` 可同时含 IGDB 用户分、IGDB 媒体汇总和 Steam 好评率；分别保留原始指标与样本数。Steam 评论还返回 `positive_count` / `negative_count`。`players` 展示最新实际快照，`news` 返回标题、链接和实际发表／获取时间；它们不补造历史。来源状态保留最后尝试、最后有数据时间、错误码及可用的 `retry_after`。

真实来源错误与存储错误分开：400 `SOURCE_INVALID_QUERY`，412 `SOURCE_NOT_CONFIGURED`，429 `SOURCE_RATE_LIMITED` / `QUEUE_FULL`，502 `SOURCE_AUTH_FAILED` / `SOURCE_INVALID_RESPONSE` / `SOURCE_UNAVAILABLE`。限流可携带 `Retry-After`。来源独立结果记录在任务及详情中，单个失败不会回滚此前已提交的其他能力结果。

目录接口常见错误：`INVALID_QUERY`（参数无效）、`LIVE_DISABLED`、`CANDIDATE_NOT_FOUND`、`GAME_NOT_FOUND`、`LINK_CONFLICT`（来源 ID 已被其他游戏使用）、`REVISION_CONFLICT`、`IDEMPOTENCY_CONFLICT`、`SOURCE_NOT_LINKED`、`SOURCE_NOT_CONFIGURED`、`STORE_UNAVAILABLE`。

### 获取游戏详情

获取指定游戏的详细信息。

**请求**

```
GET /api/v1/games/{id}
```

**参数**

| 参数 | 类型 | 位置 | 必填 | 描述 |
|------|------|------|------|------|
| id | string | path | 是 | 本地不透明游戏 ID；数字形式也不表示已关联 Steam |

**响应**

```json
{
  "id": "730",
  "name": "Counter-Strike 2",
  "description": "A free-to-play tactical FPS...",
  "release_date": "2023-09-27T00:00:00Z",
  "developer": "Valve",
  "publisher": "Valve",
  "genres": ["Action", "FPS"],
  "tags": ["Multiplayer", "Competitive"],
  "metacritic_score": 83,
  "opencritic_score": 85,
  "current_price": {
    "price": 0,
    "currency": "USD",
    "time": "2024-01-15T10:30:00Z"
  },
  "is_on_sale": false,
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**错误响应**

| 状态码 | 错误码 | 描述 |
|--------|--------|------|
| 404 | GAME_NOT_FOUND | 游戏不存在 |

---

### 搜索游戏

搜索游戏列表。

**请求**

```
GET /api/v1/games
```

**参数**

| 参数 | 类型 | 位置 | 必填 | 默认值 | 描述 |
|------|------|------|------|--------|------|
| query | string | query | 否 | - | 搜索关键词 |
| genres | []string | query | 否 | - | 游戏类型筛选 |
| min_price | float | query | 否 | - | 最低价格 |
| max_price | float | query | 否 | - | 最高价格 |
| on_sale | bool | query | 否 | - | 是否打折 |
| page | int | query | 否 | 1 | 页码 |
| page_size | int | query | 否 | 20 | 每页数量 (最大100) |

结果默认按游戏 ID 升序排列；`total` 为所有条件匹配的记录数，包含当前页以外的结果。`genres` 中多个类型按 OR 匹配，与关键词、价格和打折条件按 AND 组合。超出结果范围的正常页码返回空 `games`，保留完整 `total`。

`page <= 0` 按 1 处理；`page_size <= 0` 或大于 100 时使用 20。页码产生无法表示的分页偏移时返回 HTTP 400，错误码 `INVALID_REQUEST`，不再触发服务异常。打折列表使用相同分页校验。

**响应**

```json
{
  "games": [
    {
      "id": "730",
      "name": "Counter-Strike 2",
      "is_on_sale": false,
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 150,
  "page": 1,
  "page_size": 20,
  "total_pages": 8
}
```

---

### 创建游戏

创建新的游戏记录。

**请求**

```
POST /api/v1/games
```

**请求体**

```json
{
  "id": "730",
  "name": "Counter-Strike 2",
  "description": "A free-to-play tactical FPS...",
  "developer": "Valve",
  "publisher": "Valve",
  "genres": ["Action", "FPS"],
  "tags": ["Multiplayer", "Competitive"]
}
```

**响应**

`201 Created`

```json
{
  "id": "730",
  "name": "Counter-Strike 2",
  "description": "A free-to-play tactical FPS...",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**错误响应**

| 状态码 | 错误码 | 描述 |
|--------|--------|------|
| 400 | INVALID_REQUEST | 请求参数无效 |
| 409 | GAME_EXISTS | 游戏已存在 |

---

### 更新游戏

更新游戏信息。

**请求**

```
PUT /api/v1/games/{id}
```

**请求体**

```json
{
  "description": "Updated description...",
  "developer": "Valve Corporation",
  "genres": ["Action", "FPS", "Tactical"]
}
```

**响应**

`200 OK`

---

### 删除游戏

删除游戏记录。

**请求**

```
DELETE /api/v1/games/{id}
```

**响应**

`204 No Content`

---

### 更新游戏价格

更新游戏的当前价格。

**请求**

```
PUT /api/v1/games/{id}/price
```

**请求体**

```json
{
  "price": 29.99,
  "currency": "USD"
}
```

**支持的货币**

- USD - 美元
- CNY - 人民币
- EUR - 欧元
- GBP - 英镑
- JPY - 日元

**响应**

`200 OK`

---

### 从 Steam 同步

兼容入口使用 legacy-noop 同步演示数据，响应带 `X-Gosling-Data-Mode: demo` 和 `X-Gosling-Sync-Source: legacy-noop`。真实来源同步使用聚合目录的 `sync-jobs` 接口。

**请求**

```
POST /api/v1/games/{id}/sync
```

**响应**

`200 OK`

---

### 获取打折游戏

获取当前正在打折的游戏列表。

**请求**

```
GET /api/v1/games/on-sale
```

**参数**

| 参数 | 类型 | 位置 | 必填 | 默认值 | 描述 |
|------|------|------|------|--------|------|
| page | int | query | 否 | 1 | 页码 |
| page_size | int | query | 否 | 20 | 每页数量 |

---

### 获取高分游戏

获取评分最高的游戏。

**请求**

```
GET /api/v1/games/top-rated
```

**参数**

| 参数 | 类型 | 位置 | 必填 | 默认值 | 描述 |
|------|------|------|------|--------|------|
| limit | int | query | 否 | 10 | 返回数量 (最大100) |

---

## 错误码说明

| 错误码 | HTTP 状态码 | 描述 |
|--------|-------------|------|
| GAME_NOT_FOUND | 404 | 游戏不存在 |
| GAME_EXISTS | 409 | 游戏已存在 |
| INVALID_REQUEST | 400 | 请求参数无效 |
| INVALID_GAME_ID | 400 | 无效的游戏ID |
| INVALID_PRICE | 400 | 无效的价格 |
| INTERNAL_ERROR | 500 | 服务器内部错误 |

---

## 数据模型

### GameDTO

| 字段 | 类型 | 描述 |
|------|------|------|
| id | string | 游戏ID |
| name | string | 游戏名称 |
| description | string | 游戏描述 |
| release_date | datetime | 发布日期 |
| developer | string | 开发商 |
| publisher | string | 发行商 |
| genres | []string | 游戏类型 |
| tags | []string | 标签 |
| metacritic_score | int | Metacritic 评分 (0-100) |
| opencritic_score | int | OpenCritic 评分 (0-100) |
| current_price | PriceDTO | 当前价格 |
| price_histories | []PriceDTO | 价格历史 |
| is_on_sale | bool | 是否打折 |
| updated_at | datetime | 更新时间 |

### PriceDTO

| 字段 | 类型 | 描述 |
|------|------|------|
| price | float | 价格 |
| currency | string | 货币代码 |
| time | datetime | 记录时间 |
