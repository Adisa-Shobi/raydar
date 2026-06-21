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

// MultiSpec describes one rate-limit check within a combined multi-key call.
type MultiSpec struct {
	Key    string
	Limit  int64
	Window time.Duration
}

// MultiStore extends Store with an atomic multi-key sliding-window check.
// RedisStore implements it; MemoryStore does not (BuildCombined falls back to
// sequential Allow calls for in-memory test stores).
type MultiStore interface {
	Store
	AllowMulti(ctx context.Context, specs []MultiSpec, member string) (Result, error)
}

type RedisStore struct {
	client *goredis.Client
}

func NewRedisStore(client *goredis.Client) *RedisStore {
	return &RedisStore{client: client}
}

// AllowMulti checks all specs atomically in one EVAL call using
// multiSlidingWindowScript. The same member string is written to every key so
// a single request counts exactly once per bucket.
func (s *RedisStore) AllowMulti(ctx context.Context, specs []MultiSpec, member string) (Result, error) {
	nowMs := time.Now().UnixMilli()

	keys := make([]string, len(specs))
	argv := make([]any, 0, 3+len(specs)*3)
	argv = append(argv, int64(len(specs)), nowMs, member)
	for i, spec := range specs {
		keys[i] = spec.Key
		windowMs := spec.Window.Milliseconds()
		argv = append(argv, spec.Limit, windowMs, windowMs+1000)
	}

	res, err := s.client.Eval(ctx, multiSlidingWindowScript, keys, argv...).Int64Slice()
	if err != nil {
		return Result{}, fmt.Errorf("redis eval: %w", err)
	}
	if len(res) < 4 {
		return Result{}, fmt.Errorf("redis eval: unexpected result length %d", len(res))
	}

	result := Result{
		Allowed: res[0] == 1,
		Count:   res[1],
		Limit:   res[3],
	}
	if res[2] > 0 {
		result.RetryAfter = time.Duration(res[2]) * time.Millisecond
	}
	return result, nil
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
