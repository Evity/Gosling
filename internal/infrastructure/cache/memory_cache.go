package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"GList/internal/domain/repo"
)

// MemoryCache 内存缓存实现
type MemoryCache struct {
	data map[string]*cacheItem
	mu   sync.RWMutex
}

type cacheItem struct {
	value     interface{}
	expiresAt time.Time
}

// NewMemoryCache 创建内存缓存
func NewMemoryCache() repo.Cache {
	cache := &MemoryCache{
		data: make(map[string]*cacheItem),
	}
	// 启动清理协程
	go cache.cleanup()
	return cache
}

func (c *MemoryCache) Get(ctx context.Context, key string) (interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, ok := c.data[key]
	if !ok {
		return nil, fmt.Errorf("key not found: %s", key)
	}

	if time.Now().After(item.expiresAt) {
		return nil, fmt.Errorf("key expired: %s", key)
	}

	return item.value, nil
}

func (c *MemoryCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = &cacheItem{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
	return nil
}

func (c *MemoryCache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.data, key)
	return nil
}

func (c *MemoryCache) Exists(ctx context.Context, key string) (bool, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, ok := c.data[key]
	if !ok {
		return false, nil
	}

	if time.Now().After(item.expiresAt) {
		return false, nil
	}

	return true, nil
}

func (c *MemoryCache) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if item, ok := c.data[key]; ok && time.Now().Before(item.expiresAt) {
		return false, nil
	}

	c.data[key] = &cacheItem{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
	return true, nil
}

func (c *MemoryCache) Incr(ctx context.Context, key string) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, ok := c.data[key]
	if !ok || time.Now().After(item.expiresAt) {
		c.data[key] = &cacheItem{
			value:     int64(1),
			expiresAt: time.Now().Add(24 * time.Hour),
		}
		return 1, nil
	}

	val, ok := item.value.(int64)
	if !ok {
		return 0, fmt.Errorf("value is not int64")
	}

	item.value = val + 1
	return val + 1, nil
}

func (c *MemoryCache) Decr(ctx context.Context, key string) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, ok := c.data[key]
	if !ok || time.Now().After(item.expiresAt) {
		c.data[key] = &cacheItem{
			value:     int64(-1),
			expiresAt: time.Now().Add(24 * time.Hour),
		}
		return -1, nil
	}

	val, ok := item.value.(int64)
	if !ok {
		return 0, fmt.Errorf("value is not int64")
	}

	item.value = val - 1
	return val - 1, nil
}

func (c *MemoryCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, ok := c.data[key]
	if !ok {
		return fmt.Errorf("key not found: %s", key)
	}

	item.expiresAt = time.Now().Add(ttl)
	return nil
}

func (c *MemoryCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, ok := c.data[key]
	if !ok {
		return -1, fmt.Errorf("key not found: %s", key)
	}

	ttl := time.Until(item.expiresAt)
	if ttl < 0 {
		return -1, nil
	}

	return ttl, nil
}

// cleanup 定期清理过期数据
func (c *MemoryCache) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, item := range c.data {
			if now.After(item.expiresAt) {
				delete(c.data, key)
			}
		}
		c.mu.Unlock()
	}
}

// GetJSON 获取 JSON 值并反序列化
func (c *MemoryCache) GetJSON(ctx context.Context, key string, dest interface{}) error {
	val, err := c.Get(ctx, key)
	if err != nil {
		return err
	}

	data, ok := val.([]byte)
	if !ok {
		b, err := json.Marshal(val)
		if err != nil {
			return fmt.Errorf("marshal cache value: %w", err)
		}
		data = b
	}

	return json.Unmarshal(data, dest)
}

// SetJSON 序列化并存储 JSON 值
func (c *MemoryCache) SetJSON(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.Set(ctx, key, data, ttl)
}
