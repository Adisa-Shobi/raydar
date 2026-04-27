package ingestion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const (
	redisKey       = "raydar:email_ingestion:jobs"
	inflightTTL    = 60 * time.Second
	inflightPrefix = "raydar:ingestion:inflight:"
)

// Queue abstracts job enqueueing and dequeueing for the ingestion pipeline.
type Queue interface {
	Enqueue(ctx context.Context, job Job) error
	Dequeue(ctx context.Context, timeout time.Duration) (*Job, error)
}

// RedisQueue implements Queue using a Redis LIST (LPUSH / BRPOP).
type RedisQueue struct {
	rdb *goredis.Client
}

func NewRedisQueue(rdb *goredis.Client) *RedisQueue {
	return &RedisQueue{rdb: rdb}
}

func inflightKey(job Job) string {
	return inflightPrefix + job.ProviderName + ":" + job.EmailAddress
}

func (q *RedisQueue) Enqueue(ctx context.Context, job Job) error {
	res, err := q.rdb.SetArgs(ctx, inflightKey(job), "1", goredis.SetArgs{
		Mode: "nx",
		TTL:  inflightTTL,
	}).Result()
	if err != nil && !errors.Is(err, goredis.Nil) {
		return fmt.Errorf("checking inflight key: %w", err)
	}
	if res != "OK" {
		return nil // already queued, coalesce
	}
	data, err := json.Marshal(job)
	if err != nil {
		_ = q.rdb.Del(ctx, inflightKey(job)).Err()
		return fmt.Errorf("marshalling job: %w", err)
	}
	if err := q.rdb.LPush(ctx, redisKey, data).Err(); err != nil {
		_ = q.rdb.Del(ctx, inflightKey(job)).Err()
		return fmt.Errorf("enqueueing job: %w", err)
	}
	return nil
}

func (q *RedisQueue) Dequeue(ctx context.Context, timeout time.Duration) (*Job, error) {
	result, err := q.rdb.BRPop(ctx, timeout, redisKey).Result()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, nil // timeout, no job available
		}
		return nil, fmt.Errorf("dequeuing job: %w", err)
	}

	// BRPop returns [key, value].
	if len(result) < 2 {
		return nil, nil
	}

	var job Job
	if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
		return nil, fmt.Errorf("unmarshalling job: %w", err)
	}
	_ = q.rdb.Del(ctx, inflightKey(job)).Err()
	return &job, nil
}
