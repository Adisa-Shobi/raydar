package service

import (
	"context"
	"log/slog"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/provider"
	"github.com/shobi/stash-backend/internal/provider/email"
	oauthRepo "github.com/shobi/stash-backend/internal/repository/oauth"
)

type EmailService struct {
	providers    *provider.Registry[email.EmailProvider]
	oauthSvc     *OAuthService
	repo         oauthRepo.Repository
	logger       *slog.Logger
	oauthToEmail map[string]string // OAuth provider name -> email provider name
}

func NewEmailService(
	providers *provider.Registry[email.EmailProvider],
	oauthSvc *OAuthService,
	repo oauthRepo.Repository,
	logger *slog.Logger,
	oauthToEmail map[string]string,
) *EmailService {
	return &EmailService{
		providers:    providers,
		oauthSvc:     oauthSvc,
		repo:         repo,
		logger:       logger,
		oauthToEmail: oauthToEmail,
	}
}

func (s *EmailService) getProvider(name string) (email.EmailProvider, *domain.ProviderError) {
	p, err := s.providers.Get(name)
	if err != nil {
		return nil, domain.NewValidationError("email", "getProvider",
			"unsupported email provider: "+name, nil)
	}
	return p, nil
}

// resolveEmailProvider maps an OAuth provider name to the corresponding email
// provider name. Falls back to the input if no mapping exists.
func (s *EmailService) resolveEmailProvider(oauthProvider string) string {
	if mapped, ok := s.oauthToEmail[oauthProvider]; ok {
		return mapped
	}
	return oauthProvider
}

// SubscribeWatch gets an access token via OAuthService, calls provider.Subscribe,
// and stores the subscription ID in the DB.
// oauthProvider is the OAuth provider name (e.g. "google").
func (s *EmailService) SubscribeWatch(ctx context.Context, userID, oauthProvider string) *domain.ProviderError {
	emailProvider := s.resolveEmailProvider(oauthProvider)

	p, provErr := s.getProvider(emailProvider)
	if provErr != nil {
		return provErr
	}
	
	accessToken, provErr := s.oauthSvc.GetAccessToken(ctx, userID, oauthProvider, false)
	if provErr != nil {
		return provErr
	}
	

	sub, provErr := p.Subscribe(ctx, accessToken)
	if provErr != nil {
		return provErr
	}

	if err := s.repo.UpdateSubscription(ctx, userID, oauthProvider, sub.SubscriptionID); err != nil {
		return domain.NewInternalError("email", "SubscribeWatch", err)
	}

	s.logger.InfoContext(ctx, "watch subscription created",
		"user_id", userID, "oauth_provider", oauthProvider,
		"email_provider", emailProvider, "subscription_id", sub.SubscriptionID)
	return nil
}

// UnsubscribeWatch gets an access token and calls provider.Unsubscribe.
// Best-effort: errors are logged but not returned.
// oauthProvider is the OAuth provider name (e.g. "google").
func (s *EmailService) UnsubscribeWatch(ctx context.Context, userID, oauthProvider string) {
	emailProvider := s.resolveEmailProvider(oauthProvider)

	p, provErr := s.getProvider(emailProvider)
	if provErr != nil {
		s.logger.WarnContext(ctx, "unsubscribe: unknown provider", "provider", emailProvider)
		return
	}

	accessToken, provErr := s.oauthSvc.GetAccessToken(ctx, userID, oauthProvider, false)
	if provErr != nil {
		s.logger.WarnContext(ctx, "unsubscribe: failed to get access token",
			"user_id", userID, "provider", oauthProvider, "error", provErr)
		return
	}

	if provErr := p.Unsubscribe(ctx, accessToken); provErr != nil {
		s.logger.WarnContext(ctx, "unsubscribe: provider call failed",
			"user_id", userID, "provider", oauthProvider, "error", provErr)
	}
}

// RenewWatches iterates all connected users and re-subscribes their watches.
// DB connections store the OAuth provider name; this maps to the email provider internally.
func (s *EmailService) RenewWatches(ctx context.Context) {
	connections, err := s.repo.ListConnected(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "renew watches: failed to list connections", "error", err)
		return
	}

	for _, conn := range connections {
		emailProvider := s.resolveEmailProvider(conn.Provider)
		if _, err := s.providers.Get(emailProvider); err != nil {
			continue
		}

		if provErr := s.SubscribeWatch(ctx, conn.UserID, conn.Provider); provErr != nil {
			s.logger.WarnContext(ctx, "renew watches: subscription failed",
				"user_id", conn.UserID, "provider", conn.Provider, "error", provErr)
		}
	}
}

// HandleNotification parses a Pub/Sub push and logs it.
// emailProvider is the email provider name (e.g. "gmail"), as used in the webhook URL.
func (s *EmailService) HandleNotification(ctx context.Context, emailProvider string, data []byte) *domain.ProviderError {
	p, provErr := s.getProvider(emailProvider)
	if provErr != nil {
		return provErr
	}

	notif, provErr := p.ParseNotification(data)
	if provErr != nil {
		return provErr
	}

	s.logger.InfoContext(ctx, "push notification received",
		"provider", emailProvider,
		"email", notif.EmailAddress,
		"history_id", notif.HistoryID)

	return nil
}
