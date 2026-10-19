package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"GList/internal/domain/repo"
	"GList/internal/infrastructure/database"
)

// RedisCache Redis 缓存实现
type RedisCache struct {
	client *database.RedisClient
}

// NewRedisCache 创建 Redis 缓存
func NewRedisCache(client *database.RedisClient) repo.Cache {
	return &RedisCache{client: client}
}

// Get 获取缓存值
func (c *RedisCache) Get(ctx context.Context, key string) (interface{}, error) {
	val, err := c.client.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	return val, nil
}

// Set 设置缓存值
func (c *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return c.client.Set(ctx, key, value, ttl)
}

// Delete 删除缓存
func (c *RedisCache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key)
}

// Exists 检查缓存是否存在
func (c *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	count, err := c.client.Exists(ctx, key)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// SetNX 仅当 key 不存在时设置
func (c *RedisCache) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	return c.client.SetNX(ctx, key, value, ttl)
}

// Incr 自增
func (c *RedisCache) Incr(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, key)
}

// Decr 自减
func (c *RedisCache) Decr(ctx context.Context, key string) (int64, error) {
	return c.client.Decr(ctx, key)
}

// Expire 设置过期时间
func (c *RedisCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	_, err := c.client.Expire(ctx, key, ttl)
	return err
}

// TTL 获取剩余过期时间
func (c *RedisCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.client.TTL(ctx, key)
}

// GetJSON 获取 JSON 缓存并反序列化
func (c *RedisCache) GetJSON(ctx context.Context, key string, dest interface{}) error {
	val, err := c.client.Get(ctx, key)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(val), dest)
}

// SetJSON 序列化并设置 JSON 缓存
func (c *RedisCache) SetJSON(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal value: %w", err)
	}
	return c.client.Set(ctx, key, data, ttl)
}

// GetOrSet 获取缓存，如果不存在则执行 fn 并设置
func (c *RedisCache) GetOrSet(ctx context.Context, key string, ttl time.Duration, fn func() (interface{}, error)) (interface{}, error) {
	// 尝试获取
	val, err := c.Get(ctx, key)
	if err == nil && val != nil {
		return val, nil
	}

	// 执行函数获取值
	result, err := fn()
	if err != nil {
		return nil, err
	}

	// 设置缓存
	if err := c.Set(ctx, key, result, ttl); err != nil {
		log.Printf("[redis-cache] set %s: %v", key, err)
	}

	return result, nil
}

// GetOrSetJSON 获取 JSON 缓存，如果不存在则执行 fn 并设置
func (c *RedisCache) GetOrSetJSON(ctx context.Context, key string, dest interface{}, ttl time.Duration, fn func() (interface{}, error)) error {
	// 尝试获取
	err := c.GetJSON(ctx, key, dest)
	if err == nil {
		return nil
	}

	// 执行函数获取值
	result, err := fn()
	if err != nil {
		return err
	}

	// 设置缓存
	if err = c.SetJSON(ctx, key, result, ttl); err != nil {
		log.Printf("[redis-cache] set json %s: %v", key, err)
	}

	// 将结果反序列化到 dest
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("marshal result: %w", err)
	}
	return json.Unmarshal(data, dest)
}

// DeletePattern 删除匹配模式的所有键
func (c *RedisCache) DeletePattern(ctx context.Context, pattern string) error {
	iter := c.client.Client().Scan(ctx, 0, pattern, 100).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		return err
	}
	if len(keys) > 0 {
		return c.client.Del(ctx, keys...)
	}
	return nil
}
