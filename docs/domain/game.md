# 领域模型文档

## 概述

Gosling 采用领域驱动设计 (DDD) 架构，核心领域是游戏数据聚合。

## 限界上下文

### 1. 游戏上下文 (Game Context)

负责游戏数据的管理，包括游戏信息、价格跟踪等。

**聚合根**: `GameAgg`

### 2. 用户上下文 (User Context)

负责用户账户管理、收藏等。

**聚合根**: `UserAgg` (待实现)

### 3. 评论上下文 (Review Context)

负责用户评论和评分管理。

**聚合根**: `ReviewAgg` (待实现)

---

## 游戏聚合 (Game Aggregate)

### 聚合根: GameAgg

游戏聚合根包含游戏的所有核心信息和业务逻辑。

```go
type GameAgg struct {
    id              string
    name            string
    description     string
    releaseDate     time.Time
    developer       string
    publisher       string
    genres          []string
    tags            []string
    metacriticScore int
    openCriticScore int
    priceHistories  []PriceHistory
    currentPrice    PriceHistory
    updatedAt       time.Time
    events          []DomainEvent
}
```

#### 业务规则

1. **ID 不可变**: 游戏 ID 一旦创建不可修改
2. **名称不可变**: 游戏名称一旦创建不可修改
3. **评分范围**: Metacritic 和 OpenCritic 评分必须在 0-100 之间
4. **发布日期限制**: 发布日期不能超过未来 10 年
5. **价格非负**: 价格必须 >= 0

#### 业务方法

| 方法 | 描述 | 产生事件 |
|------|------|----------|
| `UpdatePrice(price)` | 更新游戏价格 | `PriceChangedEvent` |
| `IsOnSale()` | 检查是否打折 | - |
| `SetMetacriticScore(score)` | 设置评分 | - |

### 值对象: PriceHistory

表示某一时刻的价格记录。

```go
type PriceHistory struct {
    price     float64
    currency  Currency
    timestamp time.Time
}
```

#### 特性

- **不可变**: 创建后不可修改
- **值相等**: 通过所有字段值判断相等性

#### 业务规则

1. 价格必须 >= 0
2. 货币不能为空

### 值对象: Currency

表示货币类型。

```go
type Currency struct {
    code   string
    name   string
    symbol string
}
```

#### 支持的货币

| 代码 | 名称 | 符号 |
|------|------|------|
| USD | US Dollar | $ |
| CNY | Chinese Yuan | ¥ |
| EUR | Euro | € |
| GBP | British Pound | £ |
| JPY | Japanese Yen | ¥ |

---

## 领域事件

### PriceChangedEvent

当游戏价格变更时触发。

```go
type PriceChangedEvent struct {
    GameID      string
    OldPrice    float64
    NewPrice    float64
    OldCurrency Currency
    NewCurrency Currency
    ChangedAt   time.Time
}
```

#### 事件处理

1. 更新搜索索引
2. 通知订阅用户
3. 记录价格历史

---

## 仓储接口

### GameRepository

游戏仓储接口，定义了游戏聚合的持久化操作。

```go
type GameRepository interface {
    FindByID(ctx context.Context, id string) (*GameAgg, error)
    FindByIDs(ctx context.Context, ids []string) ([]*GameAgg, error)
    Search(ctx context.Context, query string, limit, offset int) ([]*GameAgg, int64, error)
    Save(ctx context.Context, game *GameAgg) error
    SaveAll(ctx context.Context, games []*GameAgg) error
    Delete(ctx context.Context, id string) error
    Exists(ctx context.Context, id string) (bool, error)
}
```

### GameQueryRepository

游戏查询仓储接口，用于复杂查询 (CQRS 读模型)。

```go
type GameQueryRepository interface {
    FindByDeveloper(ctx context.Context, developer string, limit, offset int) ([]*GameAgg, error)
    FindByGenre(ctx context.Context, genre string, limit, offset int) ([]*GameAgg, error)
    FindOnSale(ctx context.Context, limit, offset int) ([]*GameAgg, error)
    FindTopRated(ctx context.Context, limit int) ([]*GameAgg, error)
}
```

---

## 实体关系图

```
┌─────────────────────────────────────────────────────────┐
│                      GameAgg                             │
│  (聚合根)                                                │
├─────────────────────────────────────────────────────────┤
│  - id: string                                           │
│  - name: string                                         │
│  - description: string                                  │
│  - releaseDate: time.Time                              │
│  - developer: string                                    │
│  - publisher: string                                    │
│  - genres: []string                                     │
│  - tags: []string                                       │
│  - metacriticScore: int                                │
│  - openCriticScore: int                                │
│  - currentPrice: PriceHistory ─────────────────┐       │
│  - priceHistories: []PriceHistory ─────────────┤       │
│  - events: []DomainEvent ──────────────────────┼───┐   │
└─────────────────────────────────────────────────┼───┼───┘
                                                  │   │
        ┌─────────────────────────────────────────┘   │
        │                                             │
        ▼                                             ▼
┌───────────────────────────┐         ┌───────────────────────────┐
│      PriceHistory         │         │      DomainEvent          │
│  (值对象)                  │         │  (接口)                    │
├───────────────────────────┤         ├───────────────────────────┤
│  - price: float64         │         │  + EventName(): string    │
│  - currency: Currency ────┼───┐     │  + OccurredAt(): time.Time│
│  - timestamp: time.Time   │   │     │  + AggregateID(): string  │
└───────────────────────────┘   │     └───────────────────────────┘
                                │                 △
                                │                 │
                                ▼     ┌───────────────────────────┐
                    ┌───────────────────────────┐ │
                    │        Currency           │ │  PriceChangedEvent
                    │  (值对象)                  │ │  (领域事件)
                    ├───────────────────────────┤ │
                    │  - code: string           │ │
                    │  - name: string           │ │
                    │  - symbol: string         │ │
                    └───────────────────────────┘
```

---

## 设计决策

### ADR-001: 使用 Elasticsearch 存储游戏数据

**状态**: 已采纳

**上下文**: 需要支持游戏的全文搜索、多字段搜索、聚合分析等功能。

**决策**: 使用 Elasticsearch 作为游戏数据的主要存储。

**后果**:
- ✅ 强大的全文搜索能力
- ✅ 灵活的聚合查询
- ❌ 需要维护数据同步

### ADR-002: 价格历史作为值对象

**状态**: 已采纳

**上下文**: 需要跟踪游戏价格变化历史。

**决策**: 将 PriceHistory 设计为不可变的值对象，存储在游戏聚合内。

**后果**:
- ✅ 数据一致性保证
- ✅ 简化聚合边界
- ❌ 历史数据增长可能影响性能

### ADR-003: 领域事件驱动

**状态**: 已采纳

**上下文**: 价格变更需要触发多个下游操作（通知、索引更新等）。

**决策**: 使用领域事件模式，在聚合内收集事件，由应用层发布。

**后果**:
- ✅ 解耦业务逻辑
- ✅ 支持异步处理
- ✅ 便于审计追踪


## 多来源目录模型

`GameAgg` 是兼容接口模型；当前 Games 聚合目录使用 `CatalogGame` 和 `CatalogState`，具体存储决策见 [ADR 0004](../architecture/adr/0004-game-catalog-source-provenance.md) 与 [ADR 0005](../architecture/adr/0005-live-game-source-workers.md)。旧模型中的 Metacritic / OpenCritic 字段不代表这两个来源已经接入。

| 类型 | 当前职责与约束 |
| --- | --- |
| `CatalogGame` | 本地稳定身份；资料修订与人工修订分开。来源不能覆盖人工字段。Steam 本地 AppID 引用使用 `unknown` 类型，不推断基础版或发行信息 |
| `ExternalGameLink` | 每游戏每 provider 一个当前已确认映射；外部 ID 在同模式、同 provider 下唯一。更换时递增映射修订 |
| `SuggestedSourceLink` | IGDB 返回的关联建议；未经人工确认不能成为 Steam 映射 |
| `SourceStamp` | 模式、游戏、映射 ID / 修订、provider、外部 ID 和实际来源 URL；来源 URL 缺失时不编造 |
| `RatingSnapshot` | 指标和量尺独立保存；0 与缺失值区分。Steam 正评、负评和总样本非负，并校验总和一致 |
| `PlayerSample` / `NewsItem` | 保存实际玩家样本或新闻标题、链接与时间；当前投影仅取有效映射的最新观测，新闻去重排序 |
| `SourceState` | 按能力记录状态、尝试时间、最近有数据时间、错误码与可选重试时间；失败和 `no_data` 不伪造新数据时间 |
| `SyncJob` | 持久化来源映射和人工修订快照、各能力进度、所属启动实例、领取次数与取消意图；取消或修订变化后，迟到数据无法提交 |

`LiveGameSource` 是领域端口，外部 HTTP 协议、认证、重试和响应解析均在 infrastructure 实现。application 编排任务并通过 `CatalogStore.Transact` 提交。Demo 与 Live 数据及幂等记录保持隔离；新增字段是 schema 1 的可选扩展。
