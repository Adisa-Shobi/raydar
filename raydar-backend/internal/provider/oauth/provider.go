package oauth

import (
	"context"

	"github.com/shobi/raydar-backend/internal/domain"
)

type OAuthProvider interface {
	Name() string
	GetAuthURL(state string) string
	ExchangeCode(ctx context.Context, code string) (*domain.OAuthToken, *domain.ProviderError)
	RefreshToken(ctx context.Context, refreshToken string) (*domain.OAuthToken, *domain.ProviderError)
	RevokeToken(ctx context.Context, token string) *domain.ProviderError
}
