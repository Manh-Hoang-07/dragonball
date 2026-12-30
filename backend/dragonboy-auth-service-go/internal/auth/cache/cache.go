// Package cache là bộ nhớ cache Redis khớp hành vi CacheModule (cache-manager + KeyvRedis)
// trong bản TS. Key được prefix bằng namespace (NAME_SPACE_CACHE_KEY) như Keyv namespace.
package cache

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrNoRedis — REDIS_URL trống: app chạy không cache (OTP/LOCK/blacklist sẽ lỗi rõ ràng).
var ErrNoRedis = errors.New("redis not configured (REDIS_URL empty)")

type Cache struct {
	rdb *redis.Client
	ns  string
}

func New(url, namespace string) (*Cache, error) {
	if url == "" {
		return nil, ErrNoRedis
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	return &Cache{rdb: redis.NewClient(opts), ns: namespace}, nil
}

func (c *Cache) key(k string) string {
	if c == nil || c.ns == "" {
		return k
	}
	return c.ns + ":" + k
}

// Set lưu string với TTL (khớp cacheManager.set(key, val, ttlMs) TS).
func (c *Cache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	if c == nil || c.rdb == nil {
		return ErrNoRedis
	}
	return c.rdb.Set(ctx, c.key(key), value, ttl).Err()
}

// SetInt dùng cho LOGIN_FAIL counter (TS: cacheManager.get<number>).
func (c *Cache) SetInt(ctx context.Context, key string, value int, ttl time.Duration) error {
	return c.Set(ctx, key, strconv.Itoa(value), ttl)
}

// Get trả "" khi không có key (TS: cacheManager.get trả undefined -> coi như falsy).
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	if c == nil || c.rdb == nil {
		return "", ErrNoRedis
	}
	v, err := c.rdb.Get(ctx, c.key(key)).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return v, err
}

// GetInt — cacheManager.get<number>(key) || 0.
func (c *Cache) GetInt(ctx context.Context, key string) (int, error) {
	v, err := c.Get(ctx, key)
	if err != nil {
		return 0, err
	}
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, nil
	}
	return n, nil
}

func (c *Cache) Del(ctx context.Context, key string) error {
	if c == nil || c.rdb == nil {
		return ErrNoRedis
	}
	return c.rdb.Del(ctx, c.key(key)).Err()
}

// SetNXTTL — refresh Lua script (TS): SET key 1 EX ttl chỉ khi chưa tồn tại.
// Trả false khi key đã tồn tại (token reused/revoked) hoặc ttl <= 0.
func (c *Cache) SetNXTTL(ctx context.Context, key string, ttl int64) (bool, error) {
	if c == nil || c.rdb == nil {
		return false, ErrNoRedis
	}
	if ttl <= 0 {
		return false, nil
	}
	ok, err := c.rdb.SetNX(ctx, c.key(key), "1", time.Duration(ttl)*time.Second).Result()
	return ok, err
}

// Ping kiểm tra kết nối.
func (c *Cache) Ping(ctx context.Context) error {
	if c == nil || c.rdb == nil {
		return ErrNoRedis
	}
	return c.rdb.Ping(ctx).Err()
}

func (c *Cache) Close() error {
	if c == nil || c.rdb == nil {
		return nil
	}
	return c.rdb.Close()
}
