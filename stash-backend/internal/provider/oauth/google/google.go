package google

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/shobi/stash-backend/internal/domain"
	oauthProvider "github.com/shobi/stash-backend/internal/provider/oauth"
	"golang.org/x/oauth2"
	googleOAuth "golang.org/x/oauth2/google"
)

const ProviderName = "google"

var _ oauthProvider.OAuthProvider = (*Provider)(nil)

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

type Provider struct {
	oauth oauth2.Config
}

func New(cfg Config) *Provider {
	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = []string{"https://www.googleapis.com/auth/gmail.readonly"}
	}

	return &Provider{
		oauth: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Endpoint:     googleOAuth.Endpoint,
			Scopes:       scopes,
		},
	}
}

func (p *Provider) Name() string { return ProviderName }

func (p *Provider) GetAuthURL(state string) string {
	return p.oauth.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
}

func (p *Provider) ExchangeCode(ctx context.Context, code string) (*domain.OAuthToken, *domain.ProviderError) {
	tok, err := p.oauth.Exchange(ctx, code)
	if err != nil {
		return nil, domain.NewAuthenticationError(ProviderName, "ExchangeCode", err)
	}
	return tokenToDomain(tok), nil
}

func (p *Provider) RefreshToken(ctx context.Context, refreshToken string) (*domain.OAuthToken, *domain.ProviderError) {
	src := p.oauth.TokenSource(ctx, &oauth2.Token{RefreshToken: refreshToken})
	tok, err := src.Token()
	if err != nil {
		return nil, domain.NewAuthenticationError(ProviderName, "RefreshToken", err)
	}
	return tokenToDomain(tok), nil
}

func (p *Provider) RevokeToken(ctx context.Context, token string) *domain.ProviderError {
	resp, err := http.PostForm("https://oauth2.googleapis.com/revoke",
		url.Values{"token": {token}})
	if err != nil {
		return domain.NewUnavailableError(ProviderName, "RevokeToken", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return domain.NewInternalError(ProviderName, "RevokeToken",
			fmt.Errorf("revoke returned HTTP %d", resp.StatusCode))
	}
	return nil
}

func tokenToDomain(tok *oauth2.Token) *domain.OAuthToken {
	return &domain.OAuthToken{
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		ExpiresAt:    tok.Expiry,
	}
}
