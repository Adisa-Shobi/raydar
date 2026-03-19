package token_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"sync"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/provider/auth/custom/token"
)

// ---------------------------------------------------------------------------
// Test clock
// ---------------------------------------------------------------------------

type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func newTestClock() *testClock {
	return &testClock{now: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// ---------------------------------------------------------------------------
// Key pair generation
// ---------------------------------------------------------------------------

func generateTestKeyPair(t *testing.T) (string, string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generating key: %v", err)
	}
	privDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatalf("marshalling private key: %v", err)
	}
	privPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: privDER})

	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatalf("marshalling public key: %v", err)
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})

	return string(privPEM), string(pubPEM)
}

// ---------------------------------------------------------------------------
// In-memory token.Store
// ---------------------------------------------------------------------------

type memTokenStore struct {
	mu       sync.Mutex
	revoked  map[string]bool
	userRevs map[string]time.Time
	now      func() time.Time
}

func newMemTokenStore(nowFn func() time.Time) *memTokenStore {
	return &memTokenStore{
		revoked:  make(map[string]bool),
		userRevs: make(map[string]time.Time),
		now:      nowFn,
	}
}

func (s *memTokenStore) SetRevoked(_ context.Context, jti string, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revoked[jti] = true
	return nil
}

func (s *memTokenStore) IsRevoked(_ context.Context, jti string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.revoked[jti], nil
}

func (s *memTokenStore) RevokeAllForUser(_ context.Context, userID string, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.userRevs[userID] = s.now()
	return nil
}

func (s *memTokenStore) IsUserRevoked(_ context.Context, userID string, issuedAt time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	revokedAt, ok := s.userRevs[userID]
	if !ok {
		return false, nil
	}
	return issuedAt.Before(revokedAt), nil
}

// ---------------------------------------------------------------------------
// In-memory token.RefreshStore
// ---------------------------------------------------------------------------

type memRefreshStore struct {
	mu     sync.Mutex
	tokens map[string]*token.RefreshToken
}

func newMemRefreshStore() *memRefreshStore {
	return &memRefreshStore{tokens: make(map[string]*token.RefreshToken)}
}

func (s *memRefreshStore) Insert(_ context.Context, t *token.RefreshToken) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens[t.ID] = t
	return nil
}

func (s *memRefreshStore) GetByHash(_ context.Context, hash []byte) (*token.RefreshToken, error) {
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

// ---------------------------------------------------------------------------
// Helper constructors
// ---------------------------------------------------------------------------

func newTestTokenManager(t *testing.T, store token.Store, nowFn func() time.Time) *token.Manager {
	t.Helper()
	privPEM, pubPEM := generateTestKeyPair(t)
	tm, err := token.NewManager(token.ManagerConfig{
		PrivateKeyPEM: privPEM,
		PublicKeyPEM:  pubPEM,
		Issuer:        "raydar-test",
		Audience:      "raydar-api-test",
		AccessExpiry:  15 * time.Minute,
		NowFunc:       nowFn,
	}, store)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	return tm
}

func newTestRefreshManager(store token.RefreshStore, nowFn func() time.Time) *token.RefreshManager {
	return token.NewRefreshManager(token.RefreshManagerConfig{
		Expiry:  7 * 24 * time.Hour,
		NowFunc: nowFn,
	}, store)
}
