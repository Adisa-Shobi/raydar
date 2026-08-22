package service

import (
	"context"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/repository/currency"
)

type CurrencyService struct {
	repo   currency.Repository
	logger *slog.Logger
}

func NewCurrencyService(repo currency.Repository, logger *slog.Logger) *CurrencyService {
	return &CurrencyService{repo: repo, logger: logger}
}

func (s *CurrencyService) List(ctx context.Context) ([]domain.Currency, *domain.ProviderError) {
	var currencies []domain.Currency
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		currencies, err = s.repo.List(ctx)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("currency", "List", err)
	}
	return currencies, nil
}
