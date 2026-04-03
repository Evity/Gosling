# Gosling 项目开发规范

## 核心原则

**每次都要测试，测试覆盖率要高，测试要边界条件都覆盖到。每次完成一个需求，就生成相应文档。**

---

## 架构规范 (DDD - 领域驱动设计)

### 分层架构

```
├── cmd/                          # 应用入口
│   └── main.go
├── internal/                     # 内部代码（不对外暴露）
│   ├── application/              # 应用层 - 用例编排
│   │   ├── service/              # 应用服务
│   │   ├── dto/                  # 数据传输对象
│   │   └── assembler/            # DTO <-> Domain 转换器
│   ├── domain/                   # 领域层 - 核心业务逻辑
│   │   ├── aggregate/            # 聚合根
│   │   │   ├── game/             # 游戏聚合
│   │   │   ├── user/             # 用户聚合
│   │   │   └── review/           # 评论聚合
│   │   ├── entity/               # 实体
│   │   ├── value/                # 值对象
│   │   ├── event/                # 领域事件
│   │   ├── service/              # 领域服务（无状态）
│   │   ├── factory/              # 工厂
│   │   └── repo/                 # 仓储接口
│   └── infrastructure/           # 基础设施层 - 技术实现
│       ├── persistence/          # 持久化实现
│       │   ├── mysql/            # MySQL 仓储实现
│       │   ├── es/               # Elasticsearch 仓储实现
│       │   └── convertor/        # PO <-> Domain 转换
│       ├── cache/                # 缓存实现
│       ├── mq/                   # 消息队列实现
│       ├── client/               # 外部服务客户端（防腐层）
│       ├── config/               # 配置加载
│       └── interfaces/           # 接口层
│           ├── rest/             # REST API (Gin)
│           ├── grpc/             # gRPC 接口
│           └── events/           # 事件处理器
├── pkg/                          # 可复用公共组件
│   ├── esclient/                 # Elasticsearch 封装
│   ├── steamapi/                 # Steam API 客户端
│   ├── errors/                   # 错误定义
│   └── utils/                    # 工具函数
├── configs/                      # 配置文件
├── docs/                         # 项目文档
│   ├── api/                      # API 文档
│   ├── architecture/             # 架构文档
│   └── domain/                   # 领域模型文档
└── test/                         # 测试相关
    ├── integration/              # 集成测试
    ├── e2e/                      # 端到端测试
    └── fixtures/                 # 测试数据
```

### 依赖规则

```
interfaces → application → domain ← infrastructure
                              ↑
                              │
                         (仅依赖接口)
```

- **领域层 (domain)**: 不依赖任何外部层，是核心
- **应用层 (application)**: 依赖领域层，协调用例
- **基础设施层 (infrastructure)**: 实现领域层定义的接口
- **接口层 (interfaces)**: 依赖应用层，处理 HTTP/gRPC 请求

---

## 测试规范

### 测试覆盖率要求

| 层级 | 最低覆盖率 | 说明 |
|------|-----------|------|
| Domain (领域层) | **90%** | 核心业务逻辑必须完全覆盖 |
| Application (应用层) | **80%** | 用例流程需要覆盖 |
| Infrastructure (基础设施层) | **70%** | 技术实现需要覆盖 |
| 整体项目 | **80%** | 总体覆盖率目标 |

### 边界条件测试

每个函数/方法必须测试以下边界条件：

1. **空值/零值**
   - nil 指针
   - 空字符串 ""
   - 零值 0
   - 空切片 []
   - 空 map

2. **边界值**
   - 最小值 (MinInt, 0, -1)
   - 最大值 (MaxInt, MaxFloat)
   - 边界附近值 (n-1, n, n+1)

3. **异常情况**
   - 无效输入
   - 超时
   - 网络错误
   - 数据库错误
   - 并发访问

4. **业务边界**
   - 价格为负数
   - 日期在未来
   - 重复数据
   - 权限不足

### 测试文件命名

```
xxx.go          # 源文件
xxx_test.go     # 单元测试
xxx_bench_test.go  # 基准测试 (可选)
```

### 测试示例

```go
func TestPriceHistory_NewPriceHistory(t *testing.T) {
    tests := []struct {
        name     string
        price    float64
        currency Currency
        wantErr  bool
        errMsg   string
    }{
        // 正常情况
        {"valid price", 99.99, USD, false, ""},
        {"zero price (free game)", 0, USD, false, ""},
        
        // 边界条件
        {"negative price", -1, USD, true, "price must ge 0"},
        {"max float price", math.MaxFloat64, USD, false, ""},
        {"min positive price", 0.01, USD, false, ""},
        
        // 异常情况
        {"invalid currency", 10, Currency{}, true, "invalid currency"},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := NewPriceHistory(tt.price, tt.currency)
            if (err != nil) != tt.wantErr {
                t.Errorf("NewPriceHistory() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if tt.wantErr && err.Error() != tt.errMsg {
                t.Errorf("error message = %v, want %v", err.Error(), tt.errMsg)
            }
            if !tt.wantErr && got.GetPrice() != tt.price {
                t.Errorf("price = %v, want %v", got.GetPrice(), tt.price)
            }
        })
    }
}
```

### 运行测试命令

```bash
# 运行所有测试
go test ./...

# 运行测试并显示覆盖率
go test -cover ./...

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# 运行特定包的测试
go test -v ./internal/domain/...

# 运行基准测试
go test -bench=. ./...
```

---

## 代码规范

### 命名规范

| 类型 | 规范 | 示例 |
|------|------|------|
| 包名 | 小写单词 | `game`, `user`, `pricehistory` |
| 接口 | 动词/形容词 + er | `Repository`, `Publisher`, `Validator` |
| 结构体 | 名词/名词短语 | `Game`, `PriceHistory`, `GameService` |
| 方法 | 动词开头 | `FindByID`, `Save`, `Validate` |
| 常量 | 大写下划线 | `MAX_RETRY`, `DEFAULT_TIMEOUT` |

### 错误处理

```go
// 定义领域错误
var (
    ErrGameNotFound    = errors.New("game not found")
    ErrInvalidPrice    = errors.New("price must be greater than or equal to 0")
    ErrDuplicateGame   = errors.New("game already exists")
)

// 错误包装
func (r *GameRepository) FindByID(id string) (*Game, error) {
    game, err := r.db.Find(id)
    if err != nil {
        return nil, fmt.Errorf("find game by id %s: %w", id, err)
    }
    return game, nil
}
```

### 值对象不变性

```go
// 值对象应该是不可变的
type Money struct {
    amount   int64  // 私有字段
    currency string
}

// 只提供 getter，不提供 setter
func (m Money) Amount() int64   { return m.amount }
func (m Money) Currency() string { return m.currency }

// 修改时返回新对象
func (m Money) Add(other Money) (Money, error) {
    if m.currency != other.currency {
        return Money{}, ErrCurrencyMismatch
    }
    return Money{
        amount:   m.amount + other.amount,
        currency: m.currency,
    }, nil
}
```

### 聚合根设计

```go
// 聚合根保护内部一致性
type Game struct {
    id             string
    name           string
    priceHistories []PriceHistory
    events         []DomainEvent // 收集领域事件
}

// 业务方法封装在聚合根内
func (g *Game) UpdatePrice(newPrice Money) error {
    if newPrice.Amount() < 0 {
        return ErrInvalidPrice
    }
    
    oldPrice := g.CurrentPrice()
    g.priceHistories = append(g.priceHistories, NewPriceHistory(newPrice))
    
    // 记录领域事件
    g.events = append(g.events, PriceChangedEvent{
        GameID:   g.id,
        OldPrice: oldPrice,
        NewPrice: newPrice,
    })
    
    return nil
}

// 获取并清空事件
func (g *Game) PullEvents() []DomainEvent {
    events := g.events
    g.events = nil
    return events
}
```

---

## 文档规范

### 文档类型

每次完成需求后，需要更新以下文档：

1. **API 文档** (`docs/api/`)
   - 使用 OpenAPI/Swagger 规范
   - 包含请求/响应示例
   - 错误码说明

2. **领域模型文档** (`docs/domain/`)
   - 聚合根说明
   - 实体关系图
   - 领域事件流

3. **架构决策记录** (`docs/architecture/adr/`)
   - ADR 格式记录重要决策

### 文档模板

#### API 文档模板

```markdown
## GET /api/v1/games/{id}

### 描述
获取游戏详情

### 参数
| 参数 | 类型 | 必填 | 描述 |
|------|------|------|------|
| id | string | 是 | 游戏ID (Steam AppID) |

### 响应
```json
{
  "id": "123456",
  "name": "Game Name",
  "price": 59.99,
  "metacritic_score": 85
}
```

### 错误码
| 状态码 | 错误码 | 描述 |
|--------|--------|------|
| 404 | GAME_NOT_FOUND | 游戏不存在 |
| 500 | INTERNAL_ERROR | 服务器内部错误 |
```

#### ADR 模板

```markdown
# ADR-001: 使用 Elasticsearch 存储游戏数据

## 状态
已采纳

## 上下文
需要支持游戏搜索功能，包括模糊搜索、多字段搜索

## 决策
使用 Elasticsearch 作为游戏数据的主要存储

## 后果
- 优点：强大的全文搜索能力
- 缺点：需要维护数据同步
```

---

## Git 提交规范

### Commit Message 格式

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Type 类型

| 类型 | 描述 |
|------|------|
| feat | 新功能 |
| fix | Bug 修复 |
| docs | 文档更新 |
| test | 测试相关 |
| refactor | 重构 |
| perf | 性能优化 |
| chore | 构建/工具变更 |

### 示例

```
feat(game): 添加游戏价格历史查询功能

- 实现 PriceHistory 值对象
- 添加 GetPriceHistory 仓储方法
- 完成单元测试 (覆盖率 95%)

Closes #123
```

---

## CI/CD 检查项

每次 PR 必须通过以下检查：

- [ ] 所有测试通过
- [ ] 测试覆盖率 >= 80%
- [ ] 代码风格检查 (golangci-lint)
- [ ] 无安全漏洞 (gosec)
- [ ] 文档已更新

---

## 依赖注入

使用 Google Wire 进行依赖注入：

```go
//go:build wireinject
// +build wireinject

package wire

import (
    "github.com/google/wire"
)

var GameSet = wire.NewSet(
    persistence.NewESGameRepository,
    wire.Bind(new(domain.GameRepository), new(*persistence.ESGameRepository)),
    
    cache.NewRedisCache,
    wire.Bind(new(domain.Cache), new(*cache.RedisCache)),
    
    application.NewGameService,
    rest.NewGameHandler,
)

func InitializeGameHandler() (*rest.GameHandler, error) {
    wire.Build(GameSet)
    return nil, nil
}
```

---

## 快速参考

```bash
# 生成 Wire 代码
wire ./internal/infrastructure/wire/...

# 运行测试
go test -v -cover ./...

# 代码检查
golangci-lint run

# 生成文档
swag init -g cmd/main.go
```
