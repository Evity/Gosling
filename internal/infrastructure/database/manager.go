package database

import (
	"context"
	"fmt"
	"sync"

	"GList/internal/infrastructure/config"
)

// Manager 数据库管理器，统一管理所有数据库连接
type Manager struct {
	mysql       *MySQLClient
	redis       *RedisClient
	clickhouse  *ClickHouseClient
	es          *ElasticsearchClient
	cfg         *config.Config
	mu          sync.RWMutex
	initialized bool
}

// NewManager 创建数据库管理器
func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		cfg: cfg,
	}
}

// Initialize 初始化所有数据库连接
func (m *Manager) Initialize(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.initialized {
		return nil
	}

	var errs []error

	// 初始化 MySQL
	if m.cfg.MySQL.Host != "" {
		mysql, err := NewMySQLClient(m.cfg.MySQL)
		if err != nil {
			errs = append(errs, fmt.Errorf("mysql: %w", err))
		} else {
			m.mysql = mysql
		}
	}

	// 初始化 Redis
	if m.cfg.Redis.Host != "" {
		redis, err := NewRedisClient(m.cfg.Redis)
		if err != nil {
			errs = append(errs, fmt.Errorf("redis: %w", err))
		} else {
			m.redis = redis
		}
	}

	// 初始化 ClickHouse
	if m.cfg.ClickHouse.Host != "" {
		clickhouse, err := NewClickHouseClient(m.cfg.ClickHouse)
		if err != nil {
			errs = append(errs, fmt.Errorf("clickhouse: %w", err))
		} else {
			m.clickhouse = clickhouse
		}
	}

	// 初始化 Elasticsearch
	if len(m.cfg.Elasticsearch.Hosts) > 0 {
		es, err := NewElasticsearchClient(m.cfg.Elasticsearch)
		if err != nil {
			errs = append(errs, fmt.Errorf("elasticsearch: %w", err))
		} else {
			m.es = es
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("database initialization errors: %v", errs)
	}

	m.initialized = true
	return nil
}

// InitializeRequired 初始化必需的数据库连接（失败则返回错误）
func (m *Manager) InitializeRequired(ctx context.Context, required ...string) error {
	if err := m.Initialize(ctx); err != nil {
		return err
	}

	for _, db := range required {
		switch db {
		case "mysql":
			if m.mysql == nil {
				return fmt.Errorf("mysql is required but not initialized")
			}
		case "redis":
			if m.redis == nil {
				return fmt.Errorf("redis is required but not initialized")
			}
		case "clickhouse":
			if m.clickhouse == nil {
				return fmt.Errorf("clickhouse is required but not initialized")
			}
		case "elasticsearch", "es":
			if m.es == nil {
				return fmt.Errorf("elasticsearch is required but not initialized")
			}
		}
	}

	return nil
}

// MySQL 返回 MySQL 客户端
func (m *Manager) MySQL() *MySQLClient {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.mysql
}

// Redis 返回 Redis 客户端
func (m *Manager) Redis() *RedisClient {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.redis
}

// ClickHouse 返回 ClickHouse 客户端
func (m *Manager) ClickHouse() *ClickHouseClient {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.clickhouse
}

// Elasticsearch 返回 Elasticsearch 客户端
func (m *Manager) Elasticsearch() *ElasticsearchClient {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.es
}

// Close 关闭所有数据库连接
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var errs []error

	if m.mysql != nil {
		if err := m.mysql.Close(); err != nil {
			errs = append(errs, fmt.Errorf("mysql close: %w", err))
		}
		m.mysql = nil
	}

	if m.redis != nil {
		if err := m.redis.Close(); err != nil {
			errs = append(errs, fmt.Errorf("redis close: %w", err))
		}
		m.redis = nil
	}

	if m.clickhouse != nil {
		if err := m.clickhouse.Close(); err != nil {
			errs = append(errs, fmt.Errorf("clickhouse close: %w", err))
		}
		m.clickhouse = nil
	}

	// Elasticsearch 客户端不需要显式关闭

	m.initialized = false

	if len(errs) > 0 {
		return fmt.Errorf("close errors: %v", errs)
	}
	return nil
}

// HealthCheck 健康检查所有数据库
func (m *Manager) HealthCheck(ctx context.Context) map[string]error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	results := make(map[string]error)

	if m.mysql != nil {
		results["mysql"] = m.mysql.HealthCheck(ctx)
	}

	if m.redis != nil {
		results["redis"] = m.redis.HealthCheck(ctx)
	}

	if m.clickhouse != nil {
		results["clickhouse"] = m.clickhouse.HealthCheck(ctx)
	}

	if m.es != nil {
		results["elasticsearch"] = m.es.HealthCheck(ctx)
	}

	return results
}

// IsHealthy 检查所有数据库是否健康
func (m *Manager) IsHealthy(ctx context.Context) bool {
	results := m.HealthCheck(ctx)
	for _, err := range results {
		if err != nil {
			return false
		}
	}
	return true
}
