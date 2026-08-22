package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/social"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/token"
)

const adminTokenExpiry = 8 * time.Hour

type scopedTokenIssuer interface {
	IssueScoped(ctx context.Context, userID, scope string, expiry time.Duration) (string, time.Time, *domain.ProviderError)
}

type allowlistRepository interface {
	Contains(ctx context.Context, email string) (bool, error)
}

// AdminAuthService verifies a Google ID token against an allowlist of emails
// and issues an admin-scoped JWT on success.
type AdminAuthService struct {
	verifier  social.IDTokenVerifier
	issuer    scopedTokenIssuer
	allowlist allowlistRepository
	pool      *pgxpool.Pool
	logger    *slog.Logger
}

func NewAdminAuthService(
	verifier social.IDTokenVerifier,
	issuer scopedTokenIssuer,
	allowlist allowlistRepository,
	pool *pgxpool.Pool,
	logger *slog.Logger,
) *AdminAuthService {
	return &AdminAuthService{
		verifier:  verifier,
		issuer:    issuer,
		allowlist: allowlist,
		pool:      pool,
		logger:    logger,
	}
}

// AuthenticateAdmin verifies a raw Google ID token and, if the email belongs
// to the allowlist, issues an admin_templates-scoped JWT.
func (s *AdminAuthService) AuthenticateAdmin(ctx context.Context, rawIDToken string) (string, time.Time, *domain.ProviderError) {
	identity, err := s.verifier.VerifyIDToken(ctx, rawIDToken)
	if err != nil {
		s.logger.ErrorContext(ctx, "admin id token verification failed", "error", err)
		return "", time.Time{}, domain.NewAuthenticationError("adminAuth", "AuthenticateAdmin", err)
	}

	normalizedEmail := strings.ToLower(identity.Email)
	var ok bool
	// Unauthenticated path (this call is the login itself): no principal on
	// ctx to drive rls.Do, so open the RLS tx explicitly as raydar_admin.
	err = rls.RunAsAdmin(ctx, s.pool, func(ctx context.Context) error {
		var err error
		ok, err = s.allowlist.Contains(ctx, normalizedEmail)
		return err
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "admin allowlist lookup failed", "error", err)
		return "", time.Time{}, domain.NewInternalError("adminAuth", "AuthenticateAdmin", err)
	}
	if !ok {
		s.logger.WarnContext(ctx, "admin login attempt from unlisted email", "email", normalizedEmail)
		return "", time.Time{}, domain.NewAuthorizationError("adminAuth", "AuthenticateAdmin",
			fmt.Errorf("email %s not on admin allowlist", normalizedEmail))
	}

	tok, expiresAt, provErr := s.issuer.IssueScoped(ctx, normalizedEmail, token.ScopeAdminTemplates, adminTokenExpiry)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "admin scoped token issuance failed", "error", provErr)
		return "", time.Time{}, provErr
	}
	return tok, expiresAt, nil
}
