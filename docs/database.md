# Gosling 数据库设计文档

## 概述

Gosling 项目采用多数据库架构，针对不同的数据特性和访问模式选择最合适的存储方案：

| 数据库 | 用途 | 数据类型 |
|--------|------|----------|
| **MySQL** | 主数据存储 | 用户、游戏、评测、收藏等结构化数据 |
| **Redis** | 缓存层 | 热点数据缓存、分布式锁、会话管理 |
| **Elasticsearch** | 搜索引擎 | 游戏全文搜索、复杂查询 |
| **ClickHouse** | 分析数据库 | 价格历史、事件追踪、统计分析 |

## 架构设计

```
┌─────────────────────────────────────────────────────────────┐
│                      Application Layer                       │
├─────────────────────────────────────────────────────────────┤
│                     Domain Layer (DDD)                       │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │   GameAgg   │  │   UserAgg   │  │     ReviewAgg       │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
├─────────────────────────────────────────────────────────────┤
│                   Repository Interfaces                      │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │GameRepository│ │UserRepository│ │  ReviewRepository   │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
├─────────────────────────────────────────────────────────────┤
│                  Infrastructure Layer                        │
│  ┌───────────────────────────────────────────────────────┐  │
│  │                   Database Manager                     │  │
│  ├─────────┬─────────┬──────────────┬───────────────────┤  │
│  │  MySQL  │  Redis  │Elasticsearch │    ClickHouse     │  │
│  │ Client  │ Client  │   Client     │      Client       │  │
│  └─────────┴─────────┴──────────────┴───────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

## 数据库连接管理

### 统一管理器 (Database Manager)

位置：`internal/infrastructure/database/manager.go`

```go
// 创建管理器
manager := database.NewManager(cfg)

// 初始化所有连接
err := manager.Initialize(ctx)

// 或初始化必需的连接
err := manager.InitializeRequired(ctx, "mysql", "redis")

// 获取客户端
mysql := manager.MySQL()
redis := manager.Redis()
es := manager.Elasticsearch()
ch := manager.ClickHouse()

// 健康检查
results := manager.HealthCheck(ctx)

// 关闭所有连接
manager.Close()
```

### MySQL 客户端

位置：`internal/infrastructure/database/mysql.go`

```go
// 创建客户端
client, err := database.NewMySQLClient(cfg.MySQL)

// 事务操作
err := client.WithTransaction(ctx, func(tx *sql.Tx) error {
    // 在事务中执行操作
    return nil
})

// 健康检查
err := client.HealthCheck(ctx)
```

### Redis 客户端

位置：`internal/infrastructure/database/redis.go`

```go
// 创建客户端
client, err := database.NewRedisClient(cfg.Redis)

// 基本操作
client.Set(ctx, "key", "value", time.Hour)
val, err := client.Get(ctx, "key")

// 哈希操作
client.HSet(ctx, "hash", "field", "value")
client.HGetAll(ctx, "hash")

// 有序集合
client.ZAdd(ctx, "zset", redis.Z{Score: 1.0, Member: "item"})
```

### Elasticsearch 客户端

位置：`internal/infrastructure/database/elasticsearch.go`

```go
// 创建客户端
client, err := database.NewElasticsearchClient(cfg.Elasticsearch)

// 索引文档
client.Index(ctx, "games", "123", gameDoc)

// 搜索
docs, total, err := client.Search(ctx, "games", query)

// 批量索引
client.BulkIndex(ctx, "games", docsMap)
```

### ClickHouse 客户端

位置：`internal/infrastructure/database/clickhouse.go`

```go
// 创建客户端
client, err := database.NewClickHouseClient(cfg.ClickHouse)

// 批量插入
batch, _ := client.PrepareBatch(ctx, "INSERT INTO table ...")
batch.Append(...)
batch.Send()

// 异步插入（高吞吐）
client.AsyncInsert(ctx, query, false, args...)
```

## 数据库迁移

### 迁移文件

位置：`internal/infrastructure/database/migrations/`

命名规则：`{版本号}_{描述}.{up|down}.sql`

示例：
- `000001_create_users_table.up.sql`
- `000001_create_users_table.down.sql`

### 使用迁移器

```go
// 创建迁移器
migrator, err := database.NewMigrator(db, "app_db")

// 执行所有迁移
migrator.Up()

// 回滚一步
migrator.Down()

// 回滚所有
migrator.DownAll()

// 查看当前版本
version, dirty, _ := migrator.Version()
```

## MySQL 表结构

### users（用户表）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键 |
| uuid | VARCHAR(36) | 唯一标识 |
| username | VARCHAR(50) | 用户名 |
| email | VARCHAR(255) | 邮箱 |
| password_hash | VARCHAR(255) | 密码哈希 |
| nickname | VARCHAR(100) | 昵称 |
| avatar_url | VARCHAR(500) | 头像URL |
| status | TINYINT | 状态 (1:active, 0:inactive, -1:banned) |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |

### games（游戏表）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键 |
| steam_app_id | VARCHAR(20) | Steam App ID |
| name | VARCHAR(255) | 游戏名称 |
| description | TEXT | 详细描述 |
| short_description | VARCHAR(500) | 简短描述 |
| release_date | DATE | 发布日期 |
| developer | VARCHAR(255) | 开发商 |
| publisher | VARCHAR(255) | 发行商 |
| metacritic_score | TINYINT | Metacritic 评分 |
| opencritic_score | TINYINT | OpenCritic 评分 |
| current_price | DECIMAL(10,2) | 当前价格 |
| current_currency | VARCHAR(3) | 货币类型 |
| is_free | BOOLEAN | 是否免费 |
| status | TINYINT | 状态 |

### reviews（评测表）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键 |
| uuid | VARCHAR(36) | 唯一标识 |
| user_id | BIGINT | 用户ID |
| game_id | BIGINT | 游戏ID |
| rating | TINYINT | 评分 (1-10) |
| title | VARCHAR(200) | 标题 |
| content | TEXT | 内容 |
| playtime_hours | INT | 游玩时长 |
| is_recommended | BOOLEAN | 是否推荐 |
| helpful_count | INT | 有用数 |
| unhelpful_count | INT | 无用数 |
| status | TINYINT | 状态 |

## 仓储实现

### MySQL 仓储

位置：`internal/infrastructure/persistence/mysql/`

```go
// 游戏仓储
gameRepo := mysql.NewMySQLGameRepository(mysqlClient)
game, err := gameRepo.FindByID(ctx, "730")
games, total, err := gameRepo.Search(ctx, "counter", 10, 0)

// 用户仓储
userRepo := mysql.NewMySQLUserRepository(mysqlClient)
user, err := userRepo.FindByUsername(ctx, "john")

// 评测仓储
reviewRepo := mysql.NewMySQLReviewRepository(mysqlClient)
reviews, total, err := reviewRepo.FindByGameID(ctx, gameID, 10, 0)
```

### Redis 缓存

位置：`internal/infrastructure/persistence/redis/`

```go
// 缓存实现
cache := redis.NewRedisCache(redisClient)

// 获取或设置
cache.GetOrSetJSON(ctx, "game:730", &game, time.Hour, func() (interface{}, error) {
    return gameRepo.FindByID(ctx, "730")
})

// 分布式锁
redis.WithLock(ctx, redisClient, "resource-key", func() error {
    // 临界区操作
    return nil
})
```

### ClickHouse 分析

位置：`internal/infrastructure/persistence/clickhouse/`

```go
// 分析仓储
analytics := clickhouse.NewAnalyticsRepository(chClient)

// 初始化表结构
analytics.InitSchema(ctx)

// 批量插入价格记录
analytics.InsertPriceRecordsBatch(ctx, records)

// 获取价格分析
priceData, err := analytics.GetPriceAnalytics(ctx, "730")

// 获取价格趋势
trend, err := analytics.GetPriceTrend(ctx, "730", 30)
```

## 配置说明

配置文件：`configs/config.yaml`

```yaml
# MySQL 配置
mysql:
  host: localhost
  port: 3306
  user: app_user
  password: userpass
  database: app_db
  max_open_conns: 100    # 最大连接数
  max_idle_conns: 10     # 最大空闲连接
  conn_max_lifetime: 3600 # 连接最大生命周期（秒）

# Redis 配置
redis:
  host: localhost
  port: 6379
  password: redispass
  db: 0
  pool_size: 100

# Elasticsearch 配置
elasticsearch:
  hosts:
    - http://localhost:9200
  username: ""
  password: ""
  index_prefix: gosling

# ClickHouse 配置
clickhouse:
  host: localhost
  port: 9001
  user: admin
  password: chpass
  database: analytics
```

### 环境变量覆盖

支持通过环境变量覆盖配置：

- `MYSQL_HOST` - MySQL 主机
- `MYSQL_PASSWORD` - MySQL 密码
- `REDIS_HOST` - Redis 主机
- `REDIS_PASSWORD` - Redis 密码

## 最佳实践

### 1. 连接管理

- 使用 `Manager` 统一管理所有数据库连接
- 应用启动时初始化，关闭时释放
- 定期执行健康检查

### 2. 事务处理

```go
// 使用 WithTransaction 确保事务正确处理
err := mysqlClient.WithTransaction(ctx, func(tx *sql.Tx) error {
    // 所有操作在同一事务中
    if err := op1(tx); err != nil {
        return err // 自动回滚
    }
    if err := op2(tx); err != nil {
        return err // 自动回滚
    }
    return nil // 自动提交
})
```

### 3. 缓存策略

- **Cache-Aside**: 读取时先查缓存，未命中则查数据库并写入缓存
- **Write-Through**: 写入时同时更新缓存和数据库
- **TTL**: 根据数据类型设置合适的过期时间

```go
// Cache-Aside 示例
game, err := cache.GetOrSetJSON(ctx, key, &result, ttl, func() (interface{}, error) {
    return repo.FindByID(ctx, id)
})
```

### 4. 分布式锁

```go
// 防止并发问题
err := redis.WithLock(ctx, client, "price-update:730", func() error {
    // 更新价格操作
    return nil
}, redis.LockOptions{
    TTL:        30 * time.Second,
    RetryTimes: 3,
    RetryDelay: 100 * time.Millisecond,
})
```

### 5. 批量操作

对于大量数据，使用批量操作提高效率：

```go
// ClickHouse 批量插入
batch, _ := client.PrepareBatch(ctx, insertQuery)
for _, record := range records {
    batch.Append(...)
}
batch.Send()

// Elasticsearch 批量索引
client.BulkIndex(ctx, "games", docsMap)
```

## 监控与运维

### 健康检查端点

```go
// 获取所有数据库健康状态
results := manager.HealthCheck(ctx)
for db, err := range results {
    if err != nil {
        log.Printf("%s unhealthy: %v", db, err)
    }
}
```

### 连接池监控

MySQL 连接池统计：
```go
stats := mysqlClient.DB().Stats()
// stats.OpenConnections - 当前打开连接数
// stats.InUse - 使用中的连接数
// stats.Idle - 空闲连接数
```

## 文件结构

```
internal/infrastructure/
├── database/
│   ├── manager.go          # 数据库管理器
│   ├── mysql.go            # MySQL 客户端
│   ├── redis.go            # Redis 客户端
│   ├── elasticsearch.go    # ES 客户端
│   ├── clickhouse.go       # ClickHouse 客户端
│   ├── migrate.go          # 迁移管理
│   └── migrations/         # SQL 迁移文件
│       ├── 000001_create_users_table.up.sql
│       ├── 000001_create_users_table.down.sql
│       └── ...
├── persistence/
│   ├── mysql/
│   │   ├── game_repository.go
│   │   ├── user_repository.go
│   │   └── review_repository.go
│   ├── redis/
│   │   ├── cache.go
│   │   └── lock.go
│   ├── es/
│   │   ├── es_game_repo.go
│   │   └── game_document.go
│   └── clickhouse/
│       └── analytics_repository.go
└── config/
    └── config.go           # 配置结构
```
