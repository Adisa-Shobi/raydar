package resend

import (
	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/provider/mailer"
)

const ProviderName = "resend"

var _ mailer.MailerProvider = (*Provider)(nil)

type Provider struct {
	apiKey      string
	fromAddress string
	baseURL     string
}

func New(cfg config.ResendConfig) *Provider {
	return newProvider(cfg, "https://api.resend.com")
}

// NewWithBaseURL creates a Provider with a custom API base URL (for testing).
func NewWithBaseURL(cfg config.ResendConfig, baseURL string) *Provider {
	return newProvider(cfg, baseURL)
}

func newProvider(cfg config.ResendConfig, baseURL string) *Provider {
	return &Provider{
		apiKey:      cfg.APIKey,
		fromAddress: cfg.FromAddress,
		baseURL:     baseURL,
	}
}

func (p *Provider) Name() string { return ProviderName }
