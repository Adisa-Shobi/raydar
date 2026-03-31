package service

import (
	"context"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/domain"
	mailerPkg "github.com/shobi/raydar-backend/internal/mailer"
	"github.com/shobi/raydar-backend/internal/provider/auth"
	"github.com/shobi/raydar-backend/internal/provider/mailer"
)

type AuthService struct {
	provider auth.AuthProvider
	mailer   mailer.MailerProvider
	renderer *mailerPkg.Renderer
	logger   *slog.Logger
}

func NewAuthService(provider auth.AuthProvider, mailerProv mailer.MailerProvider, renderer *mailerPkg.Renderer, logger *slog.Logger) *AuthService {
	return &AuthService{
		provider: provider,
		mailer:   mailerProv,
		renderer: renderer,
		logger:   logger,
	}
}

func (s *AuthService) Signup(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	user, _, provErr := s.provider.Signup(ctx, email, password)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "signup failed", "error", provErr)
		return nil, nil, provErr
	}

	code, verifyErr := s.provider.RequestEmailVerification(ctx, user.ID)
	if verifyErr != nil {
		s.logger.ErrorContext(ctx, "request email verification failed", "error", verifyErr)
		return user, nil, verifyErr
	} else if code != "" {
		go s.sendVerificationEmail(context.WithoutCancel(ctx), email, code)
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
				go s.sendVerificationEmail(context.WithoutCancel(ctx), email, code)
			}
		}
		s.logger.ErrorContext(ctx, "login failed", "error", provErr)
		return nil, nil, provErr
	}
	return user, token, nil
}

func (s *AuthService) SocialLogin(ctx context.Context, provider domain.SocialProvider, code string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	user, token, provErr := s.provider.SocialLogin(ctx, provider, code)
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
		go s.sendPasswordResetEmail(context.WithoutCancel(ctx), email, token)
	}

	return nil
}

func (s *AuthService) sendPasswordResetEmail(ctx context.Context, email, code string) {
	if s.mailer == nil || s.renderer == nil {
		return
	}

	html, text, err := s.renderer.RenderPasswordReset(mailerPkg.PasswordResetData{Code: code})
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to render password reset email", "error", err)
		return
	}

	_, provErr := s.mailer.Send(ctx, domain.MailMessage{
		To:       email,
		Subject:  "Reset your Raydar password",
		HTMLBody: html,
		TextBody: text,
	})
	if provErr != nil {
		s.logger.ErrorContext(ctx, "failed to send password reset email", "error", provErr)
	}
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
		go s.sendPasswordResetConfirmationEmail(context.WithoutCancel(ctx), email)
	}

	return nil
}

func (s *AuthService) VerifyEmail(ctx context.Context, email, code string) *domain.ProviderError {
	provErr := s.provider.VerifyEmail(ctx, email, code)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "verify email failed", "error", provErr)
		return provErr
	}

	go s.sendWelcomeEmail(context.WithoutCancel(ctx), email)

	return nil
}

func (s *AuthService) ResendEmailVerification(ctx context.Context, email string) *domain.ProviderError {
	code, provErr := s.provider.ResendEmailVerification(ctx, email)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "resend verification failed", "error", provErr)
		return provErr
	}

	if code != "" {
		go s.sendVerificationEmail(context.WithoutCancel(ctx), email, code)
	}

	return nil
}

func (s *AuthService) sendWelcomeEmail(ctx context.Context, email string) {
	if s.mailer == nil || s.renderer == nil {
		return
	}

	html, text, err := s.renderer.RenderWelcome(mailerPkg.WelcomeData{Email: email})
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to render welcome email", "error", err)
		return
	}

	_, provErr := s.mailer.Send(ctx, domain.MailMessage{
		To:       email,
		Subject:  "Welcome to Raydar",
		HTMLBody: html,
		TextBody: text,
	})
	if provErr != nil {
		s.logger.ErrorContext(ctx, "failed to send welcome email", "error", provErr)
	}
}

func (s *AuthService) sendPasswordResetConfirmationEmail(ctx context.Context, email string) {
	if s.mailer == nil || s.renderer == nil {
		return
	}

	html, text, err := s.renderer.RenderPasswordResetConfirmation(mailerPkg.PasswordResetConfirmationData{Email: email})
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to render password reset confirmation email", "error", err)
		return
	}

	_, provErr := s.mailer.Send(ctx, domain.MailMessage{
		To:       email,
		Subject:  "Your Raydar password was changed",
		HTMLBody: html,
		TextBody: text,
	})
	if provErr != nil {
		s.logger.ErrorContext(ctx, "failed to send password reset confirmation email", "error", provErr)
	}
}

func (s *AuthService) sendVerificationEmail(ctx context.Context, email, code string) {
	if s.mailer == nil || s.renderer == nil {
		return
	}

	html, text, err := s.renderer.RenderEmailVerification(mailerPkg.EmailVerificationData{Code: code})
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to render verification email", "error", err)
		return
	}

	_, provErr := s.mailer.Send(ctx, domain.MailMessage{
		To:       email,
		Subject:  "Verify your Raydar email",
		HTMLBody: html,
		TextBody: text,
	})
	if provErr != nil {
		s.logger.ErrorContext(ctx, "failed to send verification email", "error", provErr)
	}
}
