# Gosling API 文档

## 概述

Gosling 是一个游戏数据聚合服务 API，提供游戏信息查询、搜索、价格跟踪等功能。

**Base URL**: `http://localhost:8080/api/v1`

## 认证

目前 API 不需要认证。

---

## 游戏接口

### 获取游戏详情

获取指定游戏的详细信息。

**请求**

```
GET /api/v1/games/{id}
```

**参数**

| 参数 | 类型 | 位置 | 必填 | 描述 |
|------|------|------|------|------|
| id | string | path | 是 | 游戏ID (Steam AppID) |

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

从 Steam API 同步游戏数据。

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
