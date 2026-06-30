package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/auth"
)

// mockProvider is a minimal stub that satisfies the AuthProvider interface.
type mockProvider struct{}

func (m *mockProvider) Name() string { return "mock" }

func (m *mockProvider) Signup(_ context.Context, _, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return nil, nil, nil
}

func (m *mockProvider) Login(_ context.Context, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return nil, nil, nil
}

func (m *mockProvider) SocialLogin(_ context.Context, _ domain.SocialProvider, _ string, _ string, _ string, _ bool) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return nil, nil, nil
}

func (m *mockProvider) ValidateToken(_ context.Context, _ string) (*domain.AuthUser, *domain.ProviderError) {
	return nil, nil
}

func (m *mockProvider) RefreshToken(_ context.Context, _ string) (*domain.AuthToken, *domain.ProviderError) {
	return nil, nil
}

func (m *mockProvider) Logout(_ context.Context, _ string) *domain.ProviderError {
	return nil
}

func (m *mockProvider) ValidateScopedToken(_ context.Context, _ string, _ string) (*domain.AuthUser, *domain.ProviderError) {
	return nil, nil
}

func (m *mockProvider) ForgotPassword(_ context.Context, _ string) (string, *domain.ProviderError) {
	return "", nil
}

func (m *mockProvider) VerifyResetPIN(_ context.Context, _, _ string) (string, *domain.ProviderError) {
	return "", nil
}

func (m *mockProvider) ResetPassword(_ context.Context, _, _, _ string) (string, *domain.ProviderError) {
	return "", nil
}

func (m *mockProvider) RequestEmailVerification(_ context.Context, _ string) (string, *domain.ProviderError) {
	return "", nil
}

func (m *mockProvider) VerifyEmail(_ context.Context, _, _ string) *domain.ProviderError {
	return nil
}

func (m *mockProvider) ResendEmailVerification(_ context.Context, _ string) (string, *domain.ProviderError) {
	return "", nil
}

func (m *mockProvider) IssueScoped(_ context.Context, _, _ string, _ time.Duration) (string, time.Time, *domain.ProviderError) {
	return "", time.Time{}, nil
}

func (m *mockProvider) RevokeAllUserSessions(_ context.Context, _ string) *domain.ProviderError {
	return nil
}

func (m *mockProvider) RevokeSocialGrants(_ context.Context, _ string) *domain.ProviderError {
	return nil
}

func (m *mockProvider) Reactivate(_ context.Context, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return nil, nil, nil
}

// Compile-time interface satisfaction check.
var _ auth.AuthProvider = (*mockProvider)(nil)

func TestAuthProviderInterfaceContract(t *testing.T) {
	var p auth.AuthProvider = &mockProvider{}

	t.Run("Name returns provider identifier", func(t *testing.T) {
		if name := p.Name(); name != "mock" {
			t.Errorf("Name() = %q, want %q", name, "mock")
		}
	})

	t.Run("Signup returns domain types", func(t *testing.T) {
		user, token, provErr := p.Signup(context.Background(), "Test User", "test@example.com", "password")
		if user != nil || token != nil || provErr != nil {
			t.Error("mock Signup should return nils")
		}
	})

	t.Run("Login returns domain types", func(t *testing.T) {
		user, token, provErr := p.Login(context.Background(), "test@example.com", "password")
		if user != nil || token != nil || provErr != nil {
			t.Error("mock Login should return nils")
		}
	})

	t.Run("SocialLogin accepts SocialProvider enum", func(t *testing.T) {
		user, token, provErr := p.SocialLogin(context.Background(), domain.SocialGoogle, "auth-code", "", "", false)
		if user != nil || token != nil || provErr != nil {
			t.Error("mock SocialLogin should return nils")
		}
	})

	t.Run("ValidateToken returns AuthUser", func(t *testing.T) {
		user, provErr := p.ValidateToken(context.Background(), "jwt-token")
		if user != nil || provErr != nil {
			t.Error("mock ValidateToken should return nils")
		}
	})

	t.Run("RefreshToken returns AuthToken", func(t *testing.T) {
		token, provErr := p.RefreshToken(context.Background(), "refresh-token")
		if token != nil || provErr != nil {
			t.Error("mock RefreshToken should return nils")
		}
	})

	t.Run("Logout returns only ProviderError", func(t *testing.T) {
		provErr := p.Logout(context.Background(), "jwt-token")
		if provErr != nil {
			t.Error("mock Logout should return nil")
		}
	})

	t.Run("ForgotPassword returns token and ProviderError", func(t *testing.T) {
		token, provErr := p.ForgotPassword(context.Background(), "test@example.com")
		if token != "" || provErr != nil {
			t.Error("mock ForgotPassword should return empty string and nil")
		}
	})

	t.Run("VerifyResetPIN returns resetToken and ProviderError", func(t *testing.T) {
		token, provErr := p.VerifyResetPIN(context.Background(), "test@example.com", "123456")
		if token != "" || provErr != nil {
			t.Error("mock VerifyResetPIN should return empty string and nil")
		}
	})

	t.Run("ResetPassword returns email and ProviderError", func(t *testing.T) {
		email, provErr := p.ResetPassword(context.Background(), "user-1", "reset-token", "new-password")
		if email != "" || provErr != nil {
			t.Error("mock ResetPassword should return empty string and nil")
		}
	})
}

func TestAuthProviderErrorKinds(t *testing.T) {
	tests := []struct {
		name     string
		err      *domain.ProviderError
		wantKind domain.ProviderErrorKind
	}{
		{"authentication error", domain.NewAuthenticationError("custom", "Login", nil), domain.ErrAuthentication},
		{"validation error", domain.NewValidationError("custom", "Signup", "password too short", nil), domain.ErrValidation},
		{"not found error", domain.NewNotFoundError("custom", "ValidateToken", nil), domain.ErrNotFound},
		{"internal error", domain.NewInternalError("custom", "RefreshToken", nil), domain.ErrInternal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Kind != tt.wantKind {
				t.Errorf("Kind = %v, want %v", tt.err.Kind, tt.wantKind)
			}
			if tt.err.Provider != "custom" {
				t.Errorf("Provider = %q, want %q", tt.err.Provider, "custom")
			}
		})
	}
}
