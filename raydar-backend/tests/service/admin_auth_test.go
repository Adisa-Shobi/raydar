package service_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/social"
	"github.com/shobi/raydar-backend/internal/service"
)

// --- Mocks ---

type mockIDTokenVerifier struct {
	identity *social.Identity
	err      error
}

func (m *mockIDTokenVerifier) VerifyIDToken(_ context.Context, _ string) (*social.Identity, error) {
	return m.identity, m.err
}

type mockTokenIssuer struct {
	tok        string
	expiresAt  time.Time
	issueErr   *domain.ProviderError
	capturedID string // last userID passed to IssueScoped
}

func (m *mockTokenIssuer) IssueScoped(_ context.Context, userID, _ string, _ time.Duration) (string, time.Time, *domain.ProviderError) {
	m.capturedID = userID
	return m.tok, m.expiresAt, m.issueErr
}

type mockAllowlist struct {
	allowed map[string]struct{}
	err     error
}

func (m *mockAllowlist) Contains(_ context.Context, email string) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	_, ok := m.allowed[email]
	return ok, nil
}

func newAdminAuthSvc(verifier *mockIDTokenVerifier, issuer *mockTokenIssuer, allowed ...string) *service.AdminAuthService {
	m := make(map[string]struct{})
	for _, e := range allowed {
		m[e] = struct{}{}
	}
	return service.NewAdminAuthService(verifier, issuer, &mockAllowlist{allowed: m}, nil, slog.New(slog.DiscardHandler))
}

// --- Tests ---

func TestAdminAuthService_Success(t *testing.T) {
	expiry := time.Now().Add(8 * time.Hour)
	svc := newAdminAuthSvc(
		&mockIDTokenVerifier{identity: &social.Identity{Subject: "sub-1", Email: "admin@example.com"}},
		&mockTokenIssuer{tok: "signed-jwt", expiresAt: expiry},
		"admin@example.com",
	)

	tok, expiresAt, provErr := svc.AuthenticateAdmin(context.Background(), "raw-id-token")

	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if tok != "signed-jwt" {
		t.Errorf("token = %q, want %q", tok, "signed-jwt")
	}
	if !expiresAt.Equal(expiry) {
		t.Errorf("expiresAt = %v, want %v", expiresAt, expiry)
	}
}

func TestAdminAuthService_Success_UsesEmailAsSub(t *testing.T) {
	issuer := &mockTokenIssuer{tok: "jwt"}
	svc := newAdminAuthSvc(
		// Mixed-case email from Google — sub must be normalized to lowercase.
		&mockIDTokenVerifier{identity: &social.Identity{Subject: "google-sub-123", Email: "Admin@Example.COM"}},
		issuer,
		"admin@example.com",
	)

	_, _, provErr := svc.AuthenticateAdmin(context.Background(), "raw-id-token")

	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if issuer.capturedID != "admin@example.com" {
		t.Errorf("IssueScoped userID = %q, want %q (lowercase email, not OIDC subject)", issuer.capturedID, "admin@example.com")
	}
}

func TestAdminAuthService_InvalidIDToken_ReturnsAuthenticationError(t *testing.T) {
	svc := newAdminAuthSvc(
		&mockIDTokenVerifier{err: errors.New("token expired")},
		&mockTokenIssuer{},
		"admin@example.com",
	)

	_, _, provErr := svc.AuthenticateAdmin(context.Background(), "bad-token")

	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("error kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

func TestAdminAuthService_EmailNotOnAllowlist_ReturnsAuthorizationError(t *testing.T) {
	svc := newAdminAuthSvc(
		&mockIDTokenVerifier{identity: &social.Identity{Subject: "sub-2", Email: "stranger@example.com"}},
		&mockTokenIssuer{},
		"admin@example.com",
	)

	_, _, provErr := svc.AuthenticateAdmin(context.Background(), "valid-token")

	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrAuthorization {
		t.Errorf("error kind = %v, want ErrAuthorization", provErr.Kind)
	}
}

func TestAdminAuthService_AllowlistIsCaseInsensitive(t *testing.T) {
	svc := newAdminAuthSvc(
		&mockIDTokenVerifier{identity: &social.Identity{Subject: "sub-3", Email: "Admin@Example.COM"}},
		&mockTokenIssuer{tok: "jwt"},
		"admin@example.com", // stored lowercase in allowlist
	)

	_, _, provErr := svc.AuthenticateAdmin(context.Background(), "token")

	if provErr != nil {
		t.Fatalf("unexpected error for case-insensitive match: %v", provErr)
	}
}

func TestAdminAuthService_MultipleAllowedEmails(t *testing.T) {
	svc := newAdminAuthSvc(
		&mockIDTokenVerifier{identity: &social.Identity{Subject: "sub-4", Email: "second@example.com"}},
		&mockTokenIssuer{tok: "jwt"},
		"first@example.com", "second@example.com", "third@example.com",
	)

	_, _, provErr := svc.AuthenticateAdmin(context.Background(), "token")

	if provErr != nil {
		t.Fatalf("unexpected error for second email in allowlist: %v", provErr)
	}
}

func TestAdminAuthService_AllowlistError_ReturnsInternalError(t *testing.T) {
	verifier := &mockIDTokenVerifier{identity: &social.Identity{Subject: "sub-5", Email: "admin@example.com"}}
	issuer := &mockTokenIssuer{}
	svc := service.NewAdminAuthService(verifier, issuer,
		&mockAllowlist{err: errors.New("db connection lost")},
		nil,
		slog.New(slog.DiscardHandler),
	)

	_, _, provErr := svc.AuthenticateAdmin(context.Background(), "valid-token")

	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrInternal {
		t.Errorf("error kind = %v, want ErrInternal", provErr.Kind)
	}
}

func TestAdminAuthService_IssuerError_Propagated(t *testing.T) {
	issuerErr := domain.NewInternalError("token", "IssueScoped", errors.New("redis unavailable"))
	svc := newAdminAuthSvc(
		&mockIDTokenVerifier{identity: &social.Identity{Subject: "sub-6", Email: "admin@example.com"}},
		&mockTokenIssuer{issueErr: issuerErr},
		"admin@example.com",
	)

	_, _, provErr := svc.AuthenticateAdmin(context.Background(), "valid-token")

	if provErr == nil {
		t.Fatal("expected error from issuer, got nil")
		return
	}
	if provErr.Kind != domain.ErrInternal {
		t.Errorf("error kind = %v, want ErrInternal", provErr.Kind)
	}
}
