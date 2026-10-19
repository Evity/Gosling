package redis

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"GList/internal/infrastructure/database"
)

// DistributedLock 分布式锁
type DistributedLock struct {
	client *database.RedisClient
	key    string
	value  string
	ttl    time.Duration
}

// LockOptions 锁选项
type LockOptions struct {
	TTL        time.Duration
	RetryTimes int
	RetryDelay time.Duration
}

// DefaultLockOptions 默认锁选项
func DefaultLockOptions() LockOptions {
	return LockOptions{
		TTL:        30 * time.Second,
		RetryTimes: 3,
		RetryDelay: 100 * time.Millisecond,
	}
}

// NewDistributedLock 创建分布式锁
func NewDistributedLock(client *database.RedisClient, key string, opts ...LockOptions) *DistributedLock {
	opt := DefaultLockOptions()
	if len(opts) > 0 {
		opt = opts[0]
	}

	// 生成随机值作为锁标识
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	value := base64.StdEncoding.EncodeToString(b)

	return &DistributedLock{
		client: client,
		key:    "lock:" + key,
		value:  value,
		ttl:    opt.TTL,
	}
}

// Lock 获取锁
func (l *DistributedLock) Lock(ctx context.Context) error {
	ok, err := l.client.SetNX(ctx, l.key, l.value, l.ttl)
	if err != nil {
		return fmt.Errorf("acquire lock: %w", err)
	}
	if !ok {
		return fmt.Errorf("lock is held by another process")
	}
	return nil
}

// LockWithRetry 带重试的获取锁
func (l *DistributedLock) LockWithRetry(ctx context.Context, opts LockOptions) error {
	for i := 0; i < opts.RetryTimes; i++ {
		ok, err := l.client.SetNX(ctx, l.key, l.value, l.ttl)
		if err != nil {
			return fmt.Errorf("acquire lock: %w", err)
		}
		if ok {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(opts.RetryDelay):
		}
	}
	return fmt.Errorf("failed to acquire lock after %d retries", opts.RetryTimes)
}

// Unlock 释放锁
func (l *DistributedLock) Unlock(ctx context.Context) error {
	// 使用 Lua 脚本确保只删除自己的锁
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`

	result, err := l.client.Client().Eval(ctx, script, []string{l.key}, l.value).Int()
	if err != nil {
		return fmt.Errorf("release lock: %w", err)
	}
	if result == 0 {
		return fmt.Errorf("lock not held or already expired")
	}
	return nil
}

// Extend 延长锁的 TTL
func (l *DistributedLock) Extend(ctx context.Context, ttl time.Duration) error {
	// 使用 Lua 脚本确保只延长自己的锁
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("pexpire", KEYS[1], ARGV[2])
		else
			return 0
		end
	`

	result, err := l.client.Client().Eval(ctx, script, []string{l.key}, l.value, ttl.Milliseconds()).Int()
	if err != nil {
		return fmt.Errorf("extend lock: %w", err)
	}
	if result == 0 {
		return fmt.Errorf("lock not held or already expired")
	}
	l.ttl = ttl
	return nil
}

// WithLock 在锁保护下执行函数
func WithLock(ctx context.Context, client *database.RedisClient, key string, fn func() error, opts ...LockOptions) error {
	opt := DefaultLockOptions()
	if len(opts) > 0 {
		opt = opts[0]
	}

	lock := NewDistributedLock(client, key, opt)

	if err := lock.LockWithRetry(ctx, opt); err != nil {
		return err
	}
	defer func() {
		_ = lock.Unlock(ctx) //nolint:errcheck // best-effort release
	}()

	return fn()
}
