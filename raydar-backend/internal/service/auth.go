package service

import (
	"context"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/domain"
	mailerPkg "github.com/shobi/raydar-backend/internal/mailer"
	"github.com/shobi/raydar-backend/internal/provider/auth"
)

type AuthService struct {
	provider auth.AuthProvider
	mail     *mailerPkg.Service
	logger   *slog.Logger
}

func NewAuthService(provider auth.AuthProvider, mail *mailerPkg.Service, logger *slog.Logger) *AuthService {
	return &AuthService{
		provider: provider,
		mail:     mail,
		logger:   logger,
	}
}

func (s *AuthService) Signup(ctx context.Context, name, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	user, _, provErr := s.provider.Signup(ctx, name, email, password)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "signup failed", "error", provErr)
		return nil, nil, provErr
	}

	code, verifyErr := s.provider.RequestEmailVerification(ctx, user.ID)
	if verifyErr != nil {
		s.logger.ErrorContext(ctx, "request email verification failed", "error", verifyErr)
		return user, nil, verifyErr
	} else if code != "" {
		go s.mail.SendEmailVerification(context.WithoutCancel(ctx), email, code)
	}

	return user, nil, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	user, token, provErr := s.provider.Login(ctx, email, password)
	if provErr != nil {
		if user != nil && provErr.Message == domain.MsgEmailNotVerified {
			code, verifyErr := s.provider.RequestEmailVerification(ctx, user.ID)
			if verifyErr != nil {
				s.logger.ErrorContext(ctx, "verification dispatch failed during login", "error", verifyErr)
			} else if code != "" {
				go s.mail.SendEmailVerification(context.WithoutCancel(ctx), email, code)
			}
		}
		s.logger.ErrorContext(ctx, "login failed", "error", provErr)
		return nil, nil, provErr
	}
	return user, token, nil
}

func (s *AuthService) SocialLogin(ctx context.Context, provider domain.SocialProvider, code, idToken, name string, reactivate bool) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	user, token, provErr := s.provider.SocialLogin(ctx, provider, code, idToken, name, reactivate)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "social login failed", "error", provErr)
		return nil, nil, provErr
	}
	return user, token, nil
}

func (s *AuthService) ValidateToken(ctx context.Context, token string) (*domain.AuthUser, *domain.ProviderError) {
	user, provErr := s.provider.ValidateToken(ctx, token)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "token validation failed", "error", provErr)
		return nil, provErr
	}
	return user, nil
}

func (s *AuthService) ValidateScopedToken(ctx context.Context, token string, scope string) (*domain.AuthUser, *domain.ProviderError) {
	user, provErr := s.provider.ValidateScopedToken(ctx, token, scope)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "scoped token validation failed", "error", provErr)
		return nil, provErr
	}
	return user, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*domain.AuthToken, *domain.ProviderError) {
	token, provErr := s.provider.RefreshToken(ctx, refreshToken)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "token refresh failed", "error", provErr)
		return nil, provErr
	}
	return token, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) *domain.ProviderError {
	provErr := s.provider.Logout(ctx, token)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "logout failed", "error", provErr)
		return provErr
	}
	return nil
}

func (s *AuthService) ForgotPassword(ctx context.Context, email string) *domain.ProviderError {
	token, provErr := s.provider.ForgotPassword(ctx, email)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "forgot password failed", "error", provErr)
		return provErr
	}

	if token != "" {
		go s.mail.SendPasswordReset(context.WithoutCancel(ctx), email, token)
	}

	return nil
}

func (s *AuthService) VerifyResetPIN(ctx context.Context, email, code string) (string, *domain.ProviderError) {
	resetToken, provErr := s.provider.VerifyResetPIN(ctx, email, code)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "verify reset pin failed", "error", provErr)
		return "", provErr
	}
	return resetToken, nil
}

func (s *AuthService) ResetPassword(ctx context.Context, userID, resetToken, newPassword string) *domain.ProviderError {
	email, provErr := s.provider.ResetPassword(ctx, userID, resetToken, newPassword)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "reset password failed", "error", provErr)
		return provErr
	}

	if email != "" {
		go s.mail.SendPasswordResetConfirmation(context.WithoutCancel(ctx), email)
	}

	return nil
}

func (s *AuthService) VerifyEmail(ctx context.Context, email, code string) *domain.ProviderError {
	provErr := s.provider.VerifyEmail(ctx, email, code)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "verify email failed", "error", provErr)
		return provErr
	}

	go s.mail.SendWelcome(context.WithoutCancel(ctx), email)

	return nil
}

func (s *AuthService) ResendEmailVerification(ctx context.Context, email string) *domain.ProviderError {
	code, provErr := s.provider.ResendEmailVerification(ctx, email)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "resend verification failed", "error", provErr)
		return provErr
	}

	if code != "" {
		go s.mail.SendEmailVerification(context.WithoutCancel(ctx), email, code)
	}

	return nil
}

// VerifyPasswordCredential checks that email + password are valid without
// issuing tokens. Used for step-up re-auth before sensitive operations.
// ErrAuthorization (email-not-verified) is treated as valid credentials;
// any other error is mapped to AUTHENTICATION_ERROR.
func (s *AuthService) VerifyPasswordCredential(ctx context.Context, email, password string) *domain.ProviderError {
	_, _, provErr := s.provider.Login(ctx, email, password)
	if provErr != nil && provErr.Kind != domain.ErrAuthorization {
		return errStepUpInvalidCredentials(provErr)
	}
	return nil
}

func (s *AuthService) RevokeAllUserSessions(ctx context.Context, userID string) *domain.ProviderError {
	provErr := s.provider.RevokeAllUserSessions(ctx, userID)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "revoke all user sessions failed", "user_id", userID, "error", provErr)
		return provErr
	}
	return nil
}

func (s *AuthService) RevokeSocialGrants(ctx context.Context, userID string) *domain.ProviderError {
	provErr := s.provider.RevokeSocialGrants(ctx, userID)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "revoke social grants failed", "user_id", userID, "error", provErr)
		return provErr
	}
	return nil
}

func (s *AuthService) Reactivate(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	user, token, provErr := s.provider.Reactivate(ctx, email, password)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "reactivate failed", "error", provErr)
		return nil, nil, provErr
	}
	return user, token, nil
}
