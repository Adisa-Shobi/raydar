package service

import (
	"context"
	"log/slog"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/provider/auth"
)

type AuthService struct {
	provider auth.AuthProvider
	logger   *slog.Logger
}

func NewAuthService(provider auth.AuthProvider, logger *slog.Logger) *AuthService {
	return &AuthService{
		provider: provider,
		logger:   logger,
	}
}

func (s *AuthService) Signup(ctx context.Context, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	user, token, provErr := s.provider.Signup(ctx, email, password)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "signup failed", "error", provErr)
		return nil, nil, provErr
	}
	return user, token, nil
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
	provErr := s.provider.ForgotPassword(ctx, email)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "forgot password failed", "error", provErr)
		return provErr
	}
	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, resetToken, newPassword string) *domain.ProviderError {
	provErr := s.provider.ResetPassword(ctx, resetToken, newPassword)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "reset password failed", "error", provErr)
		return provErr
	}
	return nil
}
