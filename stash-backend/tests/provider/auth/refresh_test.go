package auth_test

import (
	"bytes"
	"context"
	"sync"
	"testing"
	"time"

	"github.com/shobi/stash-backend/internal/provider/auth"
)

type memRefreshStore struct {
	mu     sync.Mutex
	tokens map[string]*auth.RefreshToken // id → token
}

func newMemRefreshStore() *memRefreshStore {
	return &memRefreshStore{tokens: make(map[string]*auth.RefreshToken)}
}

func (s *memRefreshStore) Insert(_ context.Context, token *auth.RefreshToken) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens[token.ID] = token
	return nil
}

func (s *memRefreshStore) GetByHash(_ context.Context, hash []byte) (*auth.RefreshToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tokens {
		if bytes.Equal(t.TokenHash, hash) {
			return t, nil
		}
	}
	return nil, nil
}

func (s *memRefreshStore) MarkUsed(_ context.Context, id string, usedAt time.Time, replacedBy string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tokens[id]
	if !ok {
		return nil
	}
	t.UsedAt = &usedAt
	t.ReplacedBy = &replacedBy
	return nil
}

func (s *memRefreshStore) RevokeFamily(_ context.Context, familyID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for _, t := range s.tokens {
		if t.FamilyID == familyID && t.UsedAt == nil {
			t.UsedAt = &now
		}
	}
	return nil
}

func (s *memRefreshStore) RevokeAllForUser(_ context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for _, t := range s.tokens {
		if t.UserID == userID && t.UsedAt == nil {
			t.UsedAt = &now
		}
	}
	return nil
}

func newTestRefreshManager(store auth.RefreshStore, nowFn func() time.Time) *auth.RefreshManager {
	return auth.NewRefreshManager(auth.RefreshManagerConfig{
		Expiry:  7 * 24 * time.Hour,
		NowFunc: nowFn,
	}, store)
}

func TestRefreshIssue(t *testing.T) {
	clock := newTestClock()
	store := newMemRefreshStore()
	rm := newTestRefreshManager(store, clock.Now)

	result, err := rm.Issue(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if result.RawToken == "" {
		t.Error("RawToken should not be empty")
	}
	if result.TokenID == "" {
		t.Error("TokenID should not be empty")
	}
	if result.FamilyID == "" {
		t.Error("FamilyID should not be empty")
	}
}

func TestRefreshIssueUniqueTokens(t *testing.T) {
	clock := newTestClock()
	store := newMemRefreshStore()
	rm := newTestRefreshManager(store, clock.Now)

	r1, _ := rm.Issue(context.Background(), "user-1")
	r2, _ := rm.Issue(context.Background(), "user-1")

	if r1.RawToken == r2.RawToken {
		t.Error("each issue should produce a unique raw token")
	}
	if r1.FamilyID == r2.FamilyID {
		t.Error("each issue should start a new family")
	}
}

func TestRefreshRotation(t *testing.T) {
	clock := newTestClock()
	store := newMemRefreshStore()
	rm := newTestRefreshManager(store, clock.Now)
	ctx := context.Background()

	original, _ := rm.Issue(ctx, "user-1")

	clock.Advance(time.Hour)
	rotated, userID, err := rm.Rotate(ctx, original.RawToken)
	if err != nil {
		t.Fatalf("Rotate: %v", err)
	}
	if userID != "user-1" {
		t.Errorf("userID = %q, want %q", userID, "user-1")
	}
	if rotated.FamilyID != original.FamilyID {
		t.Error("rotated token should share the same family")
	}
	if rotated.RawToken == original.RawToken {
		t.Error("rotated token should be different from original")
	}
}

func TestRefreshReuseDetection(t *testing.T) {
	clock := newTestClock()
	store := newMemRefreshStore()
	rm := newTestRefreshManager(store, clock.Now)
	ctx := context.Background()

	original, _ := rm.Issue(ctx, "user-1")

	// First rotation succeeds
	clock.Advance(time.Hour)
	rotated, _, err := rm.Rotate(ctx, original.RawToken)
	if err != nil {
		t.Fatalf("first Rotate: %v", err)
	}

	// Reuse of original token triggers family revocation
	clock.Advance(time.Hour)
	_, _, err = rm.Rotate(ctx, original.RawToken)
	if err == nil {
		t.Fatal("reuse of old token should fail")
	}

	// The rotated token should also be revoked (entire family)
	clock.Advance(time.Hour)
	_, _, err = rm.Rotate(ctx, rotated.RawToken)
	if err == nil {
		t.Fatal("rotated token should be revoked after family revocation")
	}
}

func TestRefreshExpiredToken(t *testing.T) {
	clock := newTestClock()
	store := newMemRefreshStore()
	rm := newTestRefreshManager(store, clock.Now)
	ctx := context.Background()

	result, _ := rm.Issue(ctx, "user-1")

	clock.Advance(8 * 24 * time.Hour) // past 7-day expiry
	_, _, err := rm.Rotate(ctx, result.RawToken)
	if err == nil {
		t.Fatal("expired refresh token should be rejected")
	}
}

func TestRefreshInvalidToken(t *testing.T) {
	clock := newTestClock()
	store := newMemRefreshStore()
	rm := newTestRefreshManager(store, clock.Now)

	_, _, err := rm.Rotate(context.Background(), "not-a-real-token")
	if err == nil {
		t.Fatal("invalid token should be rejected")
	}
}

func TestRefreshRevokeAllForUser(t *testing.T) {
	clock := newTestClock()
	store := newMemRefreshStore()
	rm := newTestRefreshManager(store, clock.Now)
	ctx := context.Background()

	r1, _ := rm.Issue(ctx, "user-1")
	r2, _ := rm.Issue(ctx, "user-1")
	r3, _ := rm.Issue(ctx, "user-2")

	if err := rm.RevokeAllForUser(ctx, "user-1"); err != nil {
		t.Fatalf("RevokeAllForUser: %v", err)
	}

	clock.Advance(time.Second)

	_, _, err := rm.Rotate(ctx, r1.RawToken)
	if err == nil {
		t.Error("user-1 token 1 should be revoked")
	}
	_, _, err = rm.Rotate(ctx, r2.RawToken)
	if err == nil {
		t.Error("user-1 token 2 should be revoked")
	}
	_, _, err = rm.Rotate(ctx, r3.RawToken)
	if err != nil {
		t.Errorf("user-2 token should still be valid: %v", err)
	}
}

func TestRefreshMultipleRotations(t *testing.T) {
	clock := newTestClock()
	store := newMemRefreshStore()
	rm := newTestRefreshManager(store, clock.Now)
	ctx := context.Background()

	current, _ := rm.Issue(ctx, "user-1")

	for i := 0; i < 5; i++ {
		clock.Advance(time.Hour)
		next, userID, err := rm.Rotate(ctx, current.RawToken)
		if err != nil {
			t.Fatalf("rotation %d: %v", i, err)
		}
		if userID != "user-1" {
			t.Fatalf("rotation %d: userID = %q", i, userID)
		}
		if next.FamilyID != current.FamilyID {
			t.Fatalf("rotation %d: family changed", i)
		}
		current = next
	}
}
