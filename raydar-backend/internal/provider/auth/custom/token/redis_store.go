package token

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Compile-time interface check.
var _ Store = (*redisStore)(nil)

type redisStore struct {
	rdb *redis.Client
}

func NewRedisStore(rdb *redis.Client) *redisStore {
	return &redisStore{rdb: rdb}
}

func (s *redisStore) SetRevoked(ctx context.Context, jti string, ttl time.Duration) error {
	key := "auth:jti:" + jti
	if err := s.rdb.Set(ctx, key, 1, ttl).Err(); err != nil {
		return fmt.Errorf("redis SET revoked jti: %w", err)
	}
	return nil
}

func (s *redisStore) IsRevoked(ctx context.Context, jti string) (bool, error) {
	key := "auth:jti:" + jti
	n, err := s.rdb.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("redis EXISTS revoked jti: %w", err)
	}
	return n > 0, nil
}

func (s *redisStore) RevokeAllForUser(ctx context.Context, userID string, ttl time.Duration) error {
	key := "auth:user_rev:" + userID
	ms := time.Now().UnixMilli()
	if err := s.rdb.Set(ctx, key, ms, ttl).Err(); err != nil {
		return fmt.Errorf("redis SET user revocation: %w", err)
	}
	return nil
}

func (s *redisStore) IsUserRevoked(ctx context.Context, userID string, issuedAt time.Time) (bool, error) {
	key := "auth:user_rev:" + userID
	val, err := s.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("redis GET user revocation: %w", err)
	}

	revokedMs, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return false, fmt.Errorf("parsing revocation timestamp: %w", err)
	}

	revokedAt := time.UnixMilli(revokedMs)
	return issuedAt.Before(revokedAt), nil
}
