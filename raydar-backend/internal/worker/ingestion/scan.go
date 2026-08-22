package ingestion

import (
	"context"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/email"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
)

// accountWork bundles everything needed to process messages for one connected account.
type accountWork struct {
	providerName  string
	provider      email.EmailProvider
	tokenSource   *TokenSource
	messages      []domain.EmailMessage
	configByEmail map[string]domain.SenderConfiguration
}

// RunScan fetches messages for all of a user's connected accounts,
// and processes them in chunks, reporting progress.
//
// RLS: each DB call gets its own short tx; OAuth/Gmail/AI calls run untransacted.
func (s *Service) RunScan(ctx context.Context, userID string, afterEpoch int64, senderIDs []string, progress func(progress int, metadata map[string]any)) (int, error) {
	log := s.logger.With("user_id", userID)

	var conns []oauthrepo.ConnectedEmail
	err := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		var err error
		conns, err = s.oauthRepo.ListProviders(ctx, userID)
		return err
	})
	if err != nil {
		log.ErrorContext(ctx, "failed to list connected emails", "error", err)
		return 0, fmt.Errorf("list connected emails: %w", err)
	}
	if len(conns) == 0 {
		return 0, fmt.Errorf("%w: no connected email accounts found", asynq.SkipRetry)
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

		ts, tsErr := NewTokenSource(ctx, s.oauthSvc, userID, p.OAuthProvider())
		if tsErr != nil {
			log.ErrorContext(ctx, "failed to initialize token source",
				"provider", emailProvName, "error", tsErr)
			continue
		}

		token, err := ts.Token(ctx, false)
		if err != nil {
			log.ErrorContext(ctx, "failed to get access token",
				"provider", emailProvName, "error", err)
			continue
		}

		var configs []domain.SenderConfiguration
		cfgErr := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
			var err error
			configs, err = s.senderRepo.ListActiveConfigs(ctx, userID, emailProvName)
			return err
		})
		if cfgErr != nil {
			log.ErrorContext(ctx, "failed to list sender configs",
				"provider", emailProvName, "error", cfgErr)
			continue
		}

		configs = filterConfigsByID(configs, senderIDs)
		configByEmail := buildConfigMap(configs)
		// Onboarding imports transactions only — never RDR- (worker's job).
		queries := buildSenderQueries(p, configs, afterEpoch)
		if len(queries) == 0 {
			continue
		}

		var messages []domain.EmailMessage
		var listErr *domain.ProviderError
		for _, query := range queries {
			batch, err := p.ListMessages(ctx, token, query, scanMaxMessages)
			if err != nil {
				listErr = err
				break
			}
			messages = append(messages, batch...)
		}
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
			tokenSource:   ts,
			messages:      messages,
			configByEmail: configByEmail,
		})
	}

	if len(work) == 0 {
		return 0, nil
	}

	return s.processWork(ctx, userID, syncPoint, work, progress)
}

func (s *Service) processWork(ctx context.Context, userID string, syncPoint time.Time, work []accountWork, progress func(progress int, metadata map[string]any)) (int, error) {
	log := s.logger.With("user_id", userID)

	var totalMessages int
	for _, w := range work {
		totalMessages += len(w.messages)
	}

	// messagesAttempted drives progress-percentage granularity (every message
	// counts); transactionsCreated counts only new transactions, since callers
	// report it as "Imported N".
	var messagesAttempted int
	var transactionsCreated int
	var firstRetryErr error

	for _, w := range work {
		accountFailed := false
		for i := 0; i < len(w.messages); i += maxMessagesPerFetch {
			end := i + maxMessagesPerFetch
			if end > len(w.messages) {
				end = len(w.messages)
			}
			chunk := w.messages[i:end]

			// Create a per-message callback that updates progress after each message
			messageCallback := func(created bool) {
				messagesAttempted++
				if created {
					transactionsCreated++
				}
				if progress == nil {
					return
				}
				pct := 0
				if totalMessages > 0 {
					pct = (messagesAttempted * 100) / totalMessages
					if pct > 99 {
						pct = 99 // Reserve 100 for actual completion
					}
				}
				progress(pct, map[string]any{"processed": transactionsCreated})
			}

			_, _, err := s.processMessages(ctx, log, userID, w.provider, w.tokenSource, chunk, w.configByEmail, messageCallback, false)
			if err != nil {
				accountFailed = true
				if firstRetryErr == nil {
					firstRetryErr = err
				}
			}
		}

		if accountFailed {
			// Don't advance last_sync: a retry needs to re-list this account's
			// messages rather than skip past the ones that failed transiently.
			continue
		}
		err := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
			return s.oauthRepo.UpdateLastSyncTo(ctx, userID, w.provider.OAuthProvider(), syncPoint)
		})
		if err != nil {
			log.ErrorContext(ctx, "failed to update last sync",
				"provider", w.providerName, "error", err)
		}
	}
	return transactionsCreated, firstRetryErr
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
