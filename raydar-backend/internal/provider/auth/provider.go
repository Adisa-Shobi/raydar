package auth

import (
	"context"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
)

type AuthProvider interface {
	Name() string

	// --- User Management ---

	Signup(ctx context.Context, name, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError)
	Login(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError)
	SocialLogin(ctx context.Context, provider domain.SocialProvider, code, idToken, name string, reactivate bool) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError)

	// --- Token Management ---

	ValidateToken(ctx context.Context, token string) (*domain.AuthUser, *domain.ProviderError)
	ValidateScopedToken(ctx context.Context, token string, scope string) (*domain.AuthUser, *domain.ProviderError)
	IssueScoped(ctx context.Context, userID, scope string, expiry time.Duration) (string, time.Time, *domain.ProviderError)
	RefreshToken(ctx context.Context, refreshToken string) (*domain.AuthToken, *domain.ProviderError)

	// --- Session Management ---

	Logout(ctx context.Context, token string) *domain.ProviderError
	// RevokeAllUserSessions invalidates every access + refresh token for the
	// user immediately. Called during account deletion.
	RevokeAllUserSessions(ctx context.Context, userID string) *domain.ProviderError
	// RevokeSocialGrants revokes any third-party OAuth grants held by the user
	// (currently Apple Sign In). Best-effort: provider failures are logged but
	// do not surface as an error. Called at hard-purge time.
	RevokeSocialGrants(ctx context.Context, userID string) *domain.ProviderError
	// Reactivate restores a pending-deletion account within the grace window.
	// Requires a valid password. Social-only accounts reactivate via SocialLogin with reactivate=true.
	// Idempotent: already-active accounts receive a fresh session after credential check.
	Reactivate(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError)

	// --- Password Management ---

	ForgotPassword(ctx context.Context, email string) (string, *domain.ProviderError)
	VerifyResetPIN(ctx context.Context, email, code string) (resetToken string, _ *domain.ProviderError)
	ResetPassword(ctx context.Context, userID, resetToken, newPassword string) (email string, _ *domain.ProviderError)

	// --- Email Verification ---

	RequestEmailVerification(ctx context.Context, userID string) (string, *domain.ProviderError)
	VerifyEmail(ctx context.Context, email, code string) *domain.ProviderError
	ResendEmailVerification(ctx context.Context, email string) (string, *domain.ProviderError)
}
