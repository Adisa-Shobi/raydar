package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type SpendingTracker interface {
	// Add increments the monthly total by the given amount (in base currency).
	// Returns the new total.
	Add(ctx context.Context, userID, baseCurrency, month string, amount float64) (float64, error)
	// Get returns the current monthly total, or 0 if not tracked yet.
	Get(ctx context.Context, userID, baseCurrency, month string) (float64, bool, error)
	// Set initializes the monthly total (used for seeding from SQL).
	Set(ctx context.Context, userID, baseCurrency, month string, total float64, ttl time.Duration) error
	// Delete removes the cached monthly total so the next check re-seeds from SQL.
	Delete(ctx context.Context, userID, baseCurrency, month string) error
}

var _ SpendingTracker = (*RedisSpendingTracker)(nil)

type RedisSpendingTracker struct {
	rdb *goredis.Client
}

func NewRedisSpendingTracker(rdb *goredis.Client) *RedisSpendingTracker {
	return &RedisSpendingTracker{rdb: rdb}
}

func spendingKey(userID, baseCurrency, month string) string {
	return fmt.Sprintf("raydar:monthly_spend:%s:%s:%s", userID, baseCurrency, month)
}

func (t *RedisSpendingTracker) Add(ctx context.Context, userID, baseCurrency, month string, amount float64) (float64, error) {
	key := spendingKey(userID, baseCurrency, month)

	newTotal, err := t.rdb.IncrByFloat(ctx, key, amount).Result()
	if err != nil {
		return 0, fmt.Errorf("redis INCRBYFLOAT: %w", err)
	}

	// Ensure TTL is set (idempotent — only sets if no TTL exists).
	ttl, err := t.rdb.TTL(ctx, key).Result()
	if err == nil && ttl == -1 {
		// No expiry set — set to end of next month + 1 day as safety margin.
		t.rdb.Expire(ctx, key, 45*24*time.Hour)
	}

	return newTotal, nil
}

func (t *RedisSpendingTracker) Get(ctx context.Context, userID, baseCurrency, month string) (float64, bool, error) {
	val, err := t.rdb.Get(ctx, spendingKey(userID, baseCurrency, month)).Result()
	if err == goredis.Nil {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("redis GET spending: %w", err)
	}

	total, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return 0, false, fmt.Errorf("parsing spending total: %w", err)
	}
	return total, true, nil
}

func (t *RedisSpendingTracker) Set(ctx context.Context, userID, baseCurrency, month string, total float64, ttl time.Duration) error {
	key := spendingKey(userID, baseCurrency, month)
	return t.rdb.Set(ctx, key, strconv.FormatFloat(total, 'f', -1, 64), ttl).Err()
}

func (t *RedisSpendingTracker) Delete(ctx context.Context, userID, baseCurrency, month string) error {
	return t.rdb.Del(ctx, spendingKey(userID, baseCurrency, month)).Err()
}
