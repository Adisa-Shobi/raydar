package service

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type AlertDedup interface {
	AlreadySent(ctx context.Context, key string) bool
	MarkSent(ctx context.Context, key string, ttl time.Duration) error
}

var _ AlertDedup = (*RedisAlertDedup)(nil)

type RedisAlertDedup struct {
	rdb *goredis.Client
}

func NewRedisAlertDedup(rdb *goredis.Client) *RedisAlertDedup {
	return &RedisAlertDedup{rdb: rdb}
}

func (d *RedisAlertDedup) AlreadySent(ctx context.Context, key string) bool {
	val, err := d.rdb.Exists(ctx, key).Result()
	if err != nil {
		return false
	}
	return val > 0
}

func (d *RedisAlertDedup) MarkSent(ctx context.Context, key string, ttl time.Duration) error {
	return d.rdb.Set(ctx, key, "1", ttl).Err()
}
