package repo

import (
	"context"
	"time"
)

// Cache 缓存接口
type Cache interface {
	// Get 获取缓存值
	Get(ctx context.Context, key string) (interface{}, error)

	// Set 设置缓存值
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// Delete 删除缓存
	Delete(ctx context.Context, key string) error

	// Exists 检查缓存是否存在
	Exists(ctx context.Context, key string) (bool, error)

	// SetNX 仅当key不存在时设置（用于分布式锁）
	SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error)

	// Incr 自增
	Incr(ctx context.Context, key string) (int64, error)

	// Decr 自减
	Decr(ctx context.Context, key string) (int64, error)

	// Expire 设置过期时间
	Expire(ctx context.Context, key string, ttl time.Duration) error

	// TTL 获取剩余过期时间
	TTL(ctx context.Context, key string) (time.Duration, error)
}

// CachePrefix 缓存键前缀
const (
	CacheKeyGame         = "game:"
	CacheKeyUser         = "user:"
	CacheKeyGameList     = "game_list:"
	CacheKeySearchResult = "search:"
)

// BuildCacheKey 构建缓存键
func BuildCacheKey(prefix, key string) string {
	return prefix + key
}
