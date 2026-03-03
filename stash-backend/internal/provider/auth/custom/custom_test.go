package custom

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/shobi/stash-backend/internal/domain"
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
// In-memory TokenStore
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
// In-memory RefreshStore
// ---------------------------------------------------------------------------

type memRefreshStore struct {
	mu     sync.Mutex
	tokens map[string]*RefreshToken
}

func newMemRefreshStore() *memRefreshStore {
	return &memRefreshStore{tokens: make(map[string]*RefreshToken)}
}

func (s *memRefreshStore) Insert(_ context.Context, token *RefreshToken) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens[token.ID] = token
	return nil
}

func (s *memRefreshStore) GetByHash(_ context.Context, hash []byte) (*RefreshToken, error) {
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
// In-memory userRepository
// ---------------------------------------------------------------------------

type memUserRepo struct {
	mu      sync.Mutex
	users   map[string]*userRecord
	byEmail map[string]string
	nextID  int
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{
		users:   make(map[string]*userRecord),
		byEmail: make(map[string]string),
	}
}

func (r *memUserRepo) findByEmail(_ context.Context, email string) (*userRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id, ok := r.byEmail[email]
	if !ok {
		return nil, nil
	}
	u := r.users[id]
	cp := *u
	if u.PasswordHash != nil {
		h := *u.PasswordHash
		cp.PasswordHash = &h
	}
	return &cp, nil
}

func (r *memUserRepo) findByID(_ context.Context, id string) (*userRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok {
		return nil, nil
	}
	cp := *u
	if u.PasswordHash != nil {
		h := *u.PasswordHash
		cp.PasswordHash = &h
	}
	return &cp, nil
}

func (r *memUserRepo) insert(_ context.Context, email, passwordHash string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byEmail[email]; exists {
		return "", fmt.Errorf("duplicate email")
	}
	r.nextID++
	id := fmt.Sprintf("user-%d", r.nextID)
	hash := passwordHash
	r.users[id] = &userRecord{
		ID:           id,
		Email:        email,
		PasswordHash: &hash,
		CreatedAt:    time.Now(),
	}
	r.byEmail[email] = id
	return id, nil
}

func (r *memUserRepo) updatePasswordHash(_ context.Context, userID, hash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[userID]
	if !ok {
		return fmt.Errorf("user not found")
	}
	u.PasswordHash = &hash
	return nil
}

// insertSocialUser creates a user without a password hash (social login).
func (r *memUserRepo) insertSocialUser(_ context.Context, email, provider, providerID string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byEmail[email]; exists {
		return "", fmt.Errorf("duplicate email")
	}
	r.nextID++
	id := fmt.Sprintf("user-%d", r.nextID)
	r.users[id] = &userRecord{
		ID:        id,
		Email:     email,
		CreatedAt: time.Now(),
	}
	r.byEmail[email] = id
	return id, nil
}

// addSocialUser adds a user without a password hash (social-only account).
// Used directly in tests to seed state.
func (r *memUserRepo) addSocialUser(email string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	id := fmt.Sprintf("user-%d", r.nextID)
	r.users[id] = &userRecord{
		ID:        id,
		Email:     email,
		CreatedAt: time.Now(),
	}
	r.byEmail[email] = id
	return id
}

// ---------------------------------------------------------------------------
// In-memory resetStore
// ---------------------------------------------------------------------------

type memResetStore struct {
	mu        sync.Mutex
	records   map[string]*memResetRecord // hashKey -> record
	rawTokens map[string]string          // hashKey -> rawToken (for test extraction)
}

type memResetRecord struct {
	userID    string
	expiresAt time.Time
	usedAt    *time.Time
}

func newMemResetStore() *memResetStore {
	return &memResetStore{
		records:   make(map[string]*memResetRecord),
		rawTokens: make(map[string]string),
	}
}

func (s *memResetStore) issue(_ context.Context, userID string, expiry time.Duration) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Invalidate old tokens for this user.
	now := time.Now()
	for _, r := range s.records {
		if r.userID == userID && r.usedAt == nil {
			r.usedAt = &now
		}
	}

	raw, err := genMemResetToken()
	if err != nil {
		return "", err
	}

	key := memResetHashKey(raw)
	s.records[key] = &memResetRecord{
		userID:    userID,
		expiresAt: now.Add(expiry),
	}
	s.rawTokens[key] = raw

	return raw, nil
}

func (s *memResetStore) consume(_ context.Context, rawToken string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := memResetHashKey(rawToken)
	rec, ok := s.records[key]
	if !ok || rec.usedAt != nil {
		return "", fmt.Errorf("invalid or already used reset token")
	}
	if time.Now().After(rec.expiresAt) {
		return "", fmt.Errorf("reset token expired")
	}
	now := time.Now()
	rec.usedAt = &now
	return rec.userID, nil
}

func genMemResetToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func memResetHashKey(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return fmt.Sprintf("%x", h)
}

// extractUnusedResetToken finds an unused raw reset token from the store.
func (s *memResetStore) extractUnusedResetToken(t *testing.T) string {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, rec := range s.records {
		if rec.usedAt == nil {
			raw, ok := s.rawTokens[key]
			if ok {
				return raw
			}
		}
	}
	t.Fatal("no unused reset token found")
	return ""
}

// ---------------------------------------------------------------------------
// Test helper: build a CustomAuthProvider with in-memory fakes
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

type testEnv struct {
	provider     *CustomAuthProvider
	clock        *testClock
	users        *memUserRepo
	resets       *memResetStore
	tokenStore   *memTokenStore
	refreshStore *memRefreshStore
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	clock := newTestClock()
	privPEM, pubPEM := generateTestKeyPair(t)

	hasher, err := NewPasswordHasher([]byte("test-pepper-secret"), Argon2Params{
		Memory:      16384,
		Iterations:  1,
		Parallelism: 1,
	})
	if err != nil {
		t.Fatalf("NewPasswordHasher: %v", err)
	}

	tokenStore := newMemTokenStore(clock.Now)
	tokens, err := NewTokenManager(TokenManagerConfig{
		PrivateKeyPEM: privPEM,
		PublicKeyPEM:  pubPEM,
		Issuer:        "stash-test",
		Audience:      "stash-api-test",
		AccessExpiry:  15 * time.Minute,
		NowFunc:       clock.Now,
	}, tokenStore)
	if err != nil {
		t.Fatalf("NewTokenManager: %v", err)
	}

	refreshStore := newMemRefreshStore()
	refresh := NewRefreshManager(RefreshManagerConfig{
		Expiry:  7 * 24 * time.Hour,
		NowFunc: clock.Now,
	}, refreshStore)

	users := newMemUserRepo()
	resets := newMemResetStore()

	return &testEnv{
		clock:        clock,
		users:        users,
		resets:       resets,
		tokenStore:   tokenStore,
		refreshStore: refreshStore,
		provider: &CustomAuthProvider{
			hasher:          hasher,
			tokens:          tokens,
			refresh:         refresh,
			users:           users,
			resets:          resets,
			socialVerifiers: make(map[domain.SocialProvider]socialVerifier),
			socialIDs:       newMemSocialIdentityStore(),
		},
	}
}

// newTestTokenManager builds a TokenManager for unit tests of token logic.
func newTestTokenManager(t *testing.T, store TokenStore, nowFn func() time.Time) *TokenManager {
	t.Helper()
	privPEM, pubPEM := generateTestKeyPair(t)
	tm, err := NewTokenManager(TokenManagerConfig{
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

// newTestRefreshManager builds a RefreshManager for unit tests of refresh logic.
func newTestRefreshManager(store RefreshStore, nowFn func() time.Time) *RefreshManager {
	return NewRefreshManager(RefreshManagerConfig{
		Expiry:  7 * 24 * time.Hour,
		NowFunc: nowFn,
	}, store)
}

// ---------------------------------------------------------------------------
// Provider integration tests
// ---------------------------------------------------------------------------

func TestNameReturnsCustom(t *testing.T) {
	env := newTestEnv(t)
	if got := env.provider.Name(); got != "custom" {
		t.Errorf("Name() = %q, want %q", got, "custom")
	}
}

func TestSignupSuccess(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	user, token, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup failed: %v", provErr)
	}

	if user.Email != "alice@example.com" {
		t.Errorf("Email = %q, want %q", user.Email, "alice@example.com")
	}
	if user.Provider != "custom" {
		t.Errorf("Provider = %q, want %q", user.Provider, "custom")
	}
	if user.ID == "" {
		t.Error("user ID should not be empty")
	}
	if token.AccessToken == "" {
		t.Error("AccessToken should not be empty")
	}
	if token.RefreshToken == "" {
		t.Error("RefreshToken should not be empty")
	}
	if token.TokenType != "Bearer" {
		t.Errorf("TokenType = %q, want %q", token.TokenType, "Bearer")
	}
}

func TestSignupDuplicateEmail(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("first Signup: %v", provErr)
	}

	_, _, provErr = env.provider.Signup(ctx, "alice@example.com", "anotherpass456")
	if provErr == nil {
		t.Fatal("duplicate email should fail")
	}
	if provErr.Kind != domain.ErrInternal {
		t.Errorf("Kind = %v, want ErrInternal (opaque error)", provErr.Kind)
	}
}

func TestSignupWeakPassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "alice@example.com", "short")
	if provErr == nil {
		t.Fatal("weak password should fail")
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}

func TestLoginSuccess(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	user, token, provErr := env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Login: %v", provErr)
	}

	if user.Email != "alice@example.com" {
		t.Errorf("Email = %q, want %q", user.Email, "alice@example.com")
	}
	if token.AccessToken == "" {
		t.Error("AccessToken should not be empty")
	}
	if token.RefreshToken == "" {
		t.Error("RefreshToken should not be empty")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	_, _, provErr = env.provider.Login(ctx, "alice@example.com", "wrongpassword")
	if provErr == nil {
		t.Fatal("wrong password should fail")
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
	if provErr.Message != MsgInvalidCredentials {
		t.Errorf("Message = %q, want generic credentials message", provErr.Message)
	}
}

func TestLoginUnknownEmailSameError(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	_, _, wrongPass := env.provider.Login(ctx, "alice@example.com", "wrongpassword")
	_, _, unknownEmail := env.provider.Login(ctx, "nobody@example.com", "anypassword")

	if wrongPass == nil || unknownEmail == nil {
		t.Fatal("both should fail")
	}
	if wrongPass.Kind != unknownEmail.Kind {
		t.Errorf("Kind mismatch: wrong=%v unknown=%v", wrongPass.Kind, unknownEmail.Kind)
	}
	if wrongPass.Message != unknownEmail.Message {
		t.Errorf("Message mismatch: wrong=%q unknown=%q", wrongPass.Message, unknownEmail.Message)
	}
}

func TestLoginSocialOnlyAccount(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	env.users.addSocialUser("social@example.com")

	_, _, provErr := env.provider.Login(ctx, "social@example.com", "anypassword")
	if provErr == nil {
		t.Fatal("social-only account login with password should fail")
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
	if provErr.Message != MsgInvalidCredentials {
		t.Errorf("Message = %q, want generic credentials message", provErr.Message)
	}
}

func TestValidateToken(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	signupUser, signupToken, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	validatedUser, provErr := env.provider.ValidateToken(ctx, signupToken.AccessToken)
	if provErr != nil {
		t.Fatalf("ValidateToken: %v", provErr)
	}

	if validatedUser.ID != signupUser.ID {
		t.Errorf("ID = %q, want %q", validatedUser.ID, signupUser.ID)
	}
	if validatedUser.Email != "alice@example.com" {
		t.Errorf("Email = %q, want %q", validatedUser.Email, "alice@example.com")
	}
}

func TestValidateExpiredToken(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, signupToken, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	env.clock.Advance(20 * time.Minute)

	_, provErr = env.provider.ValidateToken(ctx, signupToken.AccessToken)
	if provErr == nil {
		t.Fatal("expired token should be rejected")
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestValidateRevokedToken(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, signupToken, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	if err := env.provider.Logout(ctx, signupToken.AccessToken); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	_, provErr = env.provider.ValidateToken(ctx, signupToken.AccessToken)
	if provErr == nil {
		t.Fatal("revoked token should be rejected")
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestRefreshTokenRotation(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, signupToken, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	env.clock.Advance(time.Minute)

	newToken, provErr := env.provider.RefreshToken(ctx, signupToken.RefreshToken)
	if provErr != nil {
		t.Fatalf("RefreshToken: %v", provErr)
	}

	if newToken.AccessToken == "" {
		t.Error("new AccessToken should not be empty")
	}
	if newToken.RefreshToken == "" {
		t.Error("new RefreshToken should not be empty")
	}
	if newToken.RefreshToken == signupToken.RefreshToken {
		t.Error("new RefreshToken should differ from original")
	}
	if newToken.TokenType != "Bearer" {
		t.Errorf("TokenType = %q, want %q", newToken.TokenType, "Bearer")
	}
}

func TestRefreshTokenReuseDetection(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, signupToken, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	env.clock.Advance(time.Minute)

	_, provErr = env.provider.RefreshToken(ctx, signupToken.RefreshToken)
	if provErr != nil {
		t.Fatalf("first RefreshToken: %v", provErr)
	}

	env.clock.Advance(time.Minute)

	_, provErr = env.provider.RefreshToken(ctx, signupToken.RefreshToken)
	if provErr == nil {
		t.Fatal("reuse of old refresh token should fail")
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestLogoutRevokesTokens(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, signupToken, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	if err := env.provider.Logout(ctx, signupToken.AccessToken); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	_, provErr = env.provider.ValidateToken(ctx, signupToken.AccessToken)
	if provErr == nil {
		t.Error("access token should be revoked after logout")
	}

	_, provErr = env.provider.RefreshToken(ctx, signupToken.RefreshToken)
	if provErr == nil {
		t.Error("refresh token should be revoked after logout")
	}
}

func TestForgotPasswordUnknownEmail(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	provErr := env.provider.ForgotPassword(ctx, "nobody@example.com")
	if provErr != nil {
		t.Fatalf("ForgotPassword should silently succeed for unknown email: %v", provErr)
	}
}

func TestForgotPasswordKnownEmail(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	provErr = env.provider.ForgotPassword(ctx, "alice@example.com")
	if provErr != nil {
		t.Fatalf("ForgotPassword: %v", provErr)
	}

	env.resets.mu.Lock()
	count := len(env.resets.records)
	env.resets.mu.Unlock()
	if count == 0 {
		t.Error("expected a reset token to be created")
	}
}

func TestResetPassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, signupToken, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	provErr = env.provider.ForgotPassword(ctx, "alice@example.com")
	if provErr != nil {
		t.Fatalf("ForgotPassword: %v", provErr)
	}

	rawToken := env.resets.extractUnusedResetToken(t)

	// Advance clock so the revocation timestamp is strictly after the token's issuedAt.
	env.clock.Advance(time.Second)

	provErr = env.provider.ResetPassword(ctx, rawToken, "newstrongpass456")
	if provErr != nil {
		t.Fatalf("ResetPassword: %v", provErr)
	}

	// Old access token should be revoked.
	env.clock.Advance(time.Second)
	_, provErr = env.provider.ValidateToken(ctx, signupToken.AccessToken)
	if provErr == nil {
		t.Error("old access token should be revoked after password reset")
	}

	// Login with new password should work.
	env.clock.Advance(time.Second)
	_, _, provErr = env.provider.Login(ctx, "alice@example.com", "newstrongpass456")
	if provErr != nil {
		t.Fatalf("Login with new password: %v", provErr)
	}

	// Login with old password should fail.
	_, _, provErr = env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr == nil {
		t.Error("login with old password should fail after reset")
	}
}

func TestResetPasswordExpiredToken(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	provErr = env.provider.ForgotPassword(ctx, "alice@example.com")
	if provErr != nil {
		t.Fatalf("ForgotPassword: %v", provErr)
	}

	rawToken := env.resets.extractUnusedResetToken(t)

	// Expire the token.
	env.resets.mu.Lock()
	for _, rec := range env.resets.records {
		rec.expiresAt = time.Now().Add(-time.Hour)
	}
	env.resets.mu.Unlock()

	provErr = env.provider.ResetPassword(ctx, rawToken, "newstrongpass456")
	if provErr == nil {
		t.Fatal("expired reset token should fail")
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestResetPasswordWeakNewPassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	provErr = env.provider.ForgotPassword(ctx, "alice@example.com")
	if provErr != nil {
		t.Fatalf("ForgotPassword: %v", provErr)
	}

	rawToken := env.resets.extractUnusedResetToken(t)

	provErr = env.provider.ResetPassword(ctx, rawToken, "short")
	if provErr == nil {
		t.Fatal("weak new password should fail")
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}

func TestLogoutInvalidToken(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	provErr := env.provider.Logout(ctx, "not-a-valid-token")
	if provErr == nil {
		t.Fatal("Logout with invalid token should fail")
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestRefreshTokenInvalid(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, provErr := env.provider.RefreshToken(ctx, "not-a-valid-token")
	if provErr == nil {
		t.Fatal("RefreshToken with invalid token should fail")
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestSocialLoginUnconfiguredProvider(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "some-code")
	if provErr == nil {
		t.Fatal("SocialLogin with unconfigured provider should return error")
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}
