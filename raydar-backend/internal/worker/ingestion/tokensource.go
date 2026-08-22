package ingestion

import (
	"context"
	"fmt"

	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/service"
)

// TokenSource encapsulates the stateful caching and refreshing of an OAuth access token
// to avoid repeated database lookups during batch processing.
type TokenSource struct {
	oauthSvc     *service.OAuthService
	userID       string
	providerName string
	currentToken string
}

// NewTokenSource initializes a TokenSource by fetching the initial valid token.
func NewTokenSource(ctx context.Context, oauthSvc *service.OAuthService, userID, providerName string) (*TokenSource, error) {
	tok, err := oauthSvc.GetAccessToken(rls.WithPrincipal(ctx, userID, false), userID, providerName, false)
	if err != nil {
		return nil, fmt.Errorf("get initial access token: %w", err)
	}
	return &TokenSource{
		oauthSvc:     oauthSvc,
		userID:       userID,
		providerName: providerName,
		currentToken: tok,
	}, nil
}

// Token returns the currently cached token, or forces a refresh if forceRefresh is true.
func (t *TokenSource) Token(ctx context.Context, forceRefresh bool) (string, error) {
	if !forceRefresh {
		return t.currentToken, nil
	}

	tok, err := t.oauthSvc.GetAccessToken(rls.WithPrincipal(ctx, t.userID, false), t.userID, t.providerName, true)
	if err != nil {
		return "", fmt.Errorf("refresh access token: %w", err)
	}

	t.currentToken = tok
	return tok, nil
}
