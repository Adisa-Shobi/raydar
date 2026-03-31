package gmail

import (
	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/provider/email"
)

const ProviderName = "gmail"
const OAuthProviderName = "google"

const defaultAPIBase = "https://gmail.googleapis.com/gmail/v1"

var _ email.EmailProvider = (*Provider)(nil)

type Provider struct {
	pubsubTopic string
	baseURL     string
}

func New(cfg config.GmailConfig) *Provider {
	return newProvider(cfg, defaultAPIBase)
}

// NewWithBaseURL creates a Provider with a custom API base URL (for testing).
func NewWithBaseURL(cfg config.GmailConfig, baseURL string) *Provider {
	return newProvider(cfg, baseURL)
}

func newProvider(cfg config.GmailConfig, baseURL string) *Provider {
	return &Provider{
		pubsubTopic: cfg.PubSubTopic,
		baseURL:     baseURL,
	}
}

func (p *Provider) Name() string         { return ProviderName }

func (p *Provider) OAuthProvider() string { return OAuthProviderName }
