package email

import (
	"context"

	"github.com/shobi/raydar-backend/internal/domain"
)

type EmailProvider interface {
	Name() string
	OAuthProvider() string

	Subscribe(ctx context.Context, accessToken string) (*domain.EmailSubscription, *domain.ProviderError)
	Unsubscribe(ctx context.Context, accessToken string) *domain.ProviderError

	ListMessages(ctx context.Context, accessToken, query string, maxResults int) ([]domain.EmailMessage, *domain.ProviderError)
	GetMessage(ctx context.Context, accessToken, messageID string) (*domain.EmailMessage, *domain.ProviderError)

	ParseNotification(data []byte) (*domain.PushNotification, *domain.ProviderError)
	BuildSenderQuery(addresses []string) string
	BuildSubjectQuery(prefix string) string
}
