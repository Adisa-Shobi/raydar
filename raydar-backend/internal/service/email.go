package service

import (
	"context"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	oauthRepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"golang.org/x/sync/singleflight"
)

type EmailService struct {
	providers *provider.Registry[email.EmailProvider]
	oauthSvc  *OAuthService
	repo      oauthRepo.Repository
	logger    *slog.Logger
	sf        singleflight.Group
}

func NewEmailService(
	providers *provider.Registry[email.EmailProvider],
	oauthSvc *OAuthService,
	repo oauthRepo.Repository,
	logger *slog.Logger,
) *EmailService {
	return &EmailService{
		providers: providers,
		oauthSvc:  oauthSvc,
		repo:      repo,
		logger:    logger,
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

// resolveEmailProvider finds the email provider whose OAuthProvider() matches
// the given OAuth provider name. Falls back to the input if no match is found.
func (s *EmailService) resolveEmailProvider(oauthProvider string) string {
	for _, name := range s.providers.List() {
		p, err := s.providers.Get(name)
		if err != nil {
			continue
		}
		if p.OAuthProvider() == oauthProvider {
			return name
		}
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

	if err := rls.Do(ctx, func(ctx context.Context) error {
		return s.repo.UpdateSubscription(ctx, userID, oauthProvider, sub.SubscriptionID)
	}); err != nil {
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
// DB connections store the OAuth provider name; this resolves to the email provider
// by scanning the registry for a provider whose OAuthProvider() matches.
func (s *EmailService) RenewWatches(ctx context.Context) {
	_, _, _ = s.sf.Do("renew", func() (any, error) {
		// ponytail: WithoutTx — this outlives any request tx and fans out
		// across every connected user, not just the caller's. Admin principal
		// since it lists connections cross-tenant.
		freshCtx := rls.WithPrincipal(database.WithoutTx(context.WithoutCancel(ctx)), "", true)
		var connections []oauthRepo.Connection
		err := rls.Do(freshCtx, func(ctx context.Context) error {
			var err error
			connections, err = s.repo.ListConnected(ctx)
			return err
		})
		if err != nil {
			s.logger.ErrorContext(freshCtx, "renew watches: failed to list connections", "error", err)
			return nil, nil
		}

		for _, conn := range connections {
			emailProvider := s.resolveEmailProvider(conn.Provider)
			if _, err := s.providers.Get(emailProvider); err != nil {
				continue
			}

			if provErr := s.SubscribeWatch(freshCtx, conn.UserID, conn.Provider); provErr != nil {
				s.logger.WarnContext(freshCtx, "renew watches: subscription failed",
					"user_id", conn.UserID, "provider", conn.Provider, "error", provErr)
			}
		}

		return nil, nil
	})
}
