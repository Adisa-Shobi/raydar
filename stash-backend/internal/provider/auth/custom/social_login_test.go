package custom

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/shobi/stash-backend/internal/domain"
)

// ---------------------------------------------------------------------------
// In-memory socialVerifier fake
// ---------------------------------------------------------------------------

type memSocialVerifier struct {
	identity *SocialIdentity
	err      error
}

func (v *memSocialVerifier) Verify(_ context.Context, _ string) (*SocialIdentity, error) {
	return v.identity, v.err
}

// ---------------------------------------------------------------------------
// In-memory socialIdentityStore fake
// ---------------------------------------------------------------------------

type memSocialIdentityStore struct {
	mu      sync.Mutex
	records []*socialIdentityRecord
	nextID  int
}

func newMemSocialIdentityStore() *memSocialIdentityStore {
	return &memSocialIdentityStore{}
}

func (s *memSocialIdentityStore) findByProviderSubject(_ context.Context, provider, subject string) (*socialIdentityRecord, error) {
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

func (s *memSocialIdentityStore) insert(_ context.Context, userID, provider, subject string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Check for duplicates (ON CONFLICT DO NOTHING).
	for _, r := range s.records {
		if r.Provider == provider && r.Subject == subject {
			return nil
		}
	}
	s.nextID++
	s.records = append(s.records, &socialIdentityRecord{
		ID:       fmt.Sprintf("si-%d", s.nextID),
		UserID:   userID,
		Provider: provider,
		Subject:  subject,
	})
	return nil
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
// Social test environment
// ---------------------------------------------------------------------------

type socialTestEnv struct {
	*testEnv
	socialIDs *memSocialIdentityStore
}

func newSocialTestEnv(t *testing.T, verifiers map[domain.SocialProvider]socialVerifier) *socialTestEnv {
	t.Helper()
	env := newTestEnv(t)

	socialIDs := newMemSocialIdentityStore()
	env.provider.socialVerifiers = verifiers
	env.provider.socialIDs = socialIDs

	return &socialTestEnv{
		testEnv:   env,
		socialIDs: socialIDs,
	}
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestSocialLogin_NewUser(t *testing.T) {
	verifiers := map[domain.SocialProvider]socialVerifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &SocialIdentity{
				Subject:       "google-sub-123",
				Email:         "alice@example.com",
				EmailVerified: true,
			},
		},
	}
	env := newSocialTestEnv(t, verifiers)
	ctx := context.Background()

	user, token, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "auth-code")
	if provErr != nil {
		t.Fatalf("SocialLogin: %v", provErr)
	}

	if user.Email != "alice@example.com" {
		t.Errorf("Email = %q, want %q", user.Email, "alice@example.com")
	}
	if user.Provider != "google" {
		t.Errorf("Provider = %q, want %q", user.Provider, "google")
	}
	if !user.EmailVerified {
		t.Error("EmailVerified should be true")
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

func TestSocialLogin_AccountLinking(t *testing.T) {
	verifiers := map[domain.SocialProvider]socialVerifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &SocialIdentity{
				Subject:       "google-sub-456",
				Email:         "bob@example.com",
				EmailVerified: true,
			},
		},
	}
	env := newSocialTestEnv(t, verifiers)
	ctx := context.Background()

	// Create a password-based user first.
	signupUser, _, provErr := env.provider.Signup(ctx, "bob@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	// Social login with same email should link to existing user.
	socialUser, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "auth-code")
	if provErr != nil {
		t.Fatalf("SocialLogin: %v", provErr)
	}

	if socialUser.ID != signupUser.ID {
		t.Errorf("user ID = %q, want %q (same user)", socialUser.ID, signupUser.ID)
	}

	// Password login should still work.
	_, _, provErr = env.provider.Login(ctx, "bob@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Login after linking: %v", provErr)
	}
}

func TestSocialLogin_ReturningUser(t *testing.T) {
	verifiers := map[domain.SocialProvider]socialVerifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &SocialIdentity{
				Subject:       "google-sub-789",
				Email:         "carol@example.com",
				EmailVerified: true,
			},
		},
	}
	env := newSocialTestEnv(t, verifiers)
	ctx := context.Background()

	// First login creates user + identity.
	first, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "auth-code-1")
	if provErr != nil {
		t.Fatalf("first SocialLogin: %v", provErr)
	}

	// Second login with same (provider, subject) should reuse existing identity.
	second, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "auth-code-2")
	if provErr != nil {
		t.Fatalf("second SocialLogin: %v", provErr)
	}

	if second.ID != first.ID {
		t.Errorf("user ID = %q, want %q (same user)", second.ID, first.ID)
	}
}

func TestSocialLogin_EmailNotVerified(t *testing.T) {
	verifiers := map[domain.SocialProvider]socialVerifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &SocialIdentity{
				Subject:       "google-sub-unverified",
				Email:         "unverified@example.com",
				EmailVerified: false,
			},
		},
	}
	env := newSocialTestEnv(t, verifiers)
	ctx := context.Background()

	_, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "auth-code")
	if provErr == nil {
		t.Fatal("unverified email should fail")
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}

func TestSocialLogin_ProviderNotConfigured(t *testing.T) {
	// Empty verifiers map.
	env := newSocialTestEnv(t, map[domain.SocialProvider]socialVerifier{})
	ctx := context.Background()

	_, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "auth-code")
	if provErr == nil {
		t.Fatal("unconfigured provider should fail")
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}

func TestSocialLogin_VerifierError(t *testing.T) {
	verifiers := map[domain.SocialProvider]socialVerifier{
		domain.SocialGoogle: &memSocialVerifier{
			err: fmt.Errorf("invalid authorization code"),
		},
	}
	env := newSocialTestEnv(t, verifiers)
	ctx := context.Background()

	_, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "bad-code")
	if provErr == nil {
		t.Fatal("verifier error should propagate")
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestSocialLogin_MultipleProviders(t *testing.T) {
	verifiers := map[domain.SocialProvider]socialVerifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &SocialIdentity{
				Subject:       "google-sub-multi",
				Email:         "multi@example.com",
				EmailVerified: true,
			},
		},
		domain.SocialApple: &memSocialVerifier{
			identity: &SocialIdentity{
				Subject:       "apple-sub-multi",
				Email:         "multi@example.com",
				EmailVerified: true,
			},
		},
	}
	env := newSocialTestEnv(t, verifiers)
	ctx := context.Background()

	// Google login first.
	googleUser, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "google-code")
	if provErr != nil {
		t.Fatalf("Google SocialLogin: %v", provErr)
	}

	// Apple login with same email should link to same user.
	appleUser, _, provErr := env.provider.SocialLogin(ctx, domain.SocialApple, "apple-code")
	if provErr != nil {
		t.Fatalf("Apple SocialLogin: %v", provErr)
	}

	if appleUser.ID != googleUser.ID {
		t.Errorf("user ID = %q, want %q (same user, different providers)", appleUser.ID, googleUser.ID)
	}

	// Should have two social identities for this user.
	count := env.socialIDs.countForUser(googleUser.ID)
	if count != 2 {
		t.Errorf("social identity count = %d, want 2", count)
	}
}

func TestSocialLogin_DifferentEmails(t *testing.T) {
	verifier1 := &memSocialVerifier{
		identity: &SocialIdentity{
			Subject:       "google-sub-a",
			Email:         "usera@example.com",
			EmailVerified: true,
		},
	}
	verifier2 := &memSocialVerifier{
		identity: &SocialIdentity{
			Subject:       "google-sub-b",
			Email:         "userb@example.com",
			EmailVerified: true,
		},
	}

	env := newSocialTestEnv(t, map[domain.SocialProvider]socialVerifier{
		domain.SocialGoogle: verifier1,
	})
	ctx := context.Background()

	user1, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "code-a")
	if provErr != nil {
		t.Fatalf("first SocialLogin: %v", provErr)
	}

	// Swap verifier to return different identity.
	env.provider.socialVerifiers[domain.SocialGoogle] = verifier2

	user2, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "code-b")
	if provErr != nil {
		t.Fatalf("second SocialLogin: %v", provErr)
	}

	if user1.ID == user2.ID {
		t.Error("different emails from same provider should create separate users")
	}
}

func TestAppleClientSecretGeneration(t *testing.T) {
	// Generate a test ES256 key pair.
	privKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generating key: %v", err)
	}

	privDER, err := x509.MarshalPKCS8PrivateKey(privKey)
	if err != nil {
		t.Fatalf("marshalling PKCS8 key: %v", err)
	}
	privPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privDER})

	v := &appleVerifier{
		clientID:   "com.example.app",
		teamID:     "TEAMID123",
		keyID:      "KEYID456",
		privateKey: privKey,
	}

	secret, err := v.generateClientSecret()
	if err != nil {
		t.Fatalf("generateClientSecret: %v", err)
	}

	// Parse the JWT without verification to inspect claims and headers.
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	token, _, err := parser.ParseUnverified(secret, &jwt.RegisteredClaims{})
	if err != nil {
		t.Fatalf("parsing client secret JWT: %v", err)
	}

	// Verify header.
	if token.Method.Alg() != "ES256" {
		t.Errorf("alg = %q, want ES256", token.Method.Alg())
	}
	kid, ok := token.Header["kid"]
	if !ok || kid != "KEYID456" {
		t.Errorf("kid = %v, want KEYID456", kid)
	}

	// Verify claims.
	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok {
		t.Fatal("could not cast claims")
	}
	if claims.Issuer != "TEAMID123" {
		t.Errorf("iss = %q, want TEAMID123", claims.Issuer)
	}
	if claims.Subject != "com.example.app" {
		t.Errorf("sub = %q, want com.example.app", claims.Subject)
	}
	if len(claims.Audience) == 0 || claims.Audience[0] != "https://appleid.apple.com" {
		t.Errorf("aud = %v, want [https://appleid.apple.com]", claims.Audience)
	}
	if claims.ExpiresAt == nil {
		t.Fatal("exp should be set")
	}
	// Expiry should be ~5 minutes from now.
	expDelta := time.Until(claims.ExpiresAt.Time)
	if expDelta < 4*time.Minute || expDelta > 6*time.Minute {
		t.Errorf("exp delta = %v, want ~5m", expDelta)
	}

	// Verify the signature with the public key.
	_, err = jwt.Parse(secret, func(_ *jwt.Token) (interface{}, error) {
		return &privKey.PublicKey, nil
	})
	if err != nil {
		t.Fatalf("signature verification failed: %v", err)
	}

	_ = privPEM // ensure the PEM encoding works (used by newAppleVerifier)
}

func TestParseAppleEmailVerified(t *testing.T) {
	tests := []struct {
		name string
		raw  json.RawMessage
		want bool
	}{
		{"bool true", json.RawMessage(`true`), true},
		{"bool false", json.RawMessage(`false`), false},
		{"string true", json.RawMessage(`"true"`), true},
		{"string false", json.RawMessage(`"false"`), false},
		{"nil", nil, false},
		{"number", json.RawMessage(`1`), false},
		{"empty object", json.RawMessage(`{}`), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseAppleEmailVerified(tt.raw)
			if got != tt.want {
				t.Errorf("parseAppleEmailVerified(%s) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestSocialLogin_TokensAreValid(t *testing.T) {
	verifiers := map[domain.SocialProvider]socialVerifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &SocialIdentity{
				Subject:       "google-sub-valid",
				Email:         "valid@example.com",
				EmailVerified: true,
			},
		},
	}
	env := newSocialTestEnv(t, verifiers)
	ctx := context.Background()

	user, token, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "auth-code")
	if provErr != nil {
		t.Fatalf("SocialLogin: %v", provErr)
	}

	// Access token should pass validation and return the same user.
	validated, provErr := env.provider.ValidateToken(ctx, token.AccessToken)
	if provErr != nil {
		t.Fatalf("ValidateToken: %v", provErr)
	}
	if validated.ID != user.ID {
		t.Errorf("validated user ID = %q, want %q", validated.ID, user.ID)
	}

	// Refresh token should produce a new valid token pair.
	env.clock.Advance(time.Minute)
	newToken, provErr := env.provider.RefreshToken(ctx, token.RefreshToken)
	if provErr != nil {
		t.Fatalf("RefreshToken: %v", provErr)
	}
	if newToken.AccessToken == "" {
		t.Error("refreshed AccessToken should not be empty")
	}
}
