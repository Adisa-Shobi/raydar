package ingestion

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/shobi/raydar-backend/internal/core/database"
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

// ProcessUserScan fetches messages for all of a user's connected accounts, then
// either processes them synchronously or in the background based on volume.
//
// RLS: ctx is expected to already carry a user-scoped tx (the HTTP middleware
// for onboarding mounted it); runAsUserIfPool reuses it. The async path
// detaches and opens its own tx in processWorkInBackground.
func (s *Service) ProcessUserScan(ctx context.Context, userID string, afterEpoch int64) (*domain.ScanResult, error) {
	log := s.logger.With("user_id", userID)

	var result *domain.ScanResult
	err := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		var err error
		result, err = s.processUserScanLocked(ctx, log, userID, afterEpoch)
		return err
	})
	return result, err
}

func (s *Service) processUserScanLocked(ctx context.Context, log *slog.Logger, userID string, afterEpoch int64) (*domain.ScanResult, error) {
	conns, err := s.oauthRepo.ListProviders(ctx, userID)
	if err != nil {
		log.ErrorContext(ctx, "failed to list connected emails", "error", err)
		return nil, fmt.Errorf("list connected emails: %w", err)
	}
	if len(conns) == 0 {
		return nil, fmt.Errorf("no connected email accounts found")
	}

	syncPoint := time.Now()
	var work []accountWork
	var totalMessages int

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
		totalMessages += len(messages)
	}

	if len(work) == 0 {
		return &domain.ScanResult{Found: 0, Async: false}, nil
	}

	if totalMessages > scanAsyncThreshold {
		log.InfoContext(ctx, "onboarding scan exceeds threshold, processing in background",
			"found", totalMessages, "threshold", scanAsyncThreshold)
		// Strip the request's tx from ctx — that tx commits when the HTTP
		// handler returns, before this goroutine finishes its queries.
		bgCtx := database.WithoutTx(context.WithoutCancel(ctx))
		go s.processWorkInBackground(bgCtx, userID, syncPoint, work)
		return &domain.ScanResult{Found: totalMessages, Async: true}, nil
	}

	log.InfoContext(ctx, "onboarding scan processing synchronously", "found", totalMessages)
	_ = s.processWork(ctx, userID, syncPoint, work)
	return &domain.ScanResult{Found: totalMessages, Async: false}, nil
}

func (s *Service) processWorkInBackground(ctx context.Context, userID string, syncPoint time.Time, work []accountWork) {
	// Detached ctx — parent request already committed. Open a fresh tx.
	err := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		processed := s.processWork(ctx, userID, syncPoint, work)
		s.logger.InfoContext(ctx, "background onboarding scan complete",
			"user_id", userID, "processed", processed)
		return nil
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "background onboarding scan failed",
			"user_id", userID, "error", err)
	}
}

func (s *Service) processWork(ctx context.Context, userID string, syncPoint time.Time, work []accountWork) int {
	log := s.logger.With("user_id", userID)
	var total int
	for _, w := range work {
		processed := s.processMessages(ctx, log, userID, w.provider, w.accessToken, w.messages, w.configByEmail)
		total += processed

		if err := s.oauthRepo.UpdateLastSyncTo(ctx, userID, w.provider.OAuthProvider(), syncPoint); err != nil {
			log.ErrorContext(ctx, "failed to update last sync",
				"provider", w.providerName, "error", err)
		}
	}
	return total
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
