package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/money"
	"github.com/shobi/raydar-backend/internal/provider/exchangerate"
	"golang.org/x/sync/singleflight"
)

// RateCache abstracts rate storage so implementations can be swapped (e.g. Redis vs in-memory for tests).
type RateCache interface {
	Get(ctx context.Context, from, to string) (*domain.ExchangeRate, error)
	SetBatch(ctx context.Context, rates []domain.ExchangeRate, ttl time.Duration) error
}

type ConvertResult struct {
	ConvertedAmount decimal.Decimal
	Rate            float64
}

type ConvertBatchItem struct {
	Amount   decimal.Decimal
	Currency string
}

type ExchangeRateService struct {
	provider exchangerate.ExchangeRateProvider
	cache    RateCache
	ttl      time.Duration
	logger   *slog.Logger
	sf       singleflight.Group
}

func NewExchangeRateService(provider exchangerate.ExchangeRateProvider, cache RateCache, ttl time.Duration, logger *slog.Logger) *ExchangeRateService {
	return &ExchangeRateService{
		provider: provider,
		cache:    cache,
		ttl:      ttl,
		logger:   logger,
	}
}

// Convert returns nil if the rate is unavailable (best-effort contract).
// targetDP is the target currency's decimal places, used for half-up rounding.
func (s *ExchangeRateService) Convert(ctx context.Context, amount decimal.Decimal, from, to string, targetDP int32) *ConvertResult {
	rate := s.getRate(ctx, from, to)
	if rate == nil {
		return nil
	}
	return &ConvertResult{
		ConvertedAmount: money.Convert(amount, rate.Rate, targetDP),
		Rate:            rate.Rate,
	}
}

// ConvertBatch converts each item to the target currency.
// Results are parallel to items; nil entries indicate unavailable rates.
// targetDP is the target currency's decimal places, used for half-up rounding.
func (s *ExchangeRateService) ConvertBatch(ctx context.Context, items []ConvertBatchItem, to string, targetDP int32) []*ConvertResult {
	results := make([]*ConvertResult, len(items))
	rateBySource := map[string]*domain.ExchangeRate{}

	for i, item := range items {
		if item.Currency == to {
			results[i] = &ConvertResult{
				ConvertedAmount: item.Amount.Round(targetDP),
				Rate:            1.0,
			}
			continue
		}

		rate, ok := rateBySource[item.Currency]
		if !ok {
			rate = s.getRate(ctx, item.Currency, to)
			rateBySource[item.Currency] = rate
		}

		if rate == nil {
			continue
		}

		results[i] = &ConvertResult{
			ConvertedAmount: money.Convert(item.Amount, rate.Rate, targetDP),
			Rate:            rate.Rate,
		}
	}

	return results
}

// RatesTo returns from→base multipliers; a currency with no available rate is omitted.
// Each getRate call is expected to hit the in-memory cache (populated by the
// periodic FetchAllRates background loop), so the sequential loop is ~one
// map lookup per currency rather than a provider round-trip.
func (s *ExchangeRateService) RatesTo(ctx context.Context, base string, from []string) map[string]decimal.Decimal {
	rates := make(map[string]decimal.Decimal, len(from))
	for _, code := range from {
		if _, ok := rates[code]; ok {
			continue
		}
		rate := s.getRate(ctx, code, base)
		if rate == nil {
			continue
		}
		rates[code] = decimal.NewFromFloat(rate.Rate)
	}
	return rates
}

// getRate resolves the exchange rate between two currencies.
// Returns nil on failure (never errors — best-effort).
func (s *ExchangeRateService) getRate(ctx context.Context, from, to string) *domain.ExchangeRate {
	if from == to {
		return &domain.ExchangeRate{
			From: from,
			To:   to,
			Rate: 1.0,
		}
	}

	// Try cached cross-rate first.
	if rate := s.lookupCrossRate(ctx, from, to); rate != nil {
		return rate
	}

	// Cache miss — refresh from provider and retry.
	v, err, _ := s.sf.Do("refresh", func() (any, error) {
		return s.refreshCache(context.WithoutCancel(ctx))
	})
	if err != nil {
		s.logger.WarnContext(ctx, "exchange rate cache refresh failed", "error", err)
		return nil
	}
	rates := v.([]domain.ExchangeRate)

	// Try cache again (works when SetBatch succeeded).
	if rate := s.lookupCrossRate(ctx, from, to); rate != nil {
		return rate
	}

	// Fallback: compute from in-memory rates (handles cache write failure).
	return crossRateFromMemory(rates, from, to)
}

// lookupCrossRate computes from→to using two USD-base rates from the cache.
func (s *ExchangeRateService) lookupCrossRate(ctx context.Context, from, to string) *domain.ExchangeRate {
	fromRate := s.getUSDRate(ctx, from)
	if fromRate == nil {
		return nil
	}
	toRate := s.getUSDRate(ctx, to)
	if toRate == nil {
		return nil
	}

	if fromRate.Rate == 0 {
		return nil
	}

	return &domain.ExchangeRate{
		From: from,
		To:   to,
		Rate: toRate.Rate / fromRate.Rate,
	}
}

// getUSDRate returns the cached USD→currency rate, or identity for "USD".
func (s *ExchangeRateService) getUSDRate(ctx context.Context, currency string) *domain.ExchangeRate {
	if currency == "USD" {
		return &domain.ExchangeRate{
			From: "USD",
			To:   "USD",
			Rate: 1.0,
		}
	}

	rate, err := s.cache.Get(ctx, "USD", currency)
	if err != nil {
		s.logger.WarnContext(ctx, "cache get failed", "currency", currency, "error", err)
		return nil
	}
	return rate
}

// refreshCache fetches all USD-base rates from the provider and writes them to the cache.
// Returns the fetched rates so callers can fall back to in-memory lookup if the cache write fails.
func (s *ExchangeRateService) refreshCache(ctx context.Context) ([]domain.ExchangeRate, error) {
	rates, provErr := s.provider.FetchAllRates(ctx)
	if provErr != nil {
		return nil, provErr
	}

	if err := s.cache.SetBatch(ctx, rates, s.ttl); err != nil {
		s.logger.WarnContext(ctx, "cache set failed (non-fatal)", "error", err)
	}

	return rates, nil
}

// crossRateFromMemory computes a from→to cross-rate using USD-base rates from an in-memory slice.
func crossRateFromMemory(rates []domain.ExchangeRate, from, to string) *domain.ExchangeRate {
	var fromRate, toRate float64
	var foundFrom, foundTo bool

	if from == "USD" {
		fromRate = 1.0
		foundFrom = true
	}
	if to == "USD" {
		toRate = 1.0
		foundTo = true
	}

	for i := range rates {
		if rates[i].From == "USD" && rates[i].To == from {
			fromRate = rates[i].Rate
			foundFrom = true
		}
		if rates[i].From == "USD" && rates[i].To == to {
			toRate = rates[i].Rate
			foundTo = true
		}
		if foundFrom && foundTo {
			break
		}
	}

	if !foundFrom || !foundTo || fromRate == 0 {
		return nil
	}

	return &domain.ExchangeRate{
		From: from,
		To:   to,
		Rate: toRate / fromRate,
	}
}
