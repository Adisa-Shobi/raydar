package service

import (
	"context"
	"sync"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
)

// Compile-time interface check.
var _ RateCache = (*InMemoryRateCache)(nil)

// cacheEntry holds a cached exchange rate alongside its expiry timestamp.
type cacheEntry struct {
	rate      domain.ExchangeRate
	expiresAt time.Time
}

// InMemoryRateCache implements RateCache using a sync.RWMutex-protected map
// with manual TTL invalidation, avoiding Redis read costs.
type InMemoryRateCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
}

func NewInMemoryRateCache() *InMemoryRateCache {
	return &InMemoryRateCache{
		entries: make(map[string]cacheEntry),
	}
}

func rateCacheKey(from, to string) string {
	return from + ":" + to
}

// Get returns the cached rate or (nil, nil) on a cache miss or expiry.
func (c *InMemoryRateCache) Get(_ context.Context, from, to string) (*domain.ExchangeRate, error) {
	c.mu.RLock()
	entry, ok := c.entries[rateCacheKey(from, to)]
	c.mu.RUnlock()

	if !ok {
		return nil, nil
	}

	// Manual TTL check — treat expired entries as a cache miss.
	if time.Now().After(entry.expiresAt) {
		// Lazily delete the expired entry.
		c.mu.Lock()
		// Re-check under write lock to avoid deleting a freshly written entry.
		if e, exists := c.entries[rateCacheKey(from, to)]; exists && time.Now().After(e.expiresAt) {
			delete(c.entries, rateCacheKey(from, to))
		}
		c.mu.Unlock()
		return nil, nil
	}

	rate := entry.rate
	return &rate, nil
}

// SetBatch writes all rates to the in-memory map with the given TTL.
func (c *InMemoryRateCache) SetBatch(_ context.Context, rates []domain.ExchangeRate, ttl time.Duration) error {
	expiresAt := time.Now().Add(ttl)

	c.mu.Lock()
	defer c.mu.Unlock()

	for _, rate := range rates {
		c.entries[rateCacheKey(rate.From, rate.To)] = cacheEntry{
			rate:      rate,
			expiresAt: expiresAt,
		}
	}
	return nil
}
