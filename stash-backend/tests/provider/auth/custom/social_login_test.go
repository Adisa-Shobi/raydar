package custom_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/provider/auth/custom"
	"github.com/shobi/stash-backend/internal/provider/auth/custom/password"
	"github.com/shobi/stash-backend/internal/provider/auth/custom/social"
	"github.com/shobi/stash-backend/internal/provider/auth/custom/token"
)

// ---------------------------------------------------------------------------
// Social test environment
// ---------------------------------------------------------------------------

type socialTestEnv struct {
	provider     *custom.CustomAuthProvider
	clock        *testClock
	users        *memUserRepo
	resets       *memResetStore
	tokenStore   *memTokenStore
	refreshStore *memRefreshStore
	socialIDs    *memSocialIdentityStore
}

func newSocialTestEnv(t *testing.T, verifiers map[domain.SocialProvider]social.Verifier) *socialTestEnv {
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
		Issuer:        "stash-test",
		Audience:      "stash-api-test",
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
	resets := newMemResetStore()
	socialIDs := newMemSocialIdentityStore()

	return &socialTestEnv{
		clock:        clock,
		users:        users,
		resets:       resets,
		tokenStore:   ts,
		refreshStore: rs,
		socialIDs:    socialIDs,
		provider: custom.NewWithDeps(custom.Deps{
			Hasher:          hasher,
			Tokens:          tokens,
			Refresh:         refresh,
			Users:           users,
			Resets:          resets,
			SocialVerifiers: verifiers,
			SocialIDs:       socialIDs,
		}),
	}
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestSocialLogin_NewUser(t *testing.T) {
	verifiers := map[domain.SocialProvider]social.Verifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &social.Identity{
				Subject:       "google-sub-123",
				Email:         "alice@example.com",
				EmailVerified: true,
			},
		},
	}
	env := newSocialTestEnv(t, verifiers)
	ctx := context.Background()

	user, tok, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "auth-code")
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
	if tok.AccessToken == "" {
		t.Error("AccessToken should not be empty")
	}
	if tok.RefreshToken == "" {
		t.Error("RefreshToken should not be empty")
	}
	if tok.TokenType != "Bearer" {
		t.Errorf("TokenType = %q, want %q", tok.TokenType, "Bearer")
	}
}

func TestSocialLogin_AccountLinking(t *testing.T) {
	verifiers := map[domain.SocialProvider]social.Verifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &social.Identity{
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
	verifiers := map[domain.SocialProvider]social.Verifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &social.Identity{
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
	verifiers := map[domain.SocialProvider]social.Verifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &social.Identity{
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
	env := newSocialTestEnv(t, map[domain.SocialProvider]social.Verifier{})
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
	verifiers := map[domain.SocialProvider]social.Verifier{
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
	verifiers := map[domain.SocialProvider]social.Verifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &social.Identity{
				Subject:       "google-sub-multi",
				Email:         "multi@example.com",
				EmailVerified: true,
			},
		},
		domain.SocialApple: &memSocialVerifier{
			identity: &social.Identity{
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
	verifier := &memSocialVerifier{
		identity: &social.Identity{
			Subject:       "google-sub-a",
			Email:         "usera@example.com",
			EmailVerified: true,
		},
	}

	env := newSocialTestEnv(t, map[domain.SocialProvider]social.Verifier{
		domain.SocialGoogle: verifier,
	})
	ctx := context.Background()

	user1, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "code-a")
	if provErr != nil {
		t.Fatalf("first SocialLogin: %v", provErr)
	}

	// Swap verifier identity to return different user.
	verifier.identity = &social.Identity{
		Subject:       "google-sub-b",
		Email:         "userb@example.com",
		EmailVerified: true,
	}

	user2, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "code-b")
	if provErr != nil {
		t.Fatalf("second SocialLogin: %v", provErr)
	}

	if user1.ID == user2.ID {
		t.Error("different emails from same provider should create separate users")
	}
}

func TestSocialLogin_TokensAreValid(t *testing.T) {
	verifiers := map[domain.SocialProvider]social.Verifier{
		domain.SocialGoogle: &memSocialVerifier{
			identity: &social.Identity{
				Subject:       "google-sub-valid",
				Email:         "valid@example.com",
				EmailVerified: true,
			},
		},
	}
	env := newSocialTestEnv(t, verifiers)
	ctx := context.Background()

	user, tok, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "auth-code")
	if provErr != nil {
		t.Fatalf("SocialLogin: %v", provErr)
	}

	// Access token should pass validation and return the same user.
	validated, provErr := env.provider.ValidateToken(ctx, tok.AccessToken)
	if provErr != nil {
		t.Fatalf("ValidateToken: %v", provErr)
	}
	if validated.ID != user.ID {
		t.Errorf("validated user ID = %q, want %q", validated.ID, user.ID)
	}

	// Refresh token should produce a new valid token pair.
	env.clock.Advance(time.Minute)
	newToken, provErr := env.provider.RefreshToken(ctx, tok.RefreshToken)
	if provErr != nil {
		t.Fatalf("RefreshToken: %v", provErr)
	}
	if newToken.AccessToken == "" {
		t.Error("refreshed AccessToken should not be empty")
	}
}
