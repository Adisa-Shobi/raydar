package mailer

import (
	"context"

	"github.com/shobi/raydar-backend/internal/domain"
)

type MailerProvider interface {
	Name() string
	Send(ctx context.Context, msg domain.MailMessage) (*domain.MailReceipt, *domain.ProviderError)
}
