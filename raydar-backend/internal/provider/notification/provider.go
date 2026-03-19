package notification

import (
	"context"

	"github.com/shobi/raydar-backend/internal/domain"
)

type NotificationProvider interface {
	Name() string
	SupportsType(t domain.NotificationType) bool
	Send(ctx context.Context, n domain.Notification) (*domain.DeliveryReceipt, *domain.ProviderError)
	CheckStatus(ctx context.Context, receiptID string) (*domain.DeliveryStatus, *domain.ProviderError)
}
