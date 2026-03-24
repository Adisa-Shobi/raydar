package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/repository/user"
)

type UserSettingsService struct {
	repo   user.Repository
	logger *slog.Logger
}

func NewUserSettingsService(repo user.Repository, logger *slog.Logger) *UserSettingsService {
	return &UserSettingsService{repo: repo, logger: logger}
}

func (s *UserSettingsService) Get(ctx context.Context, userID string) (*domain.UserSettings, *domain.ProviderError) {
	settings, err := s.repo.GetSettings(ctx, userID)
	if err != nil {
		return nil, domain.NewInternalError("user_settings", "Get", err)
	}
	if settings == nil {
		return nil, domain.NewNotFoundError("user_settings", "Get",
			fmt.Errorf("user %s not found", userID))
	}
	return settings, nil
}

func (s *UserSettingsService) CompleteOnboarding(ctx context.Context, userID string) *domain.ProviderError {
	if err := s.repo.SetOnboardingComplete(ctx, userID, true); err != nil {
		return domain.NewInternalError("user_settings", "CompleteOnboarding", err)
	}
	return nil
}

func (s *UserSettingsService) Update(ctx context.Context, userID string, params domain.UpdateSettingsParams) (*domain.UserSettings, *domain.ProviderError) {
	settings, err := s.repo.UpdateSettings(ctx, userID, params)
	if err != nil {
		return nil, domain.NewInternalError("user_settings", "Update", err)
	}
	if settings == nil {
		return nil, domain.NewNotFoundError("user_settings", "Update",
			fmt.Errorf("user %s not found", userID))
	}
	return settings, nil
}
