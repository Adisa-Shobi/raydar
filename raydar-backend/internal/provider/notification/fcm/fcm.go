package fcm

import (
	"context"
	"fmt"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/notification"
)

const ProviderName = "fcm"

var _ notification.NotificationProvider = (*Provider)(nil)

type Provider struct {
	client Sender
}

// Sender abstracts messaging.Client.Send for testability.
type Sender interface {
	Send(ctx context.Context, msg *messaging.Message) (string, error)
}

func New(ctx context.Context, cfg config.FCMConfig) (*Provider, error) {
	var opt option.ClientOption
	if cfg.JSONCreds != "" {
		opt = option.WithCredentialsJSON([]byte(cfg.JSONCreds))
	} else  {
		opt = option.WithCredentialsFile(cfg.CredentialsFile)
	} 

	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		return nil, fmt.Errorf("initializing firebase app: %w", err)
	}

	client, err := app.Messaging(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating messaging client: %w", err)
	}

	return &Provider{client: client}, nil
}

// NewTestProvider creates a Provider with a custom Sender (for testing).
func NewTestProvider(s Sender) *Provider {
	return &Provider{client: s}
}

func (p *Provider) Name() string { return ProviderName }

func (p *Provider) SupportsType(t domain.NotificationType) bool {
	return t == domain.NotificationPush
}
