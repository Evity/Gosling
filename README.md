## 架构分层设计

```bash
├── cmd                      # 入口文件
│   ├── main.go
├── internal
│   ├── application          # 应用层（协调领域对象，处理用例）
│   │   │   └── service.go   # 内部代码（不对外暴露）
│   ├── domain               # 领域层 游戏核心领域（限界上下文）核心业务逻辑
│   │   ├── aggregate        # 聚合根
│   │   │   ├──game          # 领域模型
│   │   │   │   └── game.go
│   │   │   ├── review /      # 评分聚合根（可选）
│   │   │   └── user         # 用户上下文（另一个限界上下文）
│   │   ├── value            # 值对象
│   │   ├── event            # 领域事件
│   │   ├── service          # 领域服务（无状态）
│   │   ├── factory          # 复杂对象工厂
│   │   └── repo             # 仓储接口
│   ├── infrastructure       # 基础设施层（技术实现）
│   │   ├── database         # 数据库实现（MySQL、ES、Redis）
│   │   ├── api              # 外部 API 调用（Steam、Opencritic）
│   │   ├── cache            # 缓存实现
│   │   ├── mq               # 消息队列
│   │   ├── persistence      # 数据库实现
│   │   │   ├── dal          # 数据访问对象（DAO）
│   │   │   └── convertor    # PO <-> 领域模型转换
│   │   ├── client           # 外部服务调用（防腐层）
│   │   ├── wire             # 依赖注入配置
│   │   └── interfaces       # 接口层
│   │       ├── rest         # REST API（GinEcho 路由）
│   │       └── grpc         # gRPC 接口（可选）
├── pkg                      # 可复用的公共组件（工具类、第三方适配）
│   ├── esclient             # Elasticsearch 封装
│   └── steamapi             # Steam API 客户端
├── configs                  # 配置文件
├── script                   # 部署脚本
├── wire.go                  # 依赖注入入口
├── main.go                  # 服务启动入口
└── README.md
```


### 关键组件集成

####组件清单
| 组件|用途| 推荐库|
| --- | --- | --- |
|Web 框架|HTTP API 开发|Gin/Echo|
|数据库|用户数据存储|GORM + MySQL|
|搜索|游戏数据存储/搜索|Elasticsearch Go Client|
|缓存|热点数据缓存|Go-Redis|
|消息队列|异步任务/领域事件|RabbitMQ (amqp-go)|
|配置管理|多环境配置|Viper|
|依赖注入|组件依赖管理|Google Wire|
|监控|系统指标收集|Prometheus Client|

### 领域事件处理示例
#### 价格变更事件处理

```go
// 在领域模型中触发事件
func (g *Game) UpdatePrice(newPrice float64) error {
    if g.CurrentPrice() == newPrice {
        return nil
    }

    event := domain.PriceChangedEvent{
        GameID:    g.ID,
        OldPrice:  g.CurrentPrice(),
        NewPrice:  newPrice,
        ChangedAt: time.Now(),
    }

    g.AddEvent(event) // 记录领域事件
    g.price = newPrice
    return nil
}

// 事件处理器
type PriceChangeHandler struct {
    repo      domain.GameRepository
    cache     domain.Cache
}

func (h *PriceChangeHandler) Handle(ctx context.Context, event domain.PriceChangedEvent) error {
    // 1. 更新缓存
    if err := h.cache.Delete(ctx, "game:"+event.GameID); err != nil {
        return err
    }

    // 2. 记录价格变化历史
    game, err := h.repo.FindByID(event.GameID)
    if err != nil {
        return err
    }

    game.PriceHistories = append(game.PriceHistories, domain.PriceHistory{
        Price:     event.NewPrice,
        Timestamp: event.ChangedAt,
    })

    return h.repo.Save(game)
}
```


### 部署架构建议
```mermaid
graph TD
    A[Client] --> B[API Gateway]
    B --> C[Game Service]
    B --> D[User Service]
    C --> E[Elasticsearch]
    C --> F[Redis]
    D --> G[MySQL]
    C --> H[RabbitMQ]
    H --> I[Data Collector]
    I --> J[Steam API]
    I --> K[Metacritic Scraper]
    M[Prometheus] --> N[Grafana]
```

### 优势与扩展性

    DDD 优势：

        清晰的业务边界划分（游戏、用户等限界上下文）

        领域模型直接反映业务需求

        方便进行单元测试（领域层与基础设施解耦）

    Go 语言优势：

        高性能并发处理（适合数据采集场景）

        编译部署简单

        丰富的标准库

    扩展性设计：

        通过事件总线实现松耦合

        仓储接口支持多种数据源

        可独立扩展数据采集模块

    性能优化点：

        Redis 缓存热点游戏数据

        Elasticsearch 聚合分析价格趋势

        使用 Go 协程处理批量数据采集

### 关键实现步骤

    定义核心领域模型：

        使用 Event Storming 方法明确业务场景

        识别聚合根、实体、值对象

    实现基础设施：

        配置数据库连接

        封装第三方 API 客户端

    开发应用服务：

        实现用例流程图对应的服务方法

        集成领域事件发布机制

    构建接口层：

        实现 REST API

        添加 Prometheus 监控端点

    部署与监控：

        配置 Docker/Kubernetes

        设置 Grafana 监控看板
