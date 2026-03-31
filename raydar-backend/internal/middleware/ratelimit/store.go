package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

type Result struct {
	Allowed    bool
	Count      int64
	Limit      int64
	RetryAfter time.Duration
}

func (r Result) Remaining() int64 {
	rem := r.Limit - r.Count
	if rem < 0 {
		return 0
	}
	return rem
}

type Store interface {
	Allow(ctx context.Context, key string, limit int64, window time.Duration) (Result, error)
}

type RedisStore struct {
	client *goredis.Client
}

func NewRedisStore(client *goredis.Client) *RedisStore {
	return &RedisStore{client: client}
}

func (s *RedisStore) Allow(ctx context.Context, key string, limit int64, window time.Duration) (Result, error) {
	nowMs := time.Now().UnixMilli()
	windowMs := window.Milliseconds()
	ttlMs := windowMs + 1000
	member := fmt.Sprintf("%d:%s", nowMs, uuid.New().String())

	res, err := s.client.Eval(ctx, slidingWindowScript, []string{key},
		windowMs, limit, nowMs, member, ttlMs,
	).Int64Slice()
	if err != nil {
		return Result{}, fmt.Errorf("redis eval: %w", err)
	}

	result := Result{
		Allowed: res[0] == 1,
		Count:   res[1],
		Limit:   limit,
	}

	if res[2] > 0 {
		result.RetryAfter = time.Duration(res[2]) * time.Millisecond
	}

	return result, nil
}
