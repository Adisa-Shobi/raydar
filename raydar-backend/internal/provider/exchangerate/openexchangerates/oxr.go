package openexchangerates

import (
	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/provider/exchangerate"
)

const ProviderName = "openexchangerates"

var _ exchangerate.ExchangeRateProvider = (*Provider)(nil)

type Provider struct {
	appID   string
	baseURL string
}

func New(cfg config.OpenExchangeRatesConfig) *Provider {
	return newProvider(cfg, cfg.BaseURL)
}

// NewWithBaseURL creates a Provider with a custom API base URL (for testing).
func NewWithBaseURL(cfg config.OpenExchangeRatesConfig, baseURL string) *Provider {
	return newProvider(cfg, baseURL)
}

func newProvider(cfg config.OpenExchangeRatesConfig, baseURL string) *Provider {
	return &Provider{
		appID:   cfg.AppID,
		baseURL: baseURL,
	}
}

func (p *Provider) Name() string { return ProviderName }
