package ingestion

import (
	"context"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/email"
)

// accountWork bundles everything needed to process messages for one connected account.
type accountWork struct {
	providerName  string
	provider      email.EmailProvider
	accessToken   string
	messages      []domain.EmailMessage
	configByEmail map[string]domain.SenderConfiguration
}

// RunScan fetches messages for all of a user's connected accounts,
// and processes them in chunks, reporting progress.
//
// RLS: ctx is expected to already carry a user-scoped tx (the HTTP middleware
// for onboarding mounted it); runAsUserIfPool reuses it.
func (s *Service) RunScan(ctx context.Context, userID string, afterEpoch int64, progress func(progress int, metadata map[string]any)) (int, error) {
	log := s.logger.With("user_id", userID)

	var total int
	err := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		conns, err := s.oauthRepo.ListProviders(ctx, userID)
		if err != nil {
			log.ErrorContext(ctx, "failed to list connected emails", "error", err)
			return fmt.Errorf("list connected emails: %w", err)
		}
		if len(conns) == 0 {
			return fmt.Errorf("%w: no connected email accounts found", asynq.SkipRetry)
		}

		syncPoint := time.Now()
		var work []accountWork

		for _, conn := range conns {
			emailProvName := s.ResolveEmailProviderName(conn.Provider)
			if emailProvName == "" {
				log.WarnContext(ctx, "no email provider for oauth provider",
					"oauth_provider", conn.Provider)
				continue
			}

			p, pErr := s.providers.Get(emailProvName)
			if pErr != nil {
				log.ErrorContext(ctx, "failed to get email provider",
					"provider", emailProvName, "error", pErr)
				continue
			}

			accessToken, provErr := s.oauthSvc.GetAccessToken(ctx, userID, p.OAuthProvider(), false)
			if provErr != nil {
				log.ErrorContext(ctx, "failed to get access token",
					"provider", emailProvName, "error", provErr)
				continue
			}

			configs, cfgErr := s.senderRepo.ListActiveConfigs(ctx, userID, emailProvName)
			if cfgErr != nil {
				log.ErrorContext(ctx, "failed to list sender configs",
					"provider", emailProvName, "error", cfgErr)
				continue
			}

			configByEmail, addresses := buildConfigMap(configs)
			// Onboarding imports transactions only — never RDR- (worker's job).
			query := buildSenderQuery(p, addresses, afterEpoch)
			if query == "" {
				continue
			}

			messages, listErr := p.ListMessages(ctx, accessToken, query, scanMaxMessages)
			if listErr != nil {
				log.ErrorContext(ctx, "failed to list messages",
					"provider", emailProvName, "error", listErr)
				continue
			}

			if len(messages) == 0 {
				continue
			}

			work = append(work, accountWork{
				providerName:  emailProvName,
				provider:      p,
				accessToken:   accessToken,
				messages:      messages,
				configByEmail: configByEmail,
			})
		}

		if len(work) == 0 {
			return nil
		}

		total = s.processWork(ctx, userID, syncPoint, work, progress)
		return nil
	})

	return total, err
}

func (s *Service) processWork(ctx context.Context, userID string, syncPoint time.Time, work []accountWork, progress func(progress int, metadata map[string]any)) int {
	log := s.logger.With("user_id", userID)
	
	var totalMessages int
	for _, w := range work {
		totalMessages += len(w.messages)
	}

	var totalProcessed int
	var currentMessageCount int

	for _, w := range work {
		for i := 0; i < len(w.messages); i += maxMessagesPerFetch {
			end := i + maxMessagesPerFetch
			if end > len(w.messages) {
				end = len(w.messages)
			}
			chunk := w.messages[i:end]
			processed := s.processMessages(ctx, log, userID, w.provider, w.accessToken, chunk, w.configByEmail)
			
			totalProcessed += processed
			currentMessageCount += len(chunk)

			if progress != nil {
				pct := 0
				if totalMessages > 0 {
					pct = (currentMessageCount * 100) / totalMessages
					if pct > 99 {
						pct = 99 // Reserve 100 for actual completion
					}
				}
				progress(pct, map[string]any{"processed": totalProcessed})
			}
		}

		if err := s.oauthRepo.UpdateLastSyncTo(ctx, userID, w.provider.OAuthProvider(), syncPoint); err != nil {
			log.ErrorContext(ctx, "failed to update last sync",
				"provider", w.providerName, "error", err)
		}
	}
	return totalProcessed
}

// ResolveEmailProviderName finds the email provider whose OAuthProvider()
// matches the given OAuth provider name (e.g. "google" → "gmail").
func (s *Service) ResolveEmailProviderName(oauthProvider string) string {
	for _, name := range s.providers.List() {
		p, err := s.providers.Get(name)
		if err != nil {
			continue
		}
		if p.OAuthProvider() == oauthProvider {
			return name
		}
	}
	return ""
}
