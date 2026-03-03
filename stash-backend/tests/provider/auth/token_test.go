package auth_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/shobi/stash-backend/internal/provider/auth"
)

// --- in-memory TokenStore for tests ---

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

// --- helpers ---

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

func newTestTokenManager(t *testing.T, store auth.TokenStore, nowFn func() time.Time) *auth.TokenManager {
	t.Helper()
	privPEM, pubPEM := generateTestKeyPair(t)
	tm, err := auth.NewTokenManager(auth.TokenManagerConfig{
		PrivateKeyPEM: privPEM,
		PublicKeyPEM:  pubPEM,
		Issuer:        "stash-test",
		Audience:      "stash-api-test",
		AccessExpiry:  15 * time.Minute,
		NowFunc:       nowFn,
	}, store)
	if err != nil {
		t.Fatalf("NewTokenManager: %v", err)
	}
	return tm
}

// --- tests ---

func TestIssueAndValidate(t *testing.T) {
	clock := newTestClock()
	store := newMemTokenStore(clock.Now)
	tm := newTestTokenManager(t, store, clock.Now)
	ctx := context.Background()

	tokenStr, expiresAt, err := tm.Issue(ctx, "user-123")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if tokenStr == "" {
		t.Fatal("token should not be empty")
	}

	wantExpiry := clock.Now().Add(15 * time.Minute)
	if expiresAt.Unix() != wantExpiry.Unix() {
		t.Errorf("expiry = %v, want %v", expiresAt, wantExpiry)
	}

	claims, err := tm.Validate(ctx, tokenStr)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}

	if claims.Subject != "user-123" {
		t.Errorf("Subject = %q, want %q", claims.Subject, "user-123")
	}
	if claims.Issuer != "stash-test" {
		t.Errorf("Issuer = %q, want %q", claims.Issuer, "stash-test")
	}
	if len(claims.Audience) != 1 || claims.Audience[0] != "stash-api-test" {
		t.Errorf("Audience = %v, want [stash-api-test]", claims.Audience)
	}
	if claims.ID == "" {
		t.Error("jti should be set")
	}
	if claims.IssuedAt == nil {
		t.Error("iat should be set")
	}
	if claims.NotBefore == nil {
		t.Error("nbf should be set")
	}
	if claims.ExpiresAt == nil {
		t.Error("exp should be set")
	}
}

func TestUniqueJTI(t *testing.T) {
	clock := newTestClock()
	store := newMemTokenStore(clock.Now)
	tm := newTestTokenManager(t, store, clock.Now)
	ctx := context.Background()

	t1, _, _ := tm.Issue(ctx, "user-1")
	t2, _, _ := tm.Issue(ctx, "user-1")

	c1 := parseClaimsUnsafe(t, t1)
	c2 := parseClaimsUnsafe(t, t2)

	if c1.ID == c2.ID {
		t.Error("each token should have a unique jti")
	}
}

func TestAlgorithmWhitelistRejectsHS256(t *testing.T) {
	clock := newTestClock()
	store := newMemTokenStore(clock.Now)
	tm := newTestTokenManager(t, store, clock.Now)
	ctx := context.Background()

	_, pubPEM := generateTestKeyPair(t)
	claims := jwt.RegisteredClaims{
		Issuer:    "stash-test",
		Audience:  jwt.ClaimStrings{"stash-api-test"},
		Subject:   "attacker",
		ID:        "forged-jti",
		IssuedAt:  jwt.NewNumericDate(clock.Now()),
		ExpiresAt: jwt.NewNumericDate(clock.Now().Add(time.Hour)),
	}
	forged := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	forgedStr, _ := forged.SignedString([]byte(pubPEM))

	_, err := tm.Validate(ctx, forgedStr)
	if err == nil {
		t.Fatal("HS256 token should be rejected by algorithm whitelist")
	}
}

func TestAlgorithmWhitelistRejectsNone(t *testing.T) {
	clock := newTestClock()
	store := newMemTokenStore(clock.Now)
	tm := newTestTokenManager(t, store, clock.Now)
	ctx := context.Background()

	claims := jwt.RegisteredClaims{
		Subject:   "attacker",
		ID:        "forged-jti",
		ExpiresAt: jwt.NewNumericDate(clock.Now().Add(time.Hour)),
	}
	forged := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	forgedStr, _ := forged.SignedString(jwt.UnsafeAllowNoneSignatureType)

	_, err := tm.Validate(ctx, forgedStr)
	if err == nil {
		t.Fatal("none-algorithm token should be rejected")
	}
}

func TestValidateRejectsExpiredToken(t *testing.T) {
	clock := newTestClock()
	store := newMemTokenStore(clock.Now)
	privPEM, pubPEM := generateTestKeyPair(t)

	tm, _ := auth.NewTokenManager(auth.TokenManagerConfig{
		PrivateKeyPEM: privPEM,
		PublicKeyPEM:  pubPEM,
		Issuer:        "stash-test",
		Audience:      "stash-api-test",
		AccessExpiry:  5 * time.Minute,
		NowFunc:       clock.Now,
	}, store)

	tokenStr, _, _ := tm.Issue(context.Background(), "user-1")
	clock.Advance(6 * time.Minute)

	_, err := tm.Validate(context.Background(), tokenStr)
	if err == nil {
		t.Fatal("expired token should be rejected")
	}
}

func TestValidateRejectsWrongIssuer(t *testing.T) {
	clock := newTestClock()
	store := newMemTokenStore(clock.Now)
	privPEM, pubPEM := generateTestKeyPair(t)

	issuer, _ := auth.NewTokenManager(auth.TokenManagerConfig{
		PrivateKeyPEM: privPEM,
		PublicKeyPEM:  pubPEM,
		Issuer:        "wrong-issuer",
		Audience:      "stash-api-test",
		AccessExpiry:  15 * time.Minute,
		NowFunc:       clock.Now,
	}, store)

	validator, _ := auth.NewTokenManager(auth.TokenManagerConfig{
		PrivateKeyPEM: privPEM,
		PublicKeyPEM:  pubPEM,
		Issuer:        "stash-test",
		Audience:      "stash-api-test",
		AccessExpiry:  15 * time.Minute,
		NowFunc:       clock.Now,
	}, store)

	tokenStr, _, _ := issuer.Issue(context.Background(), "user-1")
	_, err := validator.Validate(context.Background(), tokenStr)
	if err == nil {
		t.Fatal("token with wrong issuer should be rejected")
	}
}

func TestValidateRejectsWrongAudience(t *testing.T) {
	clock := newTestClock()
	store := newMemTokenStore(clock.Now)
	privPEM, pubPEM := generateTestKeyPair(t)

	issuer, _ := auth.NewTokenManager(auth.TokenManagerConfig{
		PrivateKeyPEM: privPEM,
		PublicKeyPEM:  pubPEM,
		Issuer:        "stash-test",
		Audience:      "wrong-audience",
		AccessExpiry:  15 * time.Minute,
		NowFunc:       clock.Now,
	}, store)

	validator, _ := auth.NewTokenManager(auth.TokenManagerConfig{
		PrivateKeyPEM: privPEM,
		PublicKeyPEM:  pubPEM,
		Issuer:        "stash-test",
		Audience:      "stash-api-test",
		AccessExpiry:  15 * time.Minute,
		NowFunc:       clock.Now,
	}, store)

	tokenStr, _, _ := issuer.Issue(context.Background(), "user-1")
	_, err := validator.Validate(context.Background(), tokenStr)
	if err == nil {
		t.Fatal("token with wrong audience should be rejected")
	}
}

func TestRevokeByJTI(t *testing.T) {
	clock := newTestClock()
	store := newMemTokenStore(clock.Now)
	tm := newTestTokenManager(t, store, clock.Now)
	ctx := context.Background()

	tokenStr, _, _ := tm.Issue(ctx, "user-1")

	if _, err := tm.Validate(ctx, tokenStr); err != nil {
		t.Fatalf("should be valid before revocation: %v", err)
	}

	if err := tm.Revoke(ctx, tokenStr); err != nil {
		t.Fatalf("Revoke: %v", err)
	}

	_, err := tm.Validate(ctx, tokenStr)
	if err == nil {
		t.Fatal("revoked token should be rejected")
	}
}

func TestRevokeAllForUser(t *testing.T) {
	clock := newTestClock()
	store := newMemTokenStore(clock.Now)
	tm := newTestTokenManager(t, store, clock.Now)
	ctx := context.Background()

	t1, _, _ := tm.Issue(ctx, "user-1")
	t2, _, _ := tm.Issue(ctx, "user-1")
	t3, _, _ := tm.Issue(ctx, "user-2")

	clock.Advance(time.Second)
	if err := tm.RevokeAllForUser(ctx, "user-1"); err != nil {
		t.Fatalf("RevokeAllForUser: %v", err)
	}

	if _, err := tm.Validate(ctx, t1); err == nil {
		t.Error("user-1 token 1 should be revoked")
	}
	if _, err := tm.Validate(ctx, t2); err == nil {
		t.Error("user-1 token 2 should be revoked")
	}
	if _, err := tm.Validate(ctx, t3); err != nil {
		t.Errorf("user-2 token should still be valid: %v", err)
	}
}

func TestRevokeAllDoesNotAffectNewTokens(t *testing.T) {
	clock := newTestClock()
	store := newMemTokenStore(clock.Now)
	tm := newTestTokenManager(t, store, clock.Now)
	ctx := context.Background()

	if _, _, err := tm.Issue(ctx, "user-1"); err != nil {
		t.Fatalf("Issue: %v", err)
	}

	clock.Advance(time.Second)
	if err := tm.RevokeAllForUser(ctx, "user-1"); err != nil {
		t.Fatalf("RevokeAllForUser: %v", err)
	}

	// Advance past the revocation second so the new token's iat is strictly after
	clock.Advance(time.Second)

	newToken, _, _ := tm.Issue(ctx, "user-1")
	if _, err := tm.Validate(ctx, newToken); err != nil {
		t.Errorf("token issued after revocation should be valid: %v", err)
	}
}

func TestValidateRejectsWrongSigningKey(t *testing.T) {
	clock := newTestClock()
	store := newMemTokenStore(clock.Now)
	tm1 := newTestTokenManager(t, store, clock.Now)

	privPEM2, pubPEM2 := generateTestKeyPair(t)
	tm2, _ := auth.NewTokenManager(auth.TokenManagerConfig{
		PrivateKeyPEM: privPEM2,
		PublicKeyPEM:  pubPEM2,
		Issuer:        "stash-test",
		Audience:      "stash-api-test",
		AccessExpiry:  15 * time.Minute,
		NowFunc:       clock.Now,
	}, store)

	tokenStr, _, _ := tm1.Issue(context.Background(), "user-1")
	_, err := tm2.Validate(context.Background(), tokenStr)
	if err == nil {
		t.Fatal("token signed with different key should be rejected")
	}
}

func TestNewTokenManagerRejectsInvalidKeys(t *testing.T) {
	store := newMemTokenStore(time.Now)
	_, pubPEM := generateTestKeyPair(t)
	privPEM, _ := generateTestKeyPair(t)

	_, err := auth.NewTokenManager(auth.TokenManagerConfig{
		PrivateKeyPEM: "not-a-pem",
		PublicKeyPEM:  pubPEM,
		Issuer:        "test",
		Audience:      "test",
		AccessExpiry:  time.Minute,
	}, store)
	if err == nil {
		t.Error("should reject invalid private key PEM")
	}

	_, err = auth.NewTokenManager(auth.TokenManagerConfig{
		PrivateKeyPEM: privPEM,
		PublicKeyPEM:  "not-a-pem",
		Issuer:        "test",
		Audience:      "test",
		AccessExpiry:  time.Minute,
	}, store)
	if err == nil {
		t.Error("should reject invalid public key PEM")
	}
}

func parseClaimsUnsafe(t *testing.T, tokenStr string) *jwt.RegisteredClaims {
	t.Helper()
	claims := &jwt.RegisteredClaims{}
	parser := jwt.NewParser(jwt.WithValidMethods([]string{"ES256"}))
	_, _, err := parser.ParseUnverified(tokenStr, claims)
	if err != nil {
		t.Fatalf("ParseUnverified: %v", err)
	}
	return claims
}
