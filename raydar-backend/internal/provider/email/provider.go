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
	// GetMessageMetadata fetches only the From header, not the body. Used for
	// sender discovery, where we tally who emails the user without reading content.
	GetMessageMetadata(ctx context.Context, accessToken, messageID string) (*domain.EmailMessage, *domain.ProviderError)

	ParseNotification(data []byte) (*domain.PushNotification, *domain.ProviderError)
	// BuildSenderQueries returns one query per non-empty group: addresses as-is,
	// and bulkFiltered with promotional mail excluded from the result.
	BuildSenderQueries(addresses, bulkFiltered []string) []string
	BuildSubjectQuery(prefix string) string
	// BuildDiscoveryQuery returns a broad recency-only query (no keyword filtering)
	// used to sample the inbox for sender discovery.
	BuildDiscoveryQuery(afterEpoch int64) string
}
