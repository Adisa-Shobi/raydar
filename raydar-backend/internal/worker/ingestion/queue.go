package ingestion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const redisKey = "raydar:email_ingestion:jobs"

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

func (q *RedisQueue) Enqueue(ctx context.Context, job Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshalling job: %w", err)
	}
	return q.rdb.LPush(ctx, redisKey, data).Err()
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
	return &job, nil
}
