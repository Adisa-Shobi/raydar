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
	tokenSource   *TokenSource
	messages      []domain.EmailMessage
	configByEmail map[string]domain.SenderConfiguration
}

// RunScan fetches messages for all of a user's connected accounts,
// and processes them in chunks, reporting progress.
//
// RLS: ctx is expected to already carry a user-scoped tx (the HTTP middleware
// for onboarding mounted it); runAsUserIfPool reuses it.
func (s *Service) RunScan(ctx context.Context, userID string, afterEpoch int64, senderIDs []string, progress func(progress int, metadata map[string]any)) (int, error) {
	log := s.logger.With("user_id", userID)

	var total int
	// procErr carries a per-account retryable failure out of the closure below
	// without returning it from inside runAsUserIfPool: that closure runs
	// inside one ambient RLS transaction shared by every account in this
	// batch (rls.RunInTx via runAsUserIfPool), so returning a non-nil error
	// from it aborts that transaction — rolling back every account's
	// UpdateLastSyncTo in the batch, not just the failing one. processWork
	// already skips UpdateLastSyncTo for the specific account that failed;
	// procErr only needs to reach the caller (e.g. asynq) as a retry signal,
	// which it does via RunScan's own return value below.
	var procErr error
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

			configs, cfgErr := s.senderRepo.ListActiveConfigs(ctx, userID, emailProvName)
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
			return nil
		}

		total, procErr = s.processWork(ctx, userID, syncPoint, work, progress)
		return nil
	})
	if err != nil {
		return total, err
	}
	return total, procErr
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
		if err := s.oauthRepo.UpdateLastSyncTo(ctx, userID, w.provider.OAuthProvider(), syncPoint); err != nil {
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
