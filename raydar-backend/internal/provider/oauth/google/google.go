package google

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/shobi/raydar-backend/internal/domain"
	oauthProvider "github.com/shobi/raydar-backend/internal/provider/oauth"
	"golang.org/x/oauth2"
	googleOAuth "golang.org/x/oauth2/google"
)

const ProviderName = "google"

const gmailReadonlyScope = "https://www.googleapis.com/auth/gmail.readonly"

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
		scopes = []string{
			gmailReadonlyScope,
			"https://www.googleapis.com/auth/userinfo.email",
		}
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
	if !hasScope(tok, gmailReadonlyScope) {
		return nil, domain.NewAuthorizationError(ProviderName, "ExchangeCode",
			fmt.Errorf("gmail.readonly scope not granted by user"))
	}

	dt := tokenToDomain(tok)
	email, err := emailFromIDToken(tok)
	if err != nil {
		return nil, domain.NewInternalError(ProviderName, "ExchangeCode",
			fmt.Errorf("extracting email from id_token: %w", err))
	}
	dt.Email = email
	return dt, nil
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

// hasScope checks whether the token response contains the given scope.
// Google returns granted scopes as a space-separated string in the "scope" extra field.
func hasScope(tok *oauth2.Token, scope string) bool {
	granted, _ := tok.Extra("scope").(string)
	for _, s := range strings.Split(granted, " ") {
		if s == scope {
			return true
		}
	}
	return false
}

// emailFromIDToken extracts the email claim from the id_token JWT payload.
func emailFromIDToken(tok *oauth2.Token) (string, error) {
	raw, ok := tok.Extra("id_token").(string)
	if !ok || raw == "" {
		return "", fmt.Errorf("no id_token in token response")
	}
	parts := strings.SplitN(raw, ".", 3)
	if len(parts) < 2 {
		return "", fmt.Errorf("malformed id_token")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("decoding id_token payload: %w", err)
	}
	var claims struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", fmt.Errorf("parsing id_token claims: %w", err)
	}
	if claims.Email == "" {
		return "", fmt.Errorf("id_token missing email claim")
	}
	return claims.Email, nil
}

func tokenToDomain(tok *oauth2.Token) *domain.OAuthToken {
	return &domain.OAuthToken{
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		ExpiresAt:    tok.Expiry,
	}
}
