package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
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
	var settings *domain.UserSettings
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		settings, err = s.repo.GetSettings(ctx, userID)
		return err
	})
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
	if err := rls.Do(ctx, func(ctx context.Context) error {
		return s.repo.SetOnboardingComplete(ctx, userID, true)
	}); err != nil {
		return domain.NewInternalError("user_settings", "CompleteOnboarding", err)
	}
	return nil
}

func (s *UserSettingsService) Update(ctx context.Context, userID string, params domain.UpdateSettingsParams) (*domain.UserSettings, *domain.ProviderError) {
	if params.CountriesOfBanking != nil {
		deduped := dedupeStrings(*params.CountriesOfBanking)
		params.CountriesOfBanking = &deduped
	}

	var settings *domain.UserSettings
	err := rls.Do(ctx, func(ctx context.Context) error {
		// When base currency changes without explicit prefs, reset spending limits —
		// thresholds set in the old currency are meaningless in the new one.
		// When the caller supplies NotificationPreferences in the same request
		// (e.g. onboarding), honour them and skip the reset.
		if params.BaseCurrency != nil && params.NotificationPreferences == nil {
			current, err := s.repo.GetSettings(ctx, userID)
			if err != nil {
				return err
			}
			if current != nil && current.BaseCurrency != *params.BaseCurrency {
				s.logger.Info("base currency changed, resetting spending limits",
					"user_id", userID,
					"old", current.BaseCurrency,
					"new", *params.BaseCurrency,
				)
				// Keep the channel matrix; zero the thresholds (meaningless in the
				// new currency). Zeroed thresholds disable the spending checks.
				reset := current.NotificationPreferences
				reset.Thresholds = domain.NotificationThresholds{}
				params.NotificationPreferences = &reset
			}
		}

		var err error
		settings, err = s.repo.UpdateSettings(ctx, userID, params)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("user_settings", "Update", err)
	}
	if settings == nil {
		return nil, domain.NewNotFoundError("user_settings", "Update",
			fmt.Errorf("user %s not found", userID))
	}
	return settings, nil
}

func dedupeStrings(in []string) []string {
	if len(in) == 0 {
		return in
	}
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
