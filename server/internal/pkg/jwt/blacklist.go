package jwt

import (
	"context"
	"strings"
	"sync"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/os/gcache"
)

const blacklistKeyPrefix = "clavis:jwt:blacklist:"

// Blacklist 是 jti 黑名单存储抽象；ttl 为剩余有效期。
// Consume 必须原子地检查并占用 jti：不存在则写入并返回 true，已存在返回 false。
type Blacklist interface {
	Set(ctx context.Context, jti string, ttl time.Duration) error
	Has(ctx context.Context, jti string) (bool, error)
	Consume(ctx context.Context, jti string, ttl time.Duration) (bool, error)
}

type memoryBlacklist struct {
	mu    sync.Mutex
	cache *gcache.Cache
}

// NewMemoryBlacklist 返回基于本地 gcache 的黑名单（进程内，重启清空）。
func NewMemoryBlacklist() Blacklist {
	return &memoryBlacklist{cache: gcache.New()}
}

func (b *memoryBlacklist) Set(ctx context.Context, jti string, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cache.Set(ctx, blacklistKeyPrefix+jti, 1, ttl)
}

func (b *memoryBlacklist) Has(ctx context.Context, jti string) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	v, err := b.cache.Get(ctx, blacklistKeyPrefix+jti)
	if err != nil {
		return false, err
	}
	if v == nil {
		return false, nil
	}
	return !v.IsNil(), nil
}

func (b *memoryBlacklist) Consume(ctx context.Context, jti string, ttl time.Duration) (bool, error) {
	if ttl <= 0 {
		return false, nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	key := blacklistKeyPrefix + jti
	v, err := b.cache.Get(ctx, key)
	if err != nil {
		return false, err
	}
	if v != nil && !v.IsNil() {
		return false, nil
	}
	if err := b.cache.Set(ctx, key, 1, ttl); err != nil {
		return false, err
	}
	return true, nil
}

// NewBlacklist 按配置选择黑名单实现：redisAddress 为空用本地 gcache，否则用 Redis。
func NewBlacklist(redisAddress string) (Blacklist, error) {
	addr := strings.TrimSpace(redisAddress)
	if addr == "" {
		return NewMemoryBlacklist(), nil
	}
	client, err := gredis.New(&gredis.Config{Address: addr})
	if err != nil {
		return nil, err
	}
	return &redisBlacklist{client: &gredisClient{client: client}}, nil
}

// redisClient 抽象仅用到的三个 Redis 命令，便于测试注入假客户端。
type redisClient interface {
	SetEX(ctx context.Context, key string, value any, ttlInSeconds int64) error
	Exists(ctx context.Context, keys ...string) (int64, error)
	SetNXEX(ctx context.Context, key string, value any, ttlInSeconds int64) (bool, error)
}

// gredisClient 把 GoFrame Redis 适配到 redisClient。
type gredisClient struct {
	client *gredis.Redis
}

func (c *gredisClient) SetEX(ctx context.Context, key string, value any, ttlInSeconds int64) error {
	return c.client.SetEX(ctx, key, value, ttlInSeconds)
}

func (c *gredisClient) Exists(ctx context.Context, keys ...string) (int64, error) {
	return c.client.Exists(ctx, keys...)
}

func (c *gredisClient) SetNXEX(ctx context.Context, key string, value any, ttlInSeconds int64) (bool, error) {
	ttl := ttlInSeconds
	v, err := c.client.Set(ctx, key, value, gredis.SetOption{TTLOption: gredis.TTLOption{EX: &ttl}, NX: true})
	if err != nil {
		return false, err
	}
	if v == nil || v.IsNil() || v.IsEmpty() {
		return false, nil
	}
	return true, nil
}

type redisBlacklist struct {
	client redisClient
}

func (b *redisBlacklist) Set(ctx context.Context, jti string, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}
	return b.client.SetEX(ctx, blacklistKeyPrefix+jti, "1", blacklistTTLSeconds(ttl))
}

func (b *redisBlacklist) Has(ctx context.Context, jti string) (bool, error) {
	n, err := b.client.Exists(ctx, blacklistKeyPrefix+jti)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (b *redisBlacklist) Consume(ctx context.Context, jti string, ttl time.Duration) (bool, error) {
	if ttl <= 0 {
		return false, nil
	}
	return b.client.SetNXEX(ctx, blacklistKeyPrefix+jti, "1", blacklistTTLSeconds(ttl))
}

// blacklistTTLSeconds 按秒向上取整且至少 1 秒，避免不足 1 秒的剩余有效期被截断为 0 导致 Redis 命令失败。
func blacklistTTLSeconds(ttl time.Duration) int64 {
	seconds := int64(ttl / time.Second)
	if ttl%time.Second != 0 {
		seconds++
	}
	if seconds < 1 {
		seconds = 1
	}
	return seconds
}
