package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/shobi/raydar-backend/internal/domain"
)

// Compile-time interface check.
var _ RateCache = (*RedisRateCache)(nil)

type RedisRateCache struct {
	rdb *redis.Client
}

func NewRedisRateCache(rdb *redis.Client) *RedisRateCache {
	return &RedisRateCache{rdb: rdb}
}

func rateCacheKey(from, to string) string {
	return fmt.Sprintf("rate:%s:%s", from, to)
}

// Get returns the cached rate or (nil, nil) on a cache miss.
func (c *RedisRateCache) Get(ctx context.Context, from, to string) (*domain.ExchangeRate, error) {
	val, err := c.rdb.Get(ctx, rateCacheKey(from, to)).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("redis GET rate: %w", err)
	}

	var rate domain.ExchangeRate
	if err := json.Unmarshal([]byte(val), &rate); err != nil {
		return nil, fmt.Errorf("unmarshal cached rate: %w", err)
	}
	return &rate, nil
}

// SetBatch writes all rates to Redis in a single pipeline.
func (c *RedisRateCache) SetBatch(ctx context.Context, rates []domain.ExchangeRate, ttl time.Duration) error {
	pipe := c.rdb.Pipeline()

	for _, rate := range rates {
		data, err := json.Marshal(rate)
		if err != nil {
			return fmt.Errorf("marshal rate %s→%s: %w", rate.From, rate.To, err)
		}
		pipe.Set(ctx, rateCacheKey(rate.From, rate.To), data, ttl)
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("redis pipeline SET rates: %w", err)
	}
	return nil
}
