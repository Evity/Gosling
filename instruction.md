# Gosling 项目部署指南

## 项目概述

Gosling 是一个基于 DDD（领域驱动设计）架构的游戏数据聚合服务，使用 Go 语言开发。项目集成了游戏数据采集、搜索、缓存、消息队列、监控等完整的微服务基础设施。

## 技术栈

| 组件 | 用途 | 版本 |
|------|------|------|
| Go | 主要开发语言 | 1.23.5 |
| Gin | Web 框架 | 1.10.0 |
| MySQL | 用户数据存储 | 8.3.0 |
| Elasticsearch | 游戏数据搜索 | 8.12.2 |
| Redis | 缓存 | 7.2.4 |
| RabbitMQ | 消息队列 | 3.13.2 |
| ClickHouse | 分析数据库 | 24.4.2 |
| PostgreSQL | SonarQube 数据库 | 16.2 |
| Prometheus | 监控指标收集 | 2.51.0 |
| Grafana | 监控可视化 | 10.3.2 |
| Jaeger | 链路追踪 | 1.55 |
| GitLab | 代码仓库/CI/CD | 16.9.1 |
| SonarQube | 代码质量审查 | 10.4.1 |

## 项目结构

```
├── cmd/                     # 入口文件
│   └── main.go
├── internal/
│   ├── application/         # 应用层（用例协调）
│   ├── domain/              # 领域层（核心业务逻辑）
│   └── infrastructure/      # 基础设施层（技术实现）
├── pkg/                     # 公共组件
│   ├── esclient/            # Elasticsearch 封装
│   └── steamapi/            # Steam API 客户端
├── configs/                 # 配置文件
├── grafana-provisioning/    # Grafana 配置
├── docker-compose.yml       # Docker 编排文件
├── prometheus.yml           # Prometheus 配置
├── filebeat.yml             # Filebeat 配置
├── logstash.conf            # Logstash 配置
└── clickhouse-config.xml    # ClickHouse 配置
```

## 环境要求

- Docker Engine 24.0+
- Docker Compose 2.0+
- 至少 16GB RAM（推荐 32GB）
- 至少 50GB 磁盘空间

## 快速开始

### 1. 克隆项目

```bash
git clone <repository-url>
cd Gosling
```

### 2. 系统配置（Linux）

在启动服务前，需要调整系统参数以支持 Elasticsearch：

```bash
# 设置 vm.max_map_count（Elasticsearch 要求）
sudo sysctl -w vm.max_map_count=262144

# 永久生效
echo "vm.max_map_count=262144" | sudo tee -a /etc/sysctl.conf
```

### 3. 启动核心服务

```bash
# 启动所有服务
docker-compose up -d

# 或仅启动核心服务（不含 CI/CD）
docker-compose up -d elasticsearch mysql redis rabbitmq prometheus
```

### 4. 验证服务状态

```bash
# 查看所有容器状态
docker-compose ps

# 查看日志
docker-compose logs -f <service-name>
```

## 服务访问地址

| 服务 | URL | 默认凭据 |
|------|-----|----------|
| Elasticsearch | http://localhost:9200 | elastic / elasticpass |
| Kibana | http://localhost:5601 | elastic / elasticpass |
| MySQL | localhost:3306 | root / rootpass 或 app_user / userpass |
| Redis | localhost:6379 | 密码: redispass |
| RabbitMQ 管理界面 | http://localhost:15672 | admin / adminpass |
| RabbitMQ AMQP | localhost:5672 | admin / adminpass |
| Prometheus | http://localhost:9090 | - |
| Grafana | http://localhost:3000 | admin / admin |
| Jaeger UI | http://localhost:16686 | - |
| GitLab | http://localhost:80 | root / gitlabpass |
| SonarQube | http://localhost:9000 | admin / admin |
| Docker Registry | http://localhost:5000 | - |
| ClickHouse HTTP | http://localhost:8123 | admin / chpass |
| ClickHouse TCP | localhost:9001 | admin / chpass |

## 数据库初始化

### MySQL 初始化

连接到 MySQL 并创建必要的表：

```bash
docker exec -it mysql mysql -u root -prootpass app_db
```

```sql
-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- 游戏收藏表
CREATE TABLE IF NOT EXISTS game_collections (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL,
    game_id VARCHAR(50) NOT NULL,
    added_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    UNIQUE KEY unique_user_game (user_id, game_id)
);
```

### Elasticsearch 初始化

创建游戏索引：

```bash
curl -X PUT "http://localhost:9200/games" \
  -u elastic:elasticpass \
  -H "Content-Type: application/json" \
  -d '{
    "settings": {
      "number_of_shards": 1,
      "number_of_replicas": 0
    },
    "mappings": {
      "properties": {
        "id": { "type": "keyword" },
        "name": { "type": "text", "analyzer": "standard" },
        "description": { "type": "text" },
        "price": { "type": "float" },
        "release_date": { "type": "date" },
        "developer": { "type": "keyword" },
        "publisher": { "type": "keyword" },
        "genres": { "type": "keyword" },
        "tags": { "type": "keyword" },
        "rating": { "type": "float" },
        "updated_at": { "type": "date" }
      }
    }
  }'
```

### ClickHouse 初始化

创建分析表：

```bash
docker exec -it clickhouse clickhouse-client --user admin --password chpass
```

```sql
CREATE DATABASE IF NOT EXISTS analytics;

-- 价格历史表
CREATE TABLE IF NOT EXISTS analytics.price_history (
    game_id String,
    price Float64,
    recorded_at DateTime,
    source String
) ENGINE = MergeTree()
ORDER BY (game_id, recorded_at);

-- 用户行为分析表
CREATE TABLE IF NOT EXISTS analytics.user_events (
    user_id UInt64,
    event_type String,
    game_id String,
    event_time DateTime,
    metadata String
) ENGINE = MergeTree()
ORDER BY (user_id, event_time);
```

### Redis 测试

```bash
docker exec -it redis redis-cli -a redispass
> PING
PONG
> SET test "hello"
OK
> GET test
"hello"
```

### RabbitMQ 配置

通过管理界面 http://localhost:15672 或命令行创建队列：

```bash
# 创建交换机和队列
docker exec -it rabbitmq rabbitmqadmin -u admin -p adminpass declare exchange name=game_events type=topic
docker exec -it rabbitmq rabbitmqadmin -u admin -p adminpass declare queue name=price_updates
docker exec -it rabbitmq rabbitmqadmin -u admin -p adminpass declare binding source=game_events destination=price_updates routing_key=price.*
```

## Go 应用开发

### 安装依赖

```bash
go mod download
```

### 生成依赖注入代码

```bash
# 安装 wire
go install github.com/google/wire/cmd/wire@latest

# 生成代码
wire ./...
```

### 运行应用

```bash
go run cmd/main.go
```

### 构建应用

```bash
go build -o gosling cmd/main.go
```

## 配置说明

### 环境变量配置

创建 `.env` 文件：

```env
# 数据库
MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_USER=app_user
MYSQL_PASSWORD=userpass
MYSQL_DATABASE=app_db

# Elasticsearch
ES_HOSTS=http://localhost:9200
ES_USERNAME=elastic
ES_PASSWORD=elasticpass

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=redispass

# RabbitMQ
RABBITMQ_HOST=localhost
RABBITMQ_PORT=5672
RABBITMQ_USER=admin
RABBITMQ_PASSWORD=adminpass

# ClickHouse
CLICKHOUSE_HOST=localhost
CLICKHOUSE_PORT=9000
CLICKHOUSE_USER=admin
CLICKHOUSE_PASSWORD=chpass
CLICKHOUSE_DATABASE=analytics
```

## 监控与日志

### Prometheus 指标

应用需要暴露 `/metrics` 端点，示例：

```go
import "github.com/prometheus/client_golang/prometheus/promhttp"

router.GET("/metrics", gin.WrapH(promhttp.Handler()))
```

### Grafana 仪表板

1. 访问 http://localhost:3000
2. 使用 admin/admin 登录
3. 添加 Prometheus 数据源（已预配置）
4. 导入仪表板模板

### 日志收集

Filebeat 自动收集所有 Docker 容器日志，发送到 Logstash，最终存储在 Elasticsearch。

通过 Kibana 查看日志：
1. 访问 http://localhost:5601
2. 创建索引模式 `logstash-*`
3. 使用 Discover 查看日志

## 常见问题

### Elasticsearch 启动失败

```bash
# 错误：max virtual memory areas vm.max_map_count [65530] is too low
sudo sysctl -w vm.max_map_count=262144
```

### GitLab 启动慢

GitLab 首次启动需要 5-10 分钟，这是正常现象。可以通过以下命令查看进度：

```bash
docker logs -f gitlab
```

### 端口冲突

如果端口被占用，修改 `docker-compose.yml` 中的端口映射：

```yaml
ports:
  - "新端口:容器端口"
```

### 清理数据

```bash
# 停止并删除所有容器
docker-compose down

# 删除所有数据卷（⚠️ 会丢失所有数据）
docker-compose down -v
```

## 服务依赖关系

```
                    ┌─────────────┐
                    │   GitLab    │
                    └─────────────┘
                           │
    ┌──────────────────────┼──────────────────────┐
    │                      │                      │
    ▼                      ▼                      ▼
┌────────┐          ┌───────────┐          ┌──────────┐
│ Registry│          │ SonarQube │          │ Jenkins  │
└────────┘          └───────────┘          └──────────┘
                           │
                           ▼
                    ┌─────────────┐
                    │ PostgreSQL  │
                    └─────────────┘

┌──────────────────────────────────────────────────────┐
│                    应用层                             │
│  ┌─────────┐  ┌───────┐  ┌──────────┐  ┌──────────┐ │
│  │ Go App  │  │ Redis │  │ RabbitMQ │  │   Jaeger │ │
│  └─────────┘  └───────┘  └──────────┘  └──────────┘ │
└──────────────────────────────────────────────────────┘
         │              │              │
         ▼              ▼              ▼
┌─────────────┐  ┌───────────┐  ┌────────────┐
│    MySQL    │  │Elasticsearch│ │ ClickHouse │
└─────────────┘  └───────────┘  └────────────┘
                       │
         ┌─────────────┼─────────────┐
         ▼             ▼             ▼
    ┌────────┐    ┌────────┐    ┌─────────┐
    │ Kibana │    │Logstash│    │Filebeat │
    └────────┘    └────────┘    └─────────┘

┌──────────────────────────────────────────────────────┐
│                    监控层                             │
│  ┌────────────┐  ┌─────────────┐  ┌───────────────┐ │
│  │ Prometheus │  │Node Exporter│  │    Grafana    │ │
│  └────────────┘  └─────────────┘  └───────────────┘ │
└──────────────────────────────────────────────────────┘
```

## 生产环境注意事项

1. **修改所有默认密码**
2. **启用 TLS/SSL**
3. **配置防火墙规则**
4. **设置数据备份策略**
5. **配置资源限制（CPU/内存）**
6. **启用日志轮转**
7. **配置健康检查**

## 联系与支持

如有问题，请提交 Issue 或联系项目维护者。
