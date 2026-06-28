package custom_test

import (
	"context"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/otp"
)

// signupAndVerify creates a user and verifies their email, returning the signup user.
func signupAndVerify(t *testing.T, env *testEnv, ctx context.Context, email, password string) *domain.AuthUser {
	t.Helper()
	user, _, provErr := env.provider.Signup(ctx, "Test User", email, password)
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}
	_, provErr = env.provider.RequestEmailVerification(ctx, user.ID)
	if provErr != nil {
		t.Fatalf("RequestEmailVerification: %v", provErr)
	}
	code := env.otpStore.extractUnusedCode(t, otp.PurposeEmailVerification)
	if provErr := env.provider.VerifyEmail(ctx, email, code); provErr != nil {
		t.Fatalf("VerifyEmail: %v", provErr)
	}
	return user
}

func TestNameReturnsCustom(t *testing.T) {
	env := newTestEnv(t)
	if got := env.provider.Name(); got != "custom" {
		t.Errorf("Name() = %q, want %q", got, "custom")
	}
}

func TestSignupSuccess(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	user, tok, provErr := env.provider.Signup(ctx, "Test User", "alice@example.com", "strongpass123")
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
	if user.EmailVerified {
		t.Error("EmailVerified should be false after signup")
	}
	if tok != nil {
		t.Errorf("token should be nil after signup, got %+v", tok)
	}
}

func TestSignupDuplicateEmail(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "Test User", "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("first Signup: %v", provErr)
	}

	_, _, provErr = env.provider.Signup(ctx, "Test User", "alice@example.com", "anotherpass456")
	if provErr == nil {
		t.Fatal("duplicate email should fail")
		return
	}
	if provErr.Kind != domain.ErrInternal {
		t.Errorf("Kind = %v, want ErrInternal (opaque error)", provErr.Kind)
	}
}

func TestSignupWeakPassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "Test User", "alice@example.com", "short")
	if provErr == nil {
		t.Fatal("weak password should fail")
		return
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}

func TestLoginSuccess(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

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

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	_, _, provErr := env.provider.Login(ctx, "alice@example.com", "wrongpassword")
	if provErr == nil {
		t.Fatal("wrong password should fail")
		return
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

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	_, _, wrongPass := env.provider.Login(ctx, "alice@example.com", "wrongpassword")
	_, _, unknownEmail := env.provider.Login(ctx, "nobody@example.com", "anypassword")

	if wrongPass == nil || unknownEmail == nil {
		t.Fatal("both should fail")
		return
	}
	if wrongPass.Kind != unknownEmail.Kind {
		t.Errorf("Kind mismatch: wrong=%v unknown=%v", wrongPass.Kind, unknownEmail.Kind)
	}
	if wrongPass.Message != unknownEmail.Message {
		t.Errorf("Message mismatch: wrong=%q unknown=%q", wrongPass.Message, unknownEmail.Message)
	}
}

func TestLoginEmailNotVerified(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "Test User", "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	_, _, provErr = env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr == nil {
		t.Fatal("login without verified email should fail")
		return
	}
	if provErr.Kind != domain.ErrAuthorization {
		t.Errorf("Kind = %v, want ErrAuthorization", provErr.Kind)
	}
	if provErr.Message != custom.MsgEmailNotVerified {
		t.Errorf("Message = %q, want %q", provErr.Message, custom.MsgEmailNotVerified)
	}
}

func TestLoginSocialOnlyAccount(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	env.users.addSocialUser("social@example.com")

	_, _, provErr := env.provider.Login(ctx, "social@example.com", "anypassword")
	if provErr == nil {
		t.Fatal("social-only account login with password should fail")
		return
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

	signupUser := signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	_, loginToken, provErr := env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Login: %v", provErr)
	}

	validatedUser, provErr := env.provider.ValidateToken(ctx, loginToken.AccessToken)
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

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	_, loginToken, provErr := env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Login: %v", provErr)
	}

	env.clock.Advance(20 * time.Minute)

	_, provErr = env.provider.ValidateToken(ctx, loginToken.AccessToken)
	if provErr == nil {
		t.Fatal("expired token should be rejected")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestValidateRevokedToken(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	_, loginToken, provErr := env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Login: %v", provErr)
	}

	if err := env.provider.Logout(ctx, loginToken.AccessToken); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	_, provErr = env.provider.ValidateToken(ctx, loginToken.AccessToken)
	if provErr == nil {
		t.Fatal("revoked token should be rejected")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestRefreshTokenRotation(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	_, loginToken, provErr := env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Login: %v", provErr)
	}

	env.clock.Advance(time.Minute)

	newToken, provErr := env.provider.RefreshToken(ctx, loginToken.RefreshToken)
	if provErr != nil {
		t.Fatalf("RefreshToken: %v", provErr)
	}

	if newToken.AccessToken == "" {
		t.Error("new AccessToken should not be empty")
	}
	if newToken.RefreshToken == "" {
		t.Error("new RefreshToken should not be empty")
	}
	if newToken.RefreshToken == loginToken.RefreshToken {
		t.Error("new RefreshToken should differ from original")
	}
	if newToken.TokenType != "Bearer" {
		t.Errorf("TokenType = %q, want %q", newToken.TokenType, "Bearer")
	}
}

func TestRefreshTokenReuseDetection(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	_, loginToken, provErr := env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Login: %v", provErr)
	}

	env.clock.Advance(time.Minute)

	_, provErr = env.provider.RefreshToken(ctx, loginToken.RefreshToken)
	if provErr != nil {
		t.Fatalf("first RefreshToken: %v", provErr)
	}

	env.clock.Advance(time.Minute)

	_, provErr = env.provider.RefreshToken(ctx, loginToken.RefreshToken)
	if provErr == nil {
		t.Fatal("reuse of old refresh token should fail")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestLogoutRevokesTokens(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	_, loginToken, provErr := env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Login: %v", provErr)
	}

	if err := env.provider.Logout(ctx, loginToken.AccessToken); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	_, provErr = env.provider.ValidateToken(ctx, loginToken.AccessToken)
	if provErr == nil {
		t.Error("access token should be revoked after logout")
	}

	_, provErr = env.provider.RefreshToken(ctx, loginToken.RefreshToken)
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

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	resetCode, provErr := env.provider.ForgotPassword(ctx, "alice@example.com")
	if provErr != nil {
		t.Fatalf("ForgotPassword: %v", provErr)
	}
	if resetCode == "" {
		t.Error("code should not be empty for known email")
	}

	count := env.otpStore.countByPurpose(otp.PurposePasswordReset)
	if count == 0 {
		t.Error("expected an OTP code to be created")
	}
}

// verifyResetPIN is a helper that runs the forgot-password + verify-reset-pin flow,
// returning the scoped reset JWT and the user for use in ResetPassword.
func verifyResetPIN(t *testing.T, env *testEnv, ctx context.Context, email string) string {
	t.Helper()
	_, provErr := env.provider.ForgotPassword(ctx, email)
	if provErr != nil {
		t.Fatalf("ForgotPassword: %v", provErr)
	}
	resetCode := env.otpStore.extractUnusedCode(t, otp.PurposePasswordReset)
	resetToken, provErr := env.provider.VerifyResetPIN(ctx, email, resetCode)
	if provErr != nil {
		t.Fatalf("VerifyResetPIN: %v", provErr)
	}
	if resetToken == "" {
		t.Fatal("VerifyResetPIN returned empty token")
		return ""
	}
	return resetToken
}

func TestVerifyResetPINSuccess(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")
	resetToken := verifyResetPIN(t, env, ctx, "alice@example.com")

	// The reset token should NOT work as a regular session token.
	_, provErr := env.provider.ValidateToken(ctx, resetToken)
	if provErr == nil {
		t.Error("scoped reset token should be rejected by ValidateToken")
	}
	if provErr != nil && provErr.Kind != domain.ErrAuthorization {
		t.Errorf("Kind = %v, want ErrAuthorization (scoped token rejection must be distinguishable from auth failures)", provErr.Kind)
	}

	// But it should work for ValidateScopedToken.
	user, provErr := env.provider.ValidateScopedToken(ctx, resetToken, "password_reset")
	if provErr != nil {
		t.Fatalf("ValidateScopedToken: %v", provErr)
	}
	if user.Email != "alice@example.com" {
		t.Errorf("Email = %q, want %q", user.Email, "alice@example.com")
	}
}

func TestVerifyResetPINInvalidCode(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	_, provErr := env.provider.ForgotPassword(ctx, "alice@example.com")
	if provErr != nil {
		t.Fatalf("ForgotPassword: %v", provErr)
	}

	_, provErr = env.provider.VerifyResetPIN(ctx, "alice@example.com", "000000")
	if provErr == nil {
		t.Fatal("invalid code should fail")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
	if provErr.Message != "invalid or expired code" {
		t.Errorf("Message = %q, want %q", provErr.Message, "invalid or expired code")
	}
}

func TestResetPassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	user := signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	_, loginToken, provErr := env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Login: %v", provErr)
	}

	resetToken := verifyResetPIN(t, env, ctx, "alice@example.com")

	env.clock.Advance(time.Second)

	email, provErr := env.provider.ResetPassword(ctx, user.ID, resetToken, "newstrongpass456")
	if provErr != nil {
		t.Fatalf("ResetPassword: %v", provErr)
	}
	if email != "alice@example.com" {
		t.Errorf("returned email = %q, want %q", email, "alice@example.com")
	}

	env.clock.Advance(time.Second)
	_, provErr = env.provider.ValidateToken(ctx, loginToken.AccessToken)
	if provErr == nil {
		t.Error("old access token should be revoked after password reset")
	}

	env.clock.Advance(time.Second)
	_, _, provErr = env.provider.Login(ctx, "alice@example.com", "newstrongpass456")
	if provErr != nil {
		t.Fatalf("Login with new password: %v", provErr)
	}

	_, _, provErr = env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr == nil {
		t.Error("login with old password should fail after reset")
	}
}

func TestResetPasswordExpiredToken(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	_, provErr := env.provider.ForgotPassword(ctx, "alice@example.com")
	if provErr != nil {
		t.Fatalf("ForgotPassword: %v", provErr)
	}

	resetCode := env.otpStore.extractUnusedCode(t, otp.PurposePasswordReset)

	env.otpStore.mu.Lock()
	for _, r := range env.otpStore.records {
		if r.purpose == otp.PurposePasswordReset {
			r.expiresAt = time.Now().Add(-time.Hour)
		}
	}
	env.otpStore.mu.Unlock()

	_, provErr = env.provider.VerifyResetPIN(ctx, "alice@example.com", resetCode)
	if provErr == nil {
		t.Fatal("expired reset code should fail")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestResetPasswordWeakNewPassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	user := signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	resetToken := verifyResetPIN(t, env, ctx, "alice@example.com")

	_, provErr := env.provider.ResetPassword(ctx, user.ID, resetToken, "short")
	if provErr == nil {
		t.Fatal("weak new password should fail")
		return
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}

func TestResetPasswordRejectsSamePassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	user := signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	resetToken := verifyResetPIN(t, env, ctx, "alice@example.com")

	_, provErr := env.provider.ResetPassword(ctx, user.ID, resetToken, "strongpass123")
	if provErr == nil {
		t.Fatal("reusing the same password should fail")
		return
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
	if provErr.Message != "new password must be different from current password" {
		t.Errorf("Message = %q, want %q", provErr.Message, "new password must be different from current password")
	}
}

func TestVerifyEmailSuccess(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	user, _, provErr := env.provider.Signup(ctx, "Test User", "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	_, provErr = env.provider.RequestEmailVerification(ctx, user.ID)
	if provErr != nil {
		t.Fatalf("RequestEmailVerification: %v", provErr)
	}

	code := env.otpStore.extractUnusedCode(t, otp.PurposeEmailVerification)
	provErr = env.provider.VerifyEmail(ctx, "alice@example.com", code)
	if provErr != nil {
		t.Fatalf("VerifyEmail: %v", provErr)
	}

	_, _, provErr = env.provider.Login(ctx, "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Login after verification should succeed: %v", provErr)
	}
}

func TestVerifyEmailInvalidCode(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	provErr := env.provider.VerifyEmail(ctx, "nobody@example.com", "000000")
	if provErr == nil {
		t.Fatal("invalid code should fail")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestResendEmailVerification(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Signup(ctx, "Test User", "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	code, provErr := env.provider.ResendEmailVerification(ctx, "alice@example.com")
	if provErr != nil {
		t.Fatalf("ResendEmailVerification: %v", provErr)
	}
	if code == "" {
		t.Error("expected a new verification code")
	}
}

func TestResendEmailVerificationUnknownEmail(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	code, provErr := env.provider.ResendEmailVerification(ctx, "nobody@example.com")
	if provErr != nil {
		t.Fatalf("should not error: %v", provErr)
	}
	if code != "" {
		t.Errorf("code should be empty for unknown email, got %q", code)
	}
}

func TestResendEmailVerificationAlreadyVerified(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	signupAndVerify(t, env, ctx, "alice@example.com", "strongpass123")

	code, provErr := env.provider.ResendEmailVerification(ctx, "alice@example.com")
	if provErr != nil {
		t.Fatalf("should not error: %v", provErr)
	}
	if code != "" {
		t.Errorf("code should be empty for already verified email, got %q", code)
	}
}

func TestLogoutInvalidToken(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	provErr := env.provider.Logout(ctx, "not-a-valid-token")
	if provErr == nil {
		t.Fatal("Logout with invalid token should fail")
		return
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
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestSocialLoginUnconfiguredProvider(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.SocialLogin(ctx, domain.SocialGoogle, "some-code", "", "", false)
	if provErr == nil {
		t.Fatal("SocialLogin with unconfigured provider should return error")
		return
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}

func TestVerifyEmailBruteForceLocksOut(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	user, _, provErr := env.provider.Signup(ctx, "Test User", "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	_, provErr = env.provider.RequestEmailVerification(ctx, user.ID)
	if provErr != nil {
		t.Fatalf("RequestEmailVerification: %v", provErr)
	}

	correctCode := env.otpStore.extractUnusedCode(t, otp.PurposeEmailVerification)

	// Exhaust all attempts with wrong codes.
	for i := 0; i < otp.MaxAttempts; i++ {
		provErr = env.provider.VerifyEmail(ctx, "alice@example.com", "000000")
		if provErr == nil {
			t.Fatalf("attempt %d: wrong code should fail", i+1)
		}
	}

	// Correct code should also fail — code was auto-invalidated after max attempts.
	provErr = env.provider.VerifyEmail(ctx, "alice@example.com", correctCode)
	if provErr == nil {
		t.Fatal("correct code after lockout should fail")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}

	// Resend gives a new code that works.
	newCode, provErr := env.provider.ResendEmailVerification(ctx, "alice@example.com")
	if provErr != nil {
		t.Fatalf("ResendEmailVerification: %v", provErr)
	}
	if newCode == "" {
		t.Fatal("expected a new verification code")
		return
	}

	provErr = env.provider.VerifyEmail(ctx, "alice@example.com", newCode)
	if provErr != nil {
		t.Fatalf("VerifyEmail with new code should succeed: %v", provErr)
	}
}
