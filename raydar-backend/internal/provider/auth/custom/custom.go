package custom

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/core/crypto"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/auth"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/otp"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/password"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/social"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/token"
	"github.com/shobi/raydar-backend/internal/repository/user"
)

const (
	resetTokenExpiry       = 10 * time.Minute
	verificationCodeExpiry = 10 * time.Minute
)

var _ auth.AuthProvider = (*CustomAuthProvider)(nil)

type UserStore interface {
	FindByEmail(ctx context.Context, email string) (*user.User, error)
	FindByID(ctx context.Context, id string) (*user.User, error)
	Insert(ctx context.Context, name, email, passwordHash string) (string, error)
	InsertSocialUser(ctx context.Context, name, email, provider, providerID string) (string, error)
	UpdatePasswordHash(ctx context.Context, userID, hash string) error
	SetEmailVerified(ctx context.Context, userID string, verified bool) error
	Reactivate(ctx context.Context, userID string) error
}

type CustomAuthProvider struct {
	hasher             *password.Hasher
	tokens             *token.Manager
	refresh            *token.RefreshManager
	users              UserStore
	otp                otp.Store
	socialVerifiers    map[domain.SocialProvider]social.Verifier
	socialIDs          social.IdentityStore
	now                func() time.Time
	timingFloor        time.Duration // 0 = disabled; set via Deps.TimingFloor
	resetSessionExpiry time.Duration
	// nil when the OAuth encryption key is unconfigured; Apple token revocation is a no-op.
	enc crypto.Encryptor
}

type Deps struct {
	Hasher             *password.Hasher
	Tokens             *token.Manager
	Refresh            *token.RefreshManager
	Users              UserStore
	OTP                otp.Store
	SocialVerifiers    map[domain.SocialProvider]social.Verifier
	SocialIDs          social.IdentityStore
	NowFunc            func() time.Time // defaults to time.Now; override in tests
	TimingFloor        time.Duration    // 0 = no floor (disabled); set to 200ms in production
	ResetSessionExpiry time.Duration    // 0 = defaults to 5m
}

func NewWithDeps(deps Deps) *CustomAuthProvider {
	nowFn := deps.NowFunc
	if nowFn == nil {
		nowFn = time.Now
	}
	resetExpiry := deps.ResetSessionExpiry
	if resetExpiry == 0 {
		resetExpiry = 5 * time.Minute
	}
	return &CustomAuthProvider{
		hasher:             deps.Hasher,
		tokens:             deps.Tokens,
		refresh:            deps.Refresh,
		users:              deps.Users,
		otp:                deps.OTP,
		socialVerifiers:    deps.SocialVerifiers,
		socialIDs:          deps.SocialIDs,
		now:                nowFn,
		timingFloor:        deps.TimingFloor,
		resetSessionExpiry: resetExpiry,
	}
}

func New(ctx context.Context, cfg config.AuthConfig, db *pgxpool.Pool, rdb *redis.Client) (*CustomAuthProvider, error) {
	hasher, err := password.NewHasher([]byte(cfg.PasswordPepper), password.Argon2Params{
		Memory:      cfg.Argon2Memory,
		Iterations:  cfg.Argon2Iterations,
		Parallelism: cfg.Argon2Parallelism,
	})
	if err != nil {
		return nil, fmt.Errorf("creating password hasher: %w", err)
	}

	tokenStore := token.NewRedisStore(rdb, cfg.AccessTokenExpiry)
	tokens, err := token.NewManager(token.ManagerConfig{
		PrivateKeyPEM: cfg.JWTPrivateKey,
		PublicKeyPEM:  cfg.JWTPublicKey,
		Issuer:        cfg.Issuer,
		Audience:      cfg.Audience,
		AccessExpiry:  cfg.AccessTokenExpiry,
	}, tokenStore)
	if err != nil {
		return nil, fmt.Errorf("creating token manager: %w", err)
	}

	refreshStore := token.NewPgRefreshStore(db)
	refresh := token.NewRefreshManager(token.RefreshManagerConfig{
		Expiry: cfg.RefreshTokenExpiry,
	}, refreshStore)

	verifiers := make(map[domain.SocialProvider]social.Verifier)

	if cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "" {
		gv, err := social.NewGoogleVerifier(ctx, cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRedirectURL)
		if err != nil {
			return nil, fmt.Errorf("creating google verifier: %w", err)
		}
		verifiers[domain.SocialGoogle] = gv
	}

	if len(cfg.AppleClientIDs) > 0 && cfg.AppleTeamID != "" && cfg.AppleKeyID != "" && cfg.ApplePrivateKey != "" {
		av, err := social.NewAppleVerifier(ctx, cfg.AppleClientIDs, cfg.AppleTeamID, cfg.AppleKeyID, cfg.ApplePrivateKey, cfg.AppleRedirectURL)
		if err != nil {
			return nil, fmt.Errorf("creating apple verifier: %w", err)
		}
		verifiers[domain.SocialApple] = av
	}

	return NewWithDeps(Deps{
		Hasher:             hasher,
		Tokens:             tokens,
		Refresh:            refresh,
		Users:              user.NewPgRepository(db),
		OTP:                otp.NewPgStore(db),
		SocialVerifiers:    verifiers,
		SocialIDs:          social.NewPgIdentityStore(db),
		TimingFloor:        cfg.TimingFloor,
		ResetSessionExpiry: cfg.PasswordResetTokenExpiry,
	}), nil
}

// WithAppleEncryptor wires in Apple refresh-token storage for revocation at account purge.
func (p *CustomAuthProvider) WithAppleEncryptor(enc crypto.Encryptor) *CustomAuthProvider {
	p.enc = enc
	return p
}

func (p *CustomAuthProvider) Name() string { return ProviderName }

// GoogleIDTokenVerifier returns the Google OIDC verifier for raw ID token verification,
// or nil if Google auth is not configured.
func (p *CustomAuthProvider) GoogleIDTokenVerifier() social.IDTokenVerifier {
	v, ok := p.socialVerifiers[domain.SocialGoogle]
	if !ok {
		return nil
	}
	idv, _ := v.(social.IDTokenVerifier)
	return idv
}

// AppleEnabled reports whether Apple Sign In is configured. When true, an Apple
// refresh-token encryptor must be wired via WithAppleEncryptor for token storage
// and revocation at account deletion to work.
func (p *CustomAuthProvider) AppleEnabled() bool {
	_, ok := p.socialVerifiers[domain.SocialApple]
	return ok
}

func (p *CustomAuthProvider) Signup(ctx context.Context, name, email, pw string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	if err := password.Validate(pw); err != nil {
		return nil, nil, domain.NewValidationError(ProviderName, "Signup", err.Error(), err)
	}

	existing, err := p.users.FindByEmail(ctx, email)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "Signup", err)
	}
	if existing != nil {
		return nil, nil, ErrSignupFailed(fmt.Errorf("duplicate email"))
	}

	hash, err := p.hasher.Hash(pw)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "Signup", err)
	}

	userID, err := p.users.Insert(ctx, name, email, hash)
	if err != nil {
		// TOCTOU: a concurrent signup may have inserted the same email.
		if dup, lookupErr := p.users.FindByEmail(ctx, email); lookupErr == nil && dup != nil {
			return nil, nil, ErrSignupFailed(fmt.Errorf("duplicate email"))
		}
		return nil, nil, domain.NewInternalError(ProviderName, "Signup", err)
	}

	return &domain.AuthUser{
		ID:       userID,
		Email:    email,
		Provider: ProviderName,
	}, nil, nil
}

func (p *CustomAuthProvider) Login(ctx context.Context, email, pw string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	u, err := p.users.FindByEmail(ctx, email)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "Login", err)
	}

	if u == nil {
		p.hasher.CompareDummy(pw)
		return nil, nil, ErrInvalidCredentials(fmt.Errorf("user not found"))
	}

	if u.PasswordHash == nil {
		p.hasher.CompareDummy(pw)
		return nil, nil, ErrInvalidCredentials(fmt.Errorf("social-only account"))
	}

	match, err := p.hasher.Compare(pw, *u.PasswordHash)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "Login", err)
	}
	if !match {
		return nil, nil, ErrInvalidCredentials(fmt.Errorf("wrong password"))
	}

	if u.DeletedAt != nil {
		return nil, nil, pendingDeletionError(u)
	}

	if !u.EmailVerified {
		return &domain.AuthUser{ID: u.ID, Email: u.Email, Provider: ProviderName}, nil, ErrEmailNotVerified(fmt.Errorf("email not verified"))
	}

	authToken, provErr := p.issueTokenPair(ctx, u.ID)
	if provErr != nil {
		return nil, nil, provErr
	}

	return p.toAuthUser(u), authToken, nil
}

func (p *CustomAuthProvider) SocialLogin(ctx context.Context, provider domain.SocialProvider, code, idToken, name string, reactivate bool) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	verifier, ok := p.socialVerifiers[provider]
	if !ok {
		return nil, nil, domain.NewValidationError(ProviderName, "SocialLogin", fmt.Sprintf("social provider %q is not configured", provider), nil)
	}

	identity, err := verifier.Verify(ctx, code, idToken)
	if err != nil {
		return nil, nil, domain.NewAuthenticationError(ProviderName, "SocialLogin", err)
	}

	if !identity.EmailVerified {
		return nil, nil, domain.NewValidationError(ProviderName, "SocialLogin", "email address is not verified", nil)
	}

	providerStr := string(provider)
	var userID string

	existing, err := p.socialIDs.FindByProviderSubject(ctx, providerStr, identity.Subject)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", err)
	}

	if existing != nil {
		userID = existing.UserID
	} else {
		u, err := p.users.FindByEmail(ctx, identity.Email)
		if err != nil {
			return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", err)
		}

		if u != nil {
			userID = u.ID
		} else {
			userName := identity.Name
			if userName == "" && name != "" {
				userName = name
			}
			id, err := p.users.InsertSocialUser(ctx, userName, identity.Email, providerStr, identity.Subject)
			if err != nil {
				dup, lookupErr := p.users.FindByEmail(ctx, identity.Email)
				if lookupErr == nil && dup != nil {
					userID = dup.ID
				} else {
					return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", err)
				}
			} else {
				userID = id
			}
		}

		if err := p.users.SetEmailVerified(ctx, userID, true); err != nil {
			return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", err)
		}

		if err := p.socialIDs.Insert(ctx, userID, providerStr, identity.Subject); err != nil {
			return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", err)
		}
	}

	u, err := p.users.FindByID(ctx, userID)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", err)
	}
	if u == nil {
		return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", fmt.Errorf("user not found"))
	}

	if u.DeletedAt != nil {
		if !reactivate {
			return nil, nil, pendingDeletionError(u)
		}
		if err := p.users.Reactivate(ctx, u.ID); err != nil {
			return nil, nil, domain.NewInternalError(ProviderName, "SocialLogin", err)
		}
	}

	// Persist provider refresh token (encrypted) for revocation at purge time.
	if identity.RefreshToken != nil && p.enc != nil {
		if encTok, encErr := p.enc.Encrypt([]byte(*identity.RefreshToken)); encErr == nil {
			// Best-effort: a storage failure is non-fatal to the login.
			_ = p.socialIDs.SetRefreshToken(ctx, userID, providerStr, encTok)
		}
	}

	authToken, provErr := p.issueTokenPair(ctx, userID)
	if provErr != nil {
		return nil, nil, provErr
	}

	au := p.toAuthUser(u)
	au.Provider = providerStr
	au.EmailVerified = true
	return au, authToken, nil
}

func (p *CustomAuthProvider) ValidateToken(ctx context.Context, tokenStr string) (*domain.AuthUser, *domain.ProviderError) {
	claims, err := p.tokens.Validate(ctx, tokenStr)
	if err != nil {
		return nil, domain.NewAuthenticationError(ProviderName, "ValidateToken", err)
	}

	if claims.Scope != "" {
		return nil, domain.NewAuthorizationError(ProviderName, "ValidateToken", fmt.Errorf("token has restricted scope"))
	}

	u, err := p.users.FindByID(ctx, claims.Subject)
	if err != nil {
		return nil, domain.NewInternalError(ProviderName, "ValidateToken", err)
	}
	if u == nil {
		return nil, domain.NewAuthenticationError(ProviderName, "ValidateToken", fmt.Errorf("user not found"))
	}
	if u.DeletedAt != nil {
		return nil, pendingDeletionError(u)
	}

	return p.toAuthUser(u), nil
}

func (p *CustomAuthProvider) ValidateScopedToken(ctx context.Context, tokenStr string, scope string) (*domain.AuthUser, *domain.ProviderError) {
	claims, err := p.tokens.Validate(ctx, tokenStr)
	if err != nil {
		return nil, domain.NewAuthenticationError(ProviderName, "ValidateScopedToken", err)
	}

	if claims.Scope != scope {
		return nil, domain.NewAuthenticationError(ProviderName, "ValidateScopedToken", fmt.Errorf("token scope mismatch"))
	}

	// Admin tokens are not backed by a DB user row; the sub claim is the admin's email.
	if scope == token.ScopeAdminTemplates {
		return &domain.AuthUser{
			ID:       claims.Subject,
			Email:    claims.Subject,
			Provider: ProviderName,
		}, nil
	}

	u, err := p.users.FindByID(ctx, claims.Subject)
	if err != nil {
		return nil, domain.NewInternalError(ProviderName, "ValidateScopedToken", err)
	}
	if u == nil {
		return nil, domain.NewAuthenticationError(ProviderName, "ValidateScopedToken", fmt.Errorf("user not found"))
	}
	if u.DeletedAt != nil {
		return nil, pendingDeletionError(u)
	}

	return p.toAuthUser(u), nil
}

func (p *CustomAuthProvider) IssueScoped(ctx context.Context, userID, scope string, expiry time.Duration) (string, time.Time, *domain.ProviderError) {
	t, expiresAt, err := p.tokens.IssueScoped(ctx, userID, scope, expiry)
	if err != nil {
		return "", time.Time{}, domain.NewInternalError(ProviderName, "IssueScoped", err)
	}
	return t, expiresAt, nil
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

func (p *CustomAuthProvider) toAuthUser(u *user.User) *domain.AuthUser {
	name := ""
	if u.Name != nil {
		name = *u.Name
	}

	return &domain.AuthUser{
		ID:                 u.ID,
		Name:               name,
		Email:              u.Email,
		Provider:           ProviderName,
		EmailVerified:      u.EmailVerified,
		OnboardingComplete: u.OnboardingComplete,
		HasPassword:        u.PasswordHash != nil,
		CreatedAt:          u.CreatedAt,
	}
}

// timed pads fn's execution to p.timingFloor, masking timing side-channels.
func (p *CustomAuthProvider) timed(ctx context.Context, fn func() (string, *domain.ProviderError)) (string, *domain.ProviderError) {
	return TimedResponse(ctx, p.timingFloor, p.now, fn)
}

// timedVoid is timed for functions that return only an error.
func (p *CustomAuthProvider) timedVoid(ctx context.Context, fn func() *domain.ProviderError) *domain.ProviderError {
	_, provErr := TimedResponse(ctx, p.timingFloor, p.now, func() (struct{}, *domain.ProviderError) {
		return struct{}{}, fn()
	})
	return provErr
}

func pendingDeletionError(u *user.User) *domain.ProviderError {
	purgeAt := u.DeletedAt.Add(domain.GraceWindow)
	return &domain.ProviderError{
		Kind:      domain.ErrAuthentication,
		Provider:  ProviderName,
		Operation: "auth",
		Message:   "account is pending deletion",
		Code:      "ACCOUNT_PENDING_DELETION",
		Details:   map[string]any{"purge_at": purgeAt.UTC().Format(time.RFC3339)},
	}
}

func (p *CustomAuthProvider) Logout(ctx context.Context, tokenStr string) *domain.ProviderError {
	claims, err := p.tokens.Validate(ctx, tokenStr)
	if err != nil {
		return domain.NewAuthenticationError(ProviderName, "Logout", err)
	}

	if err := p.tokens.Revoke(ctx, tokenStr); err != nil {
		return domain.NewInternalError(ProviderName, "Logout", err)
	}

	if err := p.refresh.RevokeAllForUser(ctx, claims.Subject); err != nil {
		return domain.NewInternalError(ProviderName, "Logout", err)
	}

	return nil
}

func (p *CustomAuthProvider) ForgotPassword(ctx context.Context, email string) (string, *domain.ProviderError) {
	return p.timed(ctx, func() (string, *domain.ProviderError) {
		return p.forgotPasswordInner(ctx, email)
	})
}

func (p *CustomAuthProvider) forgotPasswordInner(ctx context.Context, email string) (string, *domain.ProviderError) {
	u, err := p.users.FindByEmail(ctx, email)
	if err != nil {
		return "", domain.NewInternalError(ProviderName, "ForgotPassword", err)
	}

	if u == nil {
		return "", nil
	}

	rawToken, err := p.otp.Issue(ctx, u.ID, otp.PurposePasswordReset, resetTokenExpiry)
	if err != nil {
		return "", domain.NewInternalError(ProviderName, "ForgotPassword", err)
	}

	return rawToken, nil
}

func (p *CustomAuthProvider) VerifyResetPIN(ctx context.Context, email, code string) (string, *domain.ProviderError) {
	return p.timed(ctx, func() (string, *domain.ProviderError) {
		return p.verifyResetPINInner(ctx, email, code)
	})
}

func (p *CustomAuthProvider) verifyResetPINInner(ctx context.Context, email, code string) (string, *domain.ProviderError) {
	u, err := p.users.FindByEmail(ctx, email)
	if err != nil {
		return "", domain.NewInternalError(ProviderName, "VerifyResetPIN", err)
	}
	if u == nil {
		return "", ErrInvalidOrExpiredCode(ProviderName, "VerifyResetPIN")
	}

	if err := p.otp.Consume(ctx, u.ID, code, otp.PurposePasswordReset); err != nil {
		if errors.Is(err, otp.ErrInvalidCode) {
			return "", ErrInvalidOrExpiredCode(ProviderName, "VerifyResetPIN")
		}
		return "", domain.NewInternalError(ProviderName, "VerifyResetPIN", err)
	}

	resetToken, _, err := p.tokens.IssueScoped(ctx, u.ID, token.ScopePasswordReset, p.resetSessionExpiry)
	if err != nil {
		return "", domain.NewInternalError(ProviderName, "VerifyResetPIN", err)
	}

	return resetToken, nil
}

func (p *CustomAuthProvider) ResetPassword(ctx context.Context, userID, resetToken, newPassword string) (string, *domain.ProviderError) {
	if err := password.Validate(newPassword); err != nil {
		return "", domain.NewValidationError(ProviderName, "ResetPassword", err.Error(), err)
	}

	u, err := p.users.FindByID(ctx, userID)
	if err != nil {
		return "", domain.NewInternalError(ProviderName, "ResetPassword", err)
	}
	if u == nil {
		return "", domain.NewAuthenticationError(ProviderName, "ResetPassword", fmt.Errorf("user not found"))
	}

	if u.PasswordHash != nil {
		match, err := p.hasher.Compare(newPassword, *u.PasswordHash)
		if err != nil {
			return "", domain.NewInternalError(ProviderName, "ResetPassword", err)
		}
		if match {
			return "", domain.NewValidationError(ProviderName, "ResetPassword", "new password must be different from current password", nil)
		}
	}

	hash, err := p.hasher.Hash(newPassword)
	if err != nil {
		return "", domain.NewInternalError(ProviderName, "ResetPassword", err)
	}

	if err := p.users.UpdatePasswordHash(ctx, userID, hash); err != nil {
		return "", domain.NewInternalError(ProviderName, "ResetPassword", err)
	}

	if err := p.tokens.Revoke(ctx, resetToken); err != nil {
		return "", domain.NewInternalError(ProviderName, "ResetPassword", err)
	}

	if err := p.tokens.RevokeAllForUser(ctx, userID); err != nil {
		return "", domain.NewInternalError(ProviderName, "ResetPassword", err)
	}
	if err := p.refresh.RevokeAllForUser(ctx, userID); err != nil {
		return "", domain.NewInternalError(ProviderName, "ResetPassword", err)
	}

	return u.Email, nil
}

func (p *CustomAuthProvider) RequestEmailVerification(ctx context.Context, userID string) (string, *domain.ProviderError) {
	u, err := p.users.FindByID(ctx, userID)
	if err != nil {
		return "", domain.NewInternalError(ProviderName, "RequestEmailVerification", err)
	}
	if u == nil {
		return "", domain.NewNotFoundError(ProviderName, "RequestEmailVerification", fmt.Errorf("user not found"))
	}

	if u.EmailVerified {
		return "", nil
	}

	code, err := p.otp.Issue(ctx, userID, otp.PurposeEmailVerification, verificationCodeExpiry)
	if err != nil {
		return "", domain.NewInternalError(ProviderName, "RequestEmailVerification", err)
	}

	return code, nil
}

func (p *CustomAuthProvider) VerifyEmail(ctx context.Context, email, code string) *domain.ProviderError {
	return p.timedVoid(ctx, func() *domain.ProviderError {
		return p.verifyEmailInner(ctx, email, code)
	})
}

func (p *CustomAuthProvider) verifyEmailInner(ctx context.Context, email, code string) *domain.ProviderError {
	u, err := p.users.FindByEmail(ctx, email)
	if err != nil {
		return domain.NewInternalError(ProviderName, "VerifyEmail", err)
	}
	if u == nil {
		return domain.NewAuthenticationError(ProviderName, "VerifyEmail", fmt.Errorf("invalid or expired code"))
	}

	if err := p.otp.Consume(ctx, u.ID, code, otp.PurposeEmailVerification); err != nil {
		if errors.Is(err, otp.ErrInvalidCode) {
			return domain.NewAuthenticationError(ProviderName, "VerifyEmail", err)
		}
		return domain.NewInternalError(ProviderName, "VerifyEmail", err)
	}

	if err := p.users.SetEmailVerified(ctx, u.ID, true); err != nil {
		return domain.NewInternalError(ProviderName, "VerifyEmail", err)
	}

	return nil
}

func (p *CustomAuthProvider) ResendEmailVerification(ctx context.Context, email string) (string, *domain.ProviderError) {
	return p.timed(ctx, func() (string, *domain.ProviderError) {
		return p.resendEmailVerificationInner(ctx, email)
	})
}

func (p *CustomAuthProvider) resendEmailVerificationInner(ctx context.Context, email string) (string, *domain.ProviderError) {
	u, err := p.users.FindByEmail(ctx, email)
	if err != nil {
		return "", domain.NewInternalError(ProviderName, "ResendEmailVerification", err)
	}

	if u == nil || u.EmailVerified {
		return "", nil
	}

	code, err := p.otp.Issue(ctx, u.ID, otp.PurposeEmailVerification, verificationCodeExpiry)
	if err != nil {
		return "", domain.NewInternalError(ProviderName, "ResendEmailVerification", err)
	}

	return code, nil
}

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

func (p *CustomAuthProvider) RevokeAllUserSessions(ctx context.Context, userID string) *domain.ProviderError {
	if err := p.tokens.RevokeAllForUser(ctx, userID); err != nil {
		return domain.NewInternalError(ProviderName, "RevokeAllUserSessions", err)
	}
	if err := p.refresh.RevokeAllForUser(ctx, userID); err != nil {
		return domain.NewInternalError(ProviderName, "RevokeAllUserSessions", err)
	}
	return nil
}

func (p *CustomAuthProvider) RevokeSocialGrants(ctx context.Context, userID string) *domain.ProviderError {
	if p.enc == nil {
		return nil
	}

	av, ok := p.socialVerifiers[domain.SocialApple]
	if !ok {
		return nil
	}
	revoker, ok := av.(social.Revoker)
	if !ok {
		return nil
	}

	encTok, err := p.socialIDs.FindRefreshToken(ctx, userID, string(domain.SocialApple))
	if err != nil {
		return domain.NewInternalError(ProviderName, "RevokeSocialGrants", fmt.Errorf("reading apple token: %w", err))
	}
	if encTok == nil {
		return nil
	}

	rawTok, err := p.enc.Decrypt(encTok)
	if err != nil {
		return domain.NewInternalError(ProviderName, "RevokeSocialGrants", fmt.Errorf("decrypting apple token: %w", err))
	}

	if err := revoker.Revoke(ctx, string(rawTok)); err != nil {
		return domain.NewInternalError(ProviderName, "RevokeSocialGrants", err)
	}
	return nil
}

func (p *CustomAuthProvider) Reactivate(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	u, err := p.users.FindByEmail(ctx, email)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "Reactivate", err)
	}
	if u == nil {
		return nil, nil, ErrAccountGone()
	}

	// Avoid surfacing whether the account exists or what credential type it uses.
	if u.PasswordHash == nil {
		return nil, nil, ErrInvalidCredentials(fmt.Errorf("no password on account"))
	}

	if password == "" {
		return nil, nil, ErrInvalidCredentials(fmt.Errorf("password required"))
	}
	match, err := p.hasher.Compare(password, *u.PasswordHash)
	if err != nil {
		return nil, nil, domain.NewInternalError(ProviderName, "Reactivate", err)
	}
	if !match {
		return nil, nil, ErrInvalidCredentials(fmt.Errorf("wrong password"))
	}

	// Restore a pending-deletion account; idempotent for already-active accounts.
	if u.DeletedAt != nil {
		if err := p.users.Reactivate(ctx, u.ID); err != nil {
			return nil, nil, domain.NewInternalError(ProviderName, "Reactivate", err)
		}
	}

	authToken, provErr := p.issueTokenPair(ctx, u.ID)
	if provErr != nil {
		return nil, nil, provErr
	}
	return p.toAuthUser(u), authToken, nil
}
