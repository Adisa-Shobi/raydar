package email

import (
	"context"

	"github.com/shobi/stash-backend/internal/domain"
)

type EmailProvider interface {
	Name() string

	GetAuthURL(state string) string
	ExchangeCode(ctx context.Context, code string) (*domain.OAuthToken, *domain.ProviderError)
	RefreshToken(ctx context.Context, refreshToken string) (*domain.OAuthToken, *domain.ProviderError)
	RevokeToken(ctx context.Context, token string) *domain.ProviderError

	Subscribe(ctx context.Context, accessToken string) (*domain.EmailSubscription, *domain.ProviderError)
	Unsubscribe(ctx context.Context, accessToken string) *domain.ProviderError

	ListMessages(ctx context.Context, accessToken, query string, maxResults int) ([]domain.EmailMessage, *domain.ProviderError)
	GetMessage(ctx context.Context, accessToken, messageID string) (*domain.EmailMessage, *domain.ProviderError)

	ParseNotification(data []byte) (*domain.PushNotification, *domain.ProviderError)
	BuildSenderQuery(addresses []string) string
}
