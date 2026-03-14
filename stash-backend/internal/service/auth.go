package service

import (
	"context"
	"log/slog"

	"github.com/shobi/stash-backend/internal/domain"
	mailerPkg "github.com/shobi/stash-backend/internal/mailer"
	"github.com/shobi/stash-backend/internal/provider/auth"
	"github.com/shobi/stash-backend/internal/provider/mailer"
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
	user, token, provErr := s.provider.Signup(ctx, email, password)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "signup failed", "error", provErr)
		return nil, nil, provErr
	}

	go s.sendWelcomeEmail(context.WithoutCancel(ctx), email)

	return user, token, nil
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
		Subject:  "Welcome to Stash",
		HTMLBody: html,
		TextBody: text,
	})
	if provErr != nil {
		s.logger.ErrorContext(ctx, "failed to send welcome email", "error", provErr)
	}
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	user, token, provErr := s.provider.Login(ctx, email, password)
	if provErr != nil {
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
		Subject:  "Reset your Stash password",
		HTMLBody: html,
		TextBody: text,
	})
	if provErr != nil {
		s.logger.ErrorContext(ctx, "failed to send password reset email", "error", provErr)
	}
}

func (s *AuthService) ResetPassword(ctx context.Context, resetToken, newPassword string) *domain.ProviderError {
	provErr := s.provider.ResetPassword(ctx, resetToken, newPassword)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "reset password failed", "error", provErr)
		return provErr
	}
	return nil
}
