package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/money"
	goredis "github.com/redis/go-redis/v9"
)

type SpendingTracker interface {
	// Add increments the monthly total by the given amount (in base currency).
	// Returns the new total. decimalPlaces is the base currency's decimal places,
	// used to scale to integer minor units so Redis INCRBY stays exact.
	Add(ctx context.Context, userID, baseCurrency, month string, amount decimal.Decimal, decimalPlaces int32) (decimal.Decimal, error)
	// Get returns the current monthly total, or zero if not tracked yet.
	Get(ctx context.Context, userID, baseCurrency, month string, decimalPlaces int32) (decimal.Decimal, bool, error)
	// Set initializes the monthly total (used for seeding from SQL).
	Set(ctx context.Context, userID, baseCurrency, month string, total decimal.Decimal, decimalPlaces int32, ttl time.Duration) error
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

// spendingKey namespaces on "v2" because the key now holds an integer minor-units
// string, not the old IncrByFloat float string — IncrBy would error against a
// legacy key, so old keys are abandoned under the old prefix and TTL out.
func spendingKey(userID, baseCurrency, month string) string {
	return fmt.Sprintf("raydar:spend:v2:%s:%s:%s", userID, baseCurrency, month)
}

func (t *RedisSpendingTracker) Add(ctx context.Context, userID, baseCurrency, month string, amount decimal.Decimal, decimalPlaces int32) (decimal.Decimal, error) {
	key := spendingKey(userID, baseCurrency, month)

	newMinor, err := t.rdb.IncrBy(ctx, key, money.ToMinor(amount, decimalPlaces)).Result()
	if err != nil {
		return decimal.Decimal{}, fmt.Errorf("redis INCRBY: %w", err)
	}

	// Always refresh the TTL — idempotent, eliminates a TTL read per transaction.
	t.rdb.Expire(ctx, key, 45*24*time.Hour)

	return money.FromMinor(newMinor, decimalPlaces), nil
}

func (t *RedisSpendingTracker) Get(ctx context.Context, userID, baseCurrency, month string, decimalPlaces int32) (decimal.Decimal, bool, error) {
	val, err := t.rdb.Get(ctx, spendingKey(userID, baseCurrency, month)).Result()
	if err == goredis.Nil {
		return decimal.Zero, false, nil
	}
	if err != nil {
		return decimal.Decimal{}, false, fmt.Errorf("redis GET spending: %w", err)
	}

	minor, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return decimal.Decimal{}, false, fmt.Errorf("parsing spending total: %w", err)
	}
	return money.FromMinor(minor, decimalPlaces), true, nil
}

func (t *RedisSpendingTracker) Set(ctx context.Context, userID, baseCurrency, month string, total decimal.Decimal, decimalPlaces int32, ttl time.Duration) error {
	key := spendingKey(userID, baseCurrency, month)
	return t.rdb.Set(ctx, key, strconv.FormatInt(money.ToMinor(total, decimalPlaces), 10), ttl).Err()
}

func (t *RedisSpendingTracker) Delete(ctx context.Context, userID, baseCurrency, month string) error {
	return t.rdb.Del(ctx, spendingKey(userID, baseCurrency, month)).Err()
}
