package gmail

import (
	"github.com/shobi/stash-backend/internal/core/config"
	"github.com/shobi/stash-backend/internal/provider/email"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const ProviderName = "gmail"

const defaultAPIBase = "https://gmail.googleapis.com/gmail/v1"

var _ email.EmailProvider = (*Provider)(nil)

type Provider struct {
	oauth       oauth2.Config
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
		oauth: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Endpoint:     google.Endpoint,
			Scopes:       []string{"https://www.googleapis.com/auth/gmail.readonly"},
		},
		pubsubTopic: cfg.PubSubTopic,
		baseURL:     baseURL,
	}
}

func (p *Provider) Name() string { return ProviderName }
