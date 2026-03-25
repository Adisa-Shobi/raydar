package service

import (
	"context"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/domain"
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
	currencies, err := s.repo.List(ctx)
	if err != nil {
		return nil, domain.NewInternalError("currency", "List", err)
	}
	return currencies, nil
}
