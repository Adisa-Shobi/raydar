package openexchangerates

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
)

type latestResponse struct {
	Base      string             `json:"base"`
	Timestamp int64              `json:"timestamp"`
	Rates     map[string]float64 `json:"rates"`
}

func (p *Provider) fetchLatest(ctx context.Context) (*latestResponse, *domain.ProviderError) {
	urlStr := fmt.Sprintf("%s/latest.json?app_id=%s", p.baseURL, p.appID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, domain.NewInternalError(ProviderName, "fetchLatest", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, domain.NewUnavailableError(ProviderName, "fetchLatest", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, classifyAPIError(resp, "fetchLatest")
	}

	var data latestResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, domain.NewInternalError(ProviderName, "fetchLatest", err)
	}

	return &data, nil
}

func computeRate(data *latestResponse, from, to string) (float64, *domain.ProviderError) {
	if from == to {
		return 1.0, nil
	}

	// OXR returns rates relative to USD.
	// USD→X: direct lookup
	// X→USD: 1 / X_rate
	// X→Y:   Y_rate / X_rate

	var fromRate, toRate float64

	if from == data.Base {
		fromRate = 1.0
	} else {
		r, ok := data.Rates[from]
		if !ok {
			return 0, domain.NewValidationError(ProviderName, "computeRate",
				fmt.Sprintf("unsupported currency: %s", from), nil)
		}
		fromRate = r
	}

	if to == data.Base {
		toRate = 1.0
	} else {
		r, ok := data.Rates[to]
		if !ok {
			return 0, domain.NewValidationError(ProviderName, "computeRate",
				fmt.Sprintf("unsupported currency: %s", to), nil)
		}
		toRate = r
	}

	return toRate / fromRate, nil
}

func (p *Provider) GetCurrentRate(ctx context.Context, from, to string) (*domain.ExchangeRate, *domain.ProviderError) {
	data, provErr := p.fetchLatest(ctx)
	if provErr != nil {
		return nil, provErr
	}

	rate, provErr := computeRate(data, from, to)
	if provErr != nil {
		return nil, provErr
	}

	now := time.Now()
	return &domain.ExchangeRate{
		From:       from,
		To:         to,
		Rate:       rate,
		Source:     ProviderName,
		FetchedAt:  now,
		ValidUntil: now.Add(1 * time.Hour),
	}, nil
}

func (p *Provider) FetchAllRates(ctx context.Context) ([]domain.ExchangeRate, *domain.ProviderError) {
	data, provErr := p.fetchLatest(ctx)
	if provErr != nil {
		return nil, provErr
	}

	now := time.Now()
	rates := make([]domain.ExchangeRate, 0, len(data.Rates))

	for currency, rate := range data.Rates {
		rates = append(rates, domain.ExchangeRate{
			From:       data.Base,
			To:         currency,
			Rate:       rate,
			Source:     ProviderName,
			FetchedAt:  now,
			ValidUntil: now.Add(1 * time.Hour),
		})
	}

	return rates, nil
}

func (p *Provider) GetBatchRates(ctx context.Context, pairs [][2]string) ([]domain.ExchangeRate, *domain.ProviderError) {
	if len(pairs) == 0 {
		return nil, nil
	}

	data, provErr := p.fetchLatest(ctx)
	if provErr != nil {
		return nil, provErr
	}

	now := time.Now()
	results := make([]domain.ExchangeRate, 0, len(pairs))

	for _, pair := range pairs {
		rate, provErr := computeRate(data, pair[0], pair[1])
		if provErr != nil {
			return nil, provErr
		}
		results = append(results, domain.ExchangeRate{
			From:       pair[0],
			To:         pair[1],
			Rate:       rate,
			Source:     ProviderName,
			FetchedAt:  now,
			ValidUntil: now.Add(1 * time.Hour),
		})
	}

	return results, nil
}
