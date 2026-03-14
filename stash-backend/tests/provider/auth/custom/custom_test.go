package custom_test

import (
	"context"
	"testing"
	"time"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/provider/auth/custom"
)

func TestNameReturnsCustom(t *testing.T) {
	env := newTestEnv(t)
	if got := env.provider.Name(); got != "custom" {
		t.Errorf("Name() = %q, want %q", got, "custom")
	}
}

func TestSignupSuccess(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	user, tok, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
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

	user, tok, provErr := env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Login: %v", provErr)
	}

	if user.Email != "alice@example.com" {
		t.Errorf("Email = %q, want %q", user.Email, "alice@example.com")
	}
	if tok.AccessToken == "" {
		t.Error("AccessToken should not be empty")
	}
	if tok.RefreshToken == "" {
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
	if provErr.Message != custom.MsgInvalidCredentials {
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
	if provErr.Message != custom.MsgInvalidCredentials {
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

	token, provErr := env.provider.ForgotPassword(ctx, "nobody@example.com")
	if provErr != nil {
		t.Fatalf("ForgotPassword should silently succeed for unknown email: %v", provErr)
	}
	if token != "" {
		t.Errorf("token should be empty for unknown email, got %q", token)
	}
}

func TestForgotPasswordKnownEmail(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	token, provErr := env.provider.ForgotPassword(ctx, "alice@example.com")
	if provErr != nil {
		t.Fatalf("ForgotPassword: %v", provErr)
	}
	if token == "" {
		t.Error("token should not be empty for known email")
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

	_, provErr = env.provider.ForgotPassword(ctx, "alice@example.com")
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

	_, provErr = env.provider.ForgotPassword(ctx, "alice@example.com")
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

	_, provErr = env.provider.ForgotPassword(ctx, "alice@example.com")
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
