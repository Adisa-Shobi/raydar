package custom_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/otp"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/password"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/social"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/token"
	"github.com/shobi/raydar-backend/internal/repository/user"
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
// In-memory custom.UserRepository
// ---------------------------------------------------------------------------

type memUserRepo struct {
	mu      sync.Mutex
	users   map[string]*user.User
	byEmail map[string]string
	nextID  int
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{
		users:   make(map[string]*user.User),
		byEmail: make(map[string]string),
	}
}

func (r *memUserRepo) FindByEmail(_ context.Context, email string) (*user.User, error) {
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

func (r *memUserRepo) FindByID(_ context.Context, id string) (*user.User, error) {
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

func (r *memUserRepo) Insert(_ context.Context, name, email, passwordHash string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byEmail[email]; exists {
		return "", fmt.Errorf("duplicate email")
	}
	r.nextID++
	id := fmt.Sprintf("user-%d", r.nextID)
	hash := passwordHash
	r.users[id] = &user.User{
		ID:           id,
		Email:        email,
		PasswordHash: &hash,
		CreatedAt:    time.Now(),
	}
	r.byEmail[email] = id
	return id, nil
}

func (r *memUserRepo) UpdatePasswordHash(_ context.Context, userID, hash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[userID]
	if !ok {
		return fmt.Errorf("user not found")
	}
	u.PasswordHash = &hash
	return nil
}

func (r *memUserRepo) SetEmailVerified(_ context.Context, userID string, verified bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[userID]
	if !ok {
		return fmt.Errorf("user not found")
	}
	u.EmailVerified = verified
	return nil
}

func (r *memUserRepo) SetOnboardingComplete(_ context.Context, userID string, complete bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[userID]
	if !ok {
		return fmt.Errorf("user not found")
	}
	u.OnboardingComplete = complete
	return nil
}

func (r *memUserRepo) InsertSocialUser(_ context.Context, name, email, provider, providerID string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byEmail[email]; exists {
		return "", fmt.Errorf("duplicate email")
	}
	r.nextID++
	id := fmt.Sprintf("user-%d", r.nextID)
	r.users[id] = &user.User{
		ID:            id,
		Email:         email,
		EmailVerified: true,
		CreatedAt:     time.Now(),
	}
	r.byEmail[email] = id
	return id, nil
}

func (r *memUserRepo) GetSettings(_ context.Context, _ string) (*domain.UserSettings, error) {
	return nil, nil
}

func (r *memUserRepo) UpdateSettings(_ context.Context, _ string, _ domain.UpdateSettingsParams) (*domain.UserSettings, error) {
	return nil, nil
}

func (r *memUserRepo) Reactivate(_ context.Context, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if u, ok := r.users[userID]; ok {
		u.DeletedAt = nil
	}
	return nil
}

// softDelete marks a user as pending deletion (test helper only).
func (r *memUserRepo) softDelete(userID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if u, ok := r.users[userID]; ok {
		now := time.Now()
		u.DeletedAt = &now
	}
}

// addSocialUser adds a user without a password hash (social-only account).
func (r *memUserRepo) addSocialUser(email string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	id := fmt.Sprintf("user-%d", r.nextID)
	r.users[id] = &user.User{
		ID:        id,
		Email:     email,
		CreatedAt: time.Now(),
	}
	r.byEmail[email] = id
	return id
}

// ---------------------------------------------------------------------------
// In-memory otp.Store
// ---------------------------------------------------------------------------

type memOTPRecord struct {
	userID    string
	purpose   string
	codeHash  []byte
	rawCode   string
	expiresAt time.Time
	usedAt    *time.Time
	attempts  int
}

type memOTPStore struct {
	mu      sync.Mutex
	records []*memOTPRecord
}

func newMemOTPStore() *memOTPStore {
	return &memOTPStore{}
}

func (s *memOTPStore) Issue(_ context.Context, userID string, purpose string, expiry time.Duration) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for _, r := range s.records {
		if r.userID == userID && r.purpose == purpose && r.usedAt == nil {
			r.usedAt = &now
		}
	}

	code, err := otp.Generate()
	if err != nil {
		return "", err
	}

	s.records = append(s.records, &memOTPRecord{
		userID:    userID,
		purpose:   purpose,
		codeHash:  otp.Hash(code),
		rawCode:   code,
		expiresAt: now.Add(expiry),
	})

	return code, nil
}

func (s *memOTPStore) Consume(_ context.Context, userID, code, purpose string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	hash := otp.Hash(code)

	// Find the user's active code for this purpose (most recent first).
	var target *memOTPRecord
	for i := len(s.records) - 1; i >= 0; i-- {
		r := s.records[i]
		if r.userID == userID && r.purpose == purpose && r.usedAt == nil {
			target = r
			break
		}
	}

	if target == nil {
		return otp.ErrInvalidCode
	}

	target.attempts++

	matched := bytes.Equal(target.codeHash, hash)
	expired := time.Now().After(target.expiresAt)

	// Mark used if hash matches or attempts hit max.
	if matched || target.attempts >= otp.MaxAttempts {
		now := time.Now()
		target.usedAt = &now
	}

	if !matched || expired {
		return otp.ErrInvalidCode
	}

	return nil
}

func (s *memOTPStore) extractUnusedCode(t *testing.T, purpose string) string {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.records {
		if r.purpose == purpose && r.usedAt == nil {
			return r.rawCode
		}
	}
	t.Fatalf("no unused OTP code found for purpose %q", purpose)
	return ""
}

func (s *memOTPStore) countByPurpose(purpose string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, r := range s.records {
		if r.purpose == purpose {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------------------
// In-memory social.IdentityStore
// ---------------------------------------------------------------------------

type memSocialIdentityStore struct {
	mu      sync.Mutex
	records []*social.IdentityRecord
	nextID  int
}

func newMemSocialIdentityStore() *memSocialIdentityStore {
	return &memSocialIdentityStore{}
}

func (s *memSocialIdentityStore) FindByProviderSubject(_ context.Context, provider, subject string) (*social.IdentityRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.records {
		if r.Provider == provider && r.Subject == subject {
			cp := *r
			return &cp, nil
		}
	}
	return nil, nil
}

func (s *memSocialIdentityStore) Insert(_ context.Context, userID, provider, subject string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.records {
		if r.Provider == provider && r.Subject == subject {
			return nil
		}
	}
	s.nextID++
	s.records = append(s.records, &social.IdentityRecord{
		ID:       fmt.Sprintf("si-%d", s.nextID),
		UserID:   userID,
		Provider: provider,
		Subject:  subject,
	})
	return nil
}

func (s *memSocialIdentityStore) SetRefreshToken(_ context.Context, _, _ string, _ []byte) error {
	return nil
}

func (s *memSocialIdentityStore) FindRefreshToken(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}

func (s *memSocialIdentityStore) countForUser(userID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, r := range s.records {
		if r.UserID == userID {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------------------
// In-memory social.Verifier
// ---------------------------------------------------------------------------

type memSocialVerifier struct {
	identity *social.Identity
	err      error
}

func (v *memSocialVerifier) Verify(_ context.Context, _ string, _ string) (*social.Identity, error) {
	return v.identity, v.err
}

// ---------------------------------------------------------------------------
// Test environment
// ---------------------------------------------------------------------------

type testEnv struct {
	provider     *custom.CustomAuthProvider
	clock        *testClock
	users        *memUserRepo
	otpStore     *memOTPStore
	tokenStore   *memTokenStore
	refreshStore *memRefreshStore
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	return newTestEnvWithTimingFloor(t, 0)
}

// newTestEnvWithTimingFloor creates an env where the timing floor is non-zero,
// so the four OTP-existence endpoints actually pad to that floor.
// Pass 0 to disable the floor (same as newTestEnv).
func newTestEnvWithTimingFloor(t *testing.T, floor time.Duration) *testEnv {
	t.Helper()
	clock := newTestClock()
	privPEM, pubPEM := generateTestKeyPair(t)

	hasher, err := password.NewHasher([]byte("test-pepper-secret"), password.Argon2Params{
		Memory:      16384,
		Iterations:  1,
		Parallelism: 1,
	})
	if err != nil {
		t.Fatalf("NewHasher: %v", err)
	}

	ts := newMemTokenStore(clock.Now)
	tokens, err := token.NewManager(token.ManagerConfig{
		PrivateKeyPEM: privPEM,
		PublicKeyPEM:  pubPEM,
		Issuer:        "raydar-test",
		Audience:      "raydar-api-test",
		AccessExpiry:  15 * time.Minute,
		NowFunc:       clock.Now,
	}, ts)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	rs := newMemRefreshStore()
	refresh := token.NewRefreshManager(token.RefreshManagerConfig{
		Expiry:  7 * 24 * time.Hour,
		NowFunc: clock.Now,
	}, rs)

	users := newMemUserRepo()
	otpStore := newMemOTPStore()

	return &testEnv{
		clock:        clock,
		users:        users,
		otpStore:     otpStore,
		tokenStore:   ts,
		refreshStore: rs,
		provider: custom.NewWithDeps(custom.Deps{
			Hasher:          hasher,
			Tokens:          tokens,
			Refresh:         refresh,
			Users:           users,
			OTP:             otpStore,
			SocialVerifiers: make(map[domain.SocialProvider]social.Verifier),
			SocialIDs:       newMemSocialIdentityStore(),
			NowFunc:         clock.Now,
			TimingFloor:     floor,
		}),
	}
}
