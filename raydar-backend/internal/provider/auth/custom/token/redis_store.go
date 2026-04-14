package token

import (
	"context"
	"fmt"
	"strconv"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/redis/go-redis/v9"
)

var _ Store = (*redisStore)(nil)

// revokedAtMs == 0: not revoked. >0: revoked at that Unix ms timestamp.
type cachedRevocation struct {
	revokedAtMs int64
	expiry      time.Time
}

func (e cachedRevocation) expired() bool {
	return time.Now().After(e.expiry)
}

type redisStore struct {
	rdb *redis.Client
	// notRevokedTTL is how long a clean check is cached. Set to the access
	// token expiry — revocations on this instance still take effect immediately
	// via synchronous cache updates. Multi-instance: add pub/sub before scaling.
	notRevokedTTL time.Duration
	jtiCache      *lru.Cache[string, cachedRevocation] // cap 10,000
	userCache     *lru.Cache[string, cachedRevocation] // cap 1,000
}

func NewRedisStore(rdb *redis.Client, notRevokedTTL time.Duration) *redisStore {
	jtiCache, _ := lru.New[string, cachedRevocation](10_000)
	userCache, _ := lru.New[string, cachedRevocation](1_000)
	return &redisStore{
		rdb:           rdb,
		notRevokedTTL: notRevokedTTL,
		jtiCache:      jtiCache,
		userCache:     userCache,
	}
}

// readThrough returns the cached entry if present and unexpired; otherwise calls
// fetch, stores the result, and returns it.
func readThrough(cache *lru.Cache[string, cachedRevocation], key string, fetch func() (cachedRevocation, error)) (cachedRevocation, error) {
	if entry, ok := cache.Get(key); ok && !entry.expired() {
		return entry, nil
	}
	entry, err := fetch()
	if err != nil {
		return cachedRevocation{}, err
	}
	cache.Add(key, entry)
	return entry, nil
}

func (s *redisStore) SetRevoked(ctx context.Context, jti string, ttl time.Duration) error {
	if err := s.rdb.Set(ctx, "auth:jti:"+jti, 1, ttl).Err(); err != nil {
		return fmt.Errorf("redis SET revoked jti: %w", err)
	}
	now := time.Now()
	s.jtiCache.Add(jti, cachedRevocation{revokedAtMs: now.UnixMilli(), expiry: now.Add(ttl)})
	return nil
}

func (s *redisStore) IsRevoked(ctx context.Context, jti string) (bool, error) {
	entry, err := readThrough(s.jtiCache, jti, func() (cachedRevocation, error) {
		n, err := s.rdb.Exists(ctx, "auth:jti:"+jti).Result()
		if err != nil {
			return cachedRevocation{}, fmt.Errorf("redis EXISTS revoked jti: %w", err)
		}
		now := time.Now()
		var revokedAtMs int64
		if n > 0 {
			revokedAtMs = now.UnixMilli()
		}
		return cachedRevocation{revokedAtMs: revokedAtMs, expiry: now.Add(s.notRevokedTTL)}, nil
	})
	if err != nil {
		return false, err
	}
	return entry.revokedAtMs > 0, nil
}

func (s *redisStore) RevokeAllForUser(ctx context.Context, userID string, ttl time.Duration) error {
	now := time.Now()
	ms := now.UnixMilli()
	if err := s.rdb.Set(ctx, "auth:user_rev:"+userID, ms, ttl).Err(); err != nil {
		return fmt.Errorf("redis SET user revocation: %w", err)
	}
	s.userCache.Add(userID, cachedRevocation{revokedAtMs: ms, expiry: now.Add(ttl)})
	return nil
}

func (s *redisStore) IsUserRevoked(ctx context.Context, userID string, issuedAt time.Time) (bool, error) {
	entry, err := readThrough(s.userCache, userID, func() (cachedRevocation, error) {
		val, err := s.rdb.Get(ctx, "auth:user_rev:"+userID).Result()
		if err == redis.Nil {
			return cachedRevocation{revokedAtMs: 0, expiry: time.Now().Add(s.notRevokedTTL)}, nil
		}
		if err != nil {
			return cachedRevocation{}, fmt.Errorf("redis GET user revocation: %w", err)
		}
		revokedMs, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return cachedRevocation{}, fmt.Errorf("parsing revocation timestamp: %w", err)
		}
		return cachedRevocation{revokedAtMs: revokedMs, expiry: time.Now().Add(s.notRevokedTTL)}, nil
	})
	if err != nil {
		return false, err
	}
	if entry.revokedAtMs == 0 {
		return false, nil
	}
	return issuedAt.Before(time.UnixMilli(entry.revokedAtMs)), nil
}
