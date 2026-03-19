package fcm

import (
	"context"
	"time"

	"firebase.google.com/go/v4/messaging"

	"github.com/shobi/raydar-backend/internal/domain"
)

func (p *Provider) Send(ctx context.Context, n domain.Notification) (*domain.DeliveryReceipt, *domain.ProviderError) {
	msg := &messaging.Message{
		Notification: &messaging.Notification{
			Title: n.Title,
			Body:  n.Body,
		},
		Data: n.Data,
	}

	switch {
	case n.Topic != "":
		msg.Topic = n.Topic
	case n.Recipient != "":
		msg.Token = n.Recipient
	default:
		return nil, domain.NewValidationError(ProviderName, "Send",
			"either recipient or topic must be set", nil)
	}

	messageID, err := p.client.Send(ctx, msg)
	if err != nil {
		return nil, classifyError("Send", err)
	}

	return &domain.DeliveryReceipt{
		ReceiptID: messageID,
		Provider:  ProviderName,
		SentAt:    time.Now(),
	}, nil
}

func (p *Provider) CheckStatus(_ context.Context, _ string) (*domain.DeliveryStatus, *domain.ProviderError) {
	return nil, domain.NewValidationError(ProviderName, "CheckStatus",
		"FCM does not support delivery status checks", nil)
}
