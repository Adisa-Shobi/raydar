package ratelimit

import (
	"context"
	"sync"
	"time"
)

// MemoryStore is an in-memory Store for testing. Not suitable for production.
type MemoryStore struct {
	mu      sync.Mutex
	entries map[string][]time.Time

	// ErrOnAllow, when set, makes Allow return this error (for fail-open tests).
	ErrOnAllow error
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{entries: make(map[string][]time.Time)}
}

func (s *MemoryStore) Allow(_ context.Context, key string, limit int64, window time.Duration) (Result, error) {
	if s.ErrOnAllow != nil {
		return Result{}, s.ErrOnAllow
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-window)

	// Prune expired entries.
	valid := s.entries[key][:0]
	for _, t := range s.entries[key] {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}

	count := int64(len(valid))

	if count >= limit {
		var retryAfter time.Duration
		if len(valid) > 0 {
			retryAfter = valid[0].Add(window).Sub(now)
			if retryAfter < 0 {
				retryAfter = 0
			}
		}

		s.entries[key] = valid
		return Result{
			Allowed:    false,
			Count:      count,
			Limit:      limit,
			RetryAfter: retryAfter,
		}, nil
	}

	valid = append(valid, now)
	s.entries[key] = valid

	return Result{
		Allowed: true,
		Count:   int64(len(valid)),
		Limit:   limit,
	}, nil
}
