package exchangerate

import (
	"context"

	"github.com/shobi/raydar-backend/internal/domain"
)

type ExchangeRateProvider interface {
	Name() string
	GetCurrentRate(ctx context.Context, from, to string) (*domain.ExchangeRate, *domain.ProviderError)
	GetBatchRates(ctx context.Context, pairs [][2]string) ([]domain.ExchangeRate, *domain.ProviderError)
	FetchAllRates(ctx context.Context) ([]domain.ExchangeRate, *domain.ProviderError)
}
