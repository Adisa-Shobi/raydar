package custom

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/shobi/stash-backend/internal/core/config"
	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/provider/auth"
)

const resetTokenExpiry = time.Hour

// Compile-time interface check.
var _ auth.AuthProvider = (*CustomAuthProvider)(nil)

// CustomAuthProvider implements auth.AuthProvider using Argon2id password
// hashing, ES256 JWT access tokens, and refresh token rotation.
type CustomAuthProvider struct {
	hasher          *PasswordHasher
	tokens          *TokenManager
	refresh         *RefreshManager
	users           userRepository
	resets          resetStore
	socialVerifiers map[domain.SocialProvider]socialVerifier
	socialIDs       socialIdentityStore
}

// New constructs a CustomAuthProvider, wiring together all sub-dependencies
// from the supplied configuration, Postgres pool, and Redis client.
func New(ctx context.Context, cfg config.AuthConfig, db *pgxpool.Pool, rdb *redis.Client) (*CustomAuthProvider, error) {
	hasher, err := NewPasswordHasher([]byte(cfg.PasswordPepper), Argon2Params{
		Memory:      cfg.Argon2Memory,
		Iterations:  cfg.Argon2Iterations,
		Parallelism: cfg.Argon2Parallelism,
	})
	if err != nil {
		return nil, fmt.Errorf("creating password hasher: %w", err)
	}

	tokenStore := newRedisTokenStore(rdb)
	tokens, err := NewTokenManager(TokenManagerConfig{
		PrivateKeyPEM: cfg.JWTPrivateKey,
		PublicKeyPEM:  cfg.JWTPublicKey,
		Issuer:        cfg.Issuer,
		Audience:      cfg.Audience,
		AccessExpiry:  cfg.AccessTokenExpiry,
	}, tokenStore)
	if err != nil {
		return nil, fmt.Errorf("creating token manager: %w", err)
	}

	refreshStore := newPgRefreshStore(db)
	refresh := NewRefreshManager(RefreshManagerConfig{
		Expiry: cfg.RefreshTokenExpiry,
	}, refreshStore)

	verifiers := make(map[domain.SocialProvider]socialVerifier)

	if cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "" {
		gv, err := newGoogleVerifier(ctx, cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRedirectURL)
		if err != nil {
			return nil, fmt.Errorf("creating google verifier: %w", err)
		}
		verifiers[domain.SocialGoogle] = gv
	}

	if cfg.AppleClientID != "" && cfg.AppleTeamID != "" && cfg.AppleKeyID != "" && cfg.ApplePrivateKey != "" {
		av, err := newAppleVerifier(ctx, cfg.AppleClientID, cfg.AppleTeamID, cfg.AppleKeyID, cfg.ApplePrivateKey, cfg.AppleRedirectURL)
		if err != nil {
			return nil, fmt.Errorf("creating apple verifier: %w", err)
		}
		verifiers[domain.SocialApple] = av
	}

	return &CustomAuthProvider{
		hasher:          hasher,
		tokens:          tokens,
		refresh:         refresh,
		users:           newPgUserRepo(db),
		resets:          newPgResetStore(db),
		socialVerifiers: verifiers,
		socialIDs:       newPgSocialIdentityStore(db),
	}, nil
}

func (p *CustomAuthProvider) Name() string { return ProviderName }

func (p *CustomAuthProvider) Signup(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	if err := ValidatePassword(password); err != nil {
		return nil, nil, domain.NewValidationError(ProviderName, "Signup", err.Error(), err)
	}

	existing, err := p.users.findByEmail(ctx, email)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "Signup", err)
	}
	if existing != nil {
		return nil, nil, ErrSignupFailed(fmt.Errorf("duplicate email"))
	}

	hash, err := p.hasher.Hash(password)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "Signup", err)
	}

	userID, err := p.users.insert(ctx, email, hash)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "Signup", err)
	}

	authToken, provErr := p.issueTokenPair(ctx, userID)
	if provErr != nil {
		return nil, nil, provErr
	}

	user := &domain.AuthUser{
		ID:       userID,
		Email:    email,
		Provider: ProviderName,
	}

	return user, authToken, nil
}

func (p *CustomAuthProvider) Login(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	u, err := p.users.findByEmail(ctx, email)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "Login", err)
	}

	if u == nil {
		p.hasher.CompareDummy(password)
		return nil, nil, ErrInvalidCredentials(fmt.Errorf("user not found"))
	}

	if u.PasswordHash == nil {
		p.hasher.CompareDummy(password)
		return nil, nil, ErrInvalidCredentials(fmt.Errorf("social-only account"))
	}

	match, err := p.hasher.Compare(password, *u.PasswordHash)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "Login", err)
	}
	if !match {
		return nil, nil, ErrInvalidCredentials(fmt.Errorf("wrong password"))
	}

	authToken, provErr := p.issueTokenPair(ctx, u.ID)
	if provErr != nil {
		return nil, nil, provErr
	}

	user := &domain.AuthUser{
		ID:        u.ID,
		Email:     u.Email,
		Provider:  ProviderName,
		CreatedAt: u.CreatedAt,
	}

	return user, authToken, nil
}

func (p *CustomAuthProvider) SocialLogin(ctx context.Context, provider domain.SocialProvider, code string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	verifier, ok := p.socialVerifiers[provider]
	if !ok {
		return nil, nil, domain.NewValidationError(ProviderName, "SocialLogin", fmt.Sprintf("social provider %q is not configured", provider), nil)
	}

	identity, err := verifier.Verify(ctx, code)
	if err != nil {
		return nil, nil, domain.NewAuthenticationError(ProviderName, "SocialLogin", err)
	}

	if !identity.EmailVerified {
		return nil, nil, domain.NewValidationError(ProviderName, "SocialLogin", "email address is not verified", nil)
	}

	providerStr := string(provider)
	var userID string

	// 1. Check if this social identity already exists (returning user).
	existing, err := p.socialIDs.findByProviderSubject(ctx, providerStr, identity.Subject)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", err)
	}

	if existing != nil {
		userID = existing.UserID
	} else {
		// 2. Check if user with this email exists (account linking).
		u, err := p.users.findByEmail(ctx, identity.Email)
		if err != nil {
			return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", err)
		}

		if u != nil {
			userID = u.ID
		} else {
			// 3. Create new user.
			id, err := p.users.insertSocialUser(ctx, identity.Email, providerStr, identity.Subject)
			if err != nil {
				return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", err)
			}
			userID = id
		}

		// Persist the social identity link.
		if err := p.socialIDs.insert(ctx, userID, providerStr, identity.Subject); err != nil {
			return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", err)
		}
	}

	authToken, provErr := p.issueTokenPair(ctx, userID)
	if provErr != nil {
		return nil, nil, provErr
	}

	return &domain.AuthUser{
		ID:            userID,
		Email:         identity.Email,
		Provider:      providerStr,
		EmailVerified: true,
	}, authToken, nil
}

func (p *CustomAuthProvider) ValidateToken(ctx context.Context, token string) (*domain.AuthUser, *domain.ProviderError) {
	claims, err := p.tokens.Validate(ctx, token)
	if err != nil {
		return nil, domain.NewAuthenticationError(ProviderName, "ValidateToken", err)
	}

	u, err := p.users.findByID(ctx, claims.Subject)
	if err != nil {
		return nil, domain.NewInternalError(ProviderName, "ValidateToken", err)
	}
	if u == nil {
		return nil, domain.NewAuthenticationError(ProviderName, "ValidateToken", fmt.Errorf("user not found"))
	}

	return &domain.AuthUser{
		ID:        u.ID,
		Email:     u.Email,
		Provider:  ProviderName,
		CreatedAt: u.CreatedAt,
	}, nil
}

func (p *CustomAuthProvider) RefreshToken(ctx context.Context, refreshToken string) (*domain.AuthToken, *domain.ProviderError) {
	result, userID, err := p.refresh.Rotate(ctx, refreshToken)
	if err != nil {
		return nil, domain.NewAuthenticationError(ProviderName, "RefreshToken", err)
	}

	accessToken, expiresAt, err := p.tokens.Issue(ctx, userID)
	if err != nil {
		return nil, domain.NewInternalError(ProviderName, "RefreshToken", err)
	}

	return &domain.AuthToken{
		AccessToken:  accessToken,
		RefreshToken: result.RawToken,
		ExpiresAt:    expiresAt,
		TokenType:    "Bearer",
	}, nil
}

func (p *CustomAuthProvider) Logout(ctx context.Context, token string) *domain.ProviderError {
	claims, err := p.tokens.Validate(ctx, token)
	if err != nil {
		return domain.NewAuthenticationError(ProviderName, "Logout", err)
	}

	if err := p.tokens.Revoke(ctx, token); err != nil {
		return domain.NewInternalError(ProviderName, "Logout", err)
	}

	if err := p.refresh.RevokeAllForUser(ctx, claims.Subject); err != nil {
		return domain.NewInternalError(ProviderName, "Logout", err)
	}

	return nil
}

func (p *CustomAuthProvider) ForgotPassword(ctx context.Context, email string) *domain.ProviderError {
	u, err := p.users.findByEmail(ctx, email)
	if err != nil {
		return domain.NewInternalError(ProviderName, "ForgotPassword", err)
	}

	// Silently succeed if user not found (enumeration protection).
	if u == nil {
		return nil
	}

	_, err = p.resets.issue(ctx, u.ID, resetTokenExpiry)
	if err != nil {
		return domain.NewInternalError(ProviderName, "ForgotPassword", err)
	}

	return nil
}

func (p *CustomAuthProvider) ResetPassword(ctx context.Context, resetToken, newPassword string) *domain.ProviderError {
	if err := ValidatePassword(newPassword); err != nil {
		return domain.NewValidationError(ProviderName, "ResetPassword", err.Error(), err)
	}

	userID, err := p.resets.consume(ctx, resetToken)
	if err != nil {
		return domain.NewAuthenticationError(ProviderName, "ResetPassword", err)
	}

	hash, err := p.hasher.Hash(newPassword)
	if err != nil {
		return domain.NewInternalError(ProviderName, "ResetPassword", err)
	}

	if err := p.users.updatePasswordHash(ctx, userID, hash); err != nil {
		return domain.NewInternalError(ProviderName, "ResetPassword", err)
	}

	// Revoke all existing tokens (access + refresh) so the user must re-login.
	if err := p.tokens.RevokeAllForUser(ctx, userID); err != nil {
		return domain.NewInternalError(ProviderName, "ResetPassword", err)
	}
	if err := p.refresh.RevokeAllForUser(ctx, userID); err != nil {
		return domain.NewInternalError(ProviderName, "ResetPassword", err)
	}

	return nil
}

// issueTokenPair creates a new access + refresh token pair for the given user.
func (p *CustomAuthProvider) issueTokenPair(ctx context.Context, userID string) (*domain.AuthToken, *domain.ProviderError) {
	accessToken, expiresAt, err := p.tokens.Issue(ctx, userID)
	if err != nil {
		return nil, domain.NewInternalError(ProviderName, "issueTokenPair", err)
	}

	refreshResult, err := p.refresh.Issue(ctx, userID)
	if err != nil {
		return nil, domain.NewInternalError(ProviderName, "issueTokenPair", err)
	}

	return &domain.AuthToken{
		AccessToken:  accessToken,
		RefreshToken: refreshResult.RawToken,
		ExpiresAt:    expiresAt,
		TokenType:    "Bearer",
	}, nil
}
