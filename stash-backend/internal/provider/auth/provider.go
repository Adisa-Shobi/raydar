package auth

import (
	"context"

	"github.com/shobi/stash-backend/internal/domain"
)

// AuthProvider defines the contract for the authentication module.
// Implementation: custom (Argon2id + ES256 JWT + refresh token rotation).
// The interface exists for testability and clean service-layer decoupling,
// not for swappable external providers.
type AuthProvider interface {
	// Name returns the unique identifier for this provider ("custom").
	Name() string

	// --- User Management ---

	// Signup creates a new user account with email and password.
	Signup(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError)

	// Login authenticates a user with email and password.
	Login(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError)

	// SocialLogin completes a social login flow by exchanging an authorization
	// code for an ID token, validating the token, and returning the user.
	SocialLogin(ctx context.Context, provider domain.SocialProvider, code string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError)

	// --- Token Management ---

	// ValidateToken verifies a JWT and returns the associated user.
	ValidateToken(ctx context.Context, token string) (*domain.AuthUser, *domain.ProviderError)

	// RefreshToken exchanges a refresh token for a new access/refresh token pair.
	RefreshToken(ctx context.Context, refreshToken string) (*domain.AuthToken, *domain.ProviderError)

	// --- Session Management ---

	// Logout invalidates the user's current session.
	Logout(ctx context.Context, token string) *domain.ProviderError

	// --- Password Management ---

	// ForgotPassword initiates a password reset flow for the given email.
	// Returns the raw reset token (empty string if user not found, for enumeration protection).
	ForgotPassword(ctx context.Context, email string) (string, *domain.ProviderError)

	// ResetPassword resets the user's password using a reset token.
	ResetPassword(ctx context.Context, resetToken, newPassword string) *domain.ProviderError
}
