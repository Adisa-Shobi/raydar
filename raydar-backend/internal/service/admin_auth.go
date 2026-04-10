package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/social"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/token"
)

const adminTokenExpiry = 8 * time.Hour

type scopedTokenIssuer interface {
	IssueScoped(ctx context.Context, userID, scope string, expiry time.Duration) (string, time.Time, *domain.ProviderError)
}

// AdminAuthService verifies a Google ID token against an allowlist of emails
// and issues an admin-scoped JWT on success.
type AdminAuthService struct {
	verifier      social.IDTokenVerifier
	issuer        scopedTokenIssuer
	allowedEmails map[string]struct{}
	logger        *slog.Logger
}

func NewAdminAuthService(
	verifier social.IDTokenVerifier,
	issuer scopedTokenIssuer,
	adminEmails string,
	logger *slog.Logger,
) *AdminAuthService {
	allowed := make(map[string]struct{})
	for _, e := range strings.Split(adminEmails, ",") {
		if trimmed := strings.ToLower(strings.TrimSpace(e)); trimmed != "" {
			allowed[trimmed] = struct{}{}
		}
	}
	return &AdminAuthService{
		verifier:      verifier,
		issuer:        issuer,
		allowedEmails: allowed,
		logger:        logger,
	}
}

// AuthenticateAdmin verifies a raw Google ID token and, if the email belongs
// to the allowlist, issues an admin_templates-scoped JWT.
func (s *AdminAuthService) AuthenticateAdmin(ctx context.Context, rawIDToken string) (string, time.Time, *domain.ProviderError) {
	identity, err := s.verifier.VerifyIDToken(ctx, rawIDToken)
	if err != nil {
		return "", time.Time{}, domain.NewAuthenticationError("adminAuth", "AuthenticateAdmin", err)
	}

	if _, ok := s.allowedEmails[strings.ToLower(identity.Email)]; !ok {
		return "", time.Time{}, domain.NewAuthorizationError("adminAuth", "AuthenticateAdmin",
			fmt.Errorf("email %s not on admin allowlist", identity.Email))
	}

	// Use normalized email as sub so it is recoverable from the token without a DB lookup.
	tok, expiresAt, provErr := s.issuer.IssueScoped(ctx, strings.ToLower(identity.Email), token.ScopeAdminTemplates, adminTokenExpiry)
	if provErr != nil {
		return "", time.Time{}, provErr
	}
	return tok, expiresAt, nil
}
