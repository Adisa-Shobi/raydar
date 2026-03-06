package ingestion

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/provider"
	"github.com/shobi/stash-backend/internal/provider/email"
	oauthRepo "github.com/shobi/stash-backend/internal/repository/oauth"
	"github.com/shobi/stash-backend/internal/repository/senderconfig"
	"github.com/shobi/stash-backend/internal/repository/transaction"
	userRepo "github.com/shobi/stash-backend/internal/repository/user"
	"github.com/shobi/stash-backend/internal/service"
)

const maxMessagesPerFetch = 20

// Service orchestrates the email ingestion pipeline: parsing notifications,
// enqueueing jobs, and processing fetched messages (deduplicate, extract, store).
type Service struct {
	providers       *provider.Registry[email.EmailProvider]
	oauthSvc        *service.OAuthService
	userRepo        userRepo.Repository
	oauthRepo       oauthRepo.Repository
	senderRepo      senderconfig.Repository
	transactionRepo transaction.Repository
	queue           Queue
	dirtyFlags      DirtyFlagger
	mode            string
	logger          *slog.Logger
}

func NewService(
	providers *provider.Registry[email.EmailProvider],
	oauthSvc *service.OAuthService,
	userRepo userRepo.Repository,
	oauthRepo oauthRepo.Repository,
	senderRepo senderconfig.Repository,
	transactionRepo transaction.Repository,
	queue Queue,
	dirtyFlags DirtyFlagger,
	mode string,
	logger *slog.Logger,
) *Service {
	return &Service{
		providers:       providers,
		oauthSvc:        oauthSvc,
		userRepo:        userRepo,
		oauthRepo:       oauthRepo,
		senderRepo:      senderRepo,
		transactionRepo: transactionRepo,
		queue:           queue,
		dirtyFlags:      dirtyFlags,
		mode:            mode,
		logger:          logger,
	}
}

// HandleNotification parses a push notification and routes it based on mode:
// immediate → enqueue job; sweep → set dirty flag.
func (s *Service) HandleNotification(ctx context.Context, providerName string, data []byte) *domain.ProviderError {
	p, err := s.providers.Get(providerName)
	if err != nil {
		return domain.NewValidationError("email_ingestion", "HandleNotification",
			"unsupported email provider: "+providerName, nil)
	}

	notification, provErr := p.ParseNotification(data)
	if provErr != nil {
		return provErr
	}

	s.logger.InfoContext(ctx, "push notification received",
		"provider", providerName,
		"email", notification.EmailAddress,
		"history_id", notification.HistoryID)

	switch s.mode {
	case "sweep":
		return s.markDirty(ctx, providerName, notification.EmailAddress)
	default: // "immediate" or unknown
		return s.enqueueImmediate(ctx, providerName, notification.EmailAddress)
	}
}

func (s *Service) enqueueImmediate(ctx context.Context, providerName, emailAddr string) *domain.ProviderError {
	job := Job{ProviderName: providerName, EmailAddress: emailAddr}
	if err := s.queue.Enqueue(ctx, job); err != nil {
		return domain.NewInternalError("email_ingestion", "HandleNotification", err)
	}
	s.logger.InfoContext(ctx, "ingestion job enqueued",
		"provider", providerName, "email", emailAddr)
	return nil
}

func (s *Service) markDirty(ctx context.Context, providerName, emailAddr string) *domain.ProviderError {
	if err := s.dirtyFlags.MarkDirty(ctx, providerName, emailAddr); err != nil {
		return domain.NewInternalError("email_ingestion", "HandleNotification", err)
	}
	s.logger.InfoContext(ctx, "dirty flag set",
		"provider", providerName, "email", emailAddr)
	return nil
}

// startOfTodayUTC returns the Unix epoch of midnight UTC today.
func startOfTodayUTC() int64 {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Unix()
}

// ProcessJob resolves the user, fetches new messages, deduplicates, and processes them.
// Raw email bodies are discarded from memory after each message is handled.
// Returns an error for retryable failures so callers can decide whether to clear state.
func (s *Service) ProcessJob(ctx context.Context, job Job) error {
	log := s.logger.With("provider", job.ProviderName, "email", job.EmailAddress)

	user, err := s.userRepo.FindByEmail(ctx, job.EmailAddress)
	if err != nil {
		log.ErrorContext(ctx, "failed to find user by email", "error", err)
		return fmt.Errorf("find user: %w", err)
	}
	if user == nil {
		log.WarnContext(ctx, "notification for unknown user, discarding job")
		return nil
	}

	userID := user.ID
	log = log.With("user_id", userID)

	p, err := s.providers.Get(job.ProviderName)
	if err != nil {
		log.ErrorContext(ctx, "unknown provider in job", "error", err)
		return nil // not retryable
	}

	accessToken, provErr := s.oauthSvc.GetAccessToken(ctx, userID, p.OAuthProvider(), false)
	if provErr != nil {
		log.ErrorContext(ctx, "failed to get access token", "error", provErr)
		return fmt.Errorf("get access token: %s", provErr)
	}

	addresses, err := s.senderRepo.ListActiveAddresses(ctx, userID, job.ProviderName)
	if err != nil {
		log.ErrorContext(ctx, "failed to list sender addresses", "error", err)
		return fmt.Errorf("list sender addresses: %w", err)
	}
	if len(addresses) == 0 {
		log.InfoContext(ctx, "no active sender configurations, skipping")
		return nil
	}

	query := p.BuildSenderQuery(addresses)

	lastSync, err := s.oauthRepo.GetLastSync(ctx, userID, p.OAuthProvider())
	if err != nil {
		log.ErrorContext(ctx, "failed to get last sync", "error", err)
		return fmt.Errorf("get last sync: %w", err)
	}
	afterEpoch := startOfTodayUTC()
	if lastSync != nil {
		afterEpoch = lastSync.Unix()
	}
	query += fmt.Sprintf(" after:%d", afterEpoch)

	messages, provErr := p.ListMessages(ctx, accessToken, query, maxMessagesPerFetch)
	if provErr != nil {
		log.ErrorContext(ctx, "failed to list messages", "error", provErr)
		return fmt.Errorf("list messages: %s", provErr)
	}

	var processed int
	for _, stub := range messages {
		exists, err := s.transactionRepo.ExistsByMessageID(ctx, userID, stub.MessageID)
		if err != nil {
			log.ErrorContext(ctx, "dedup check failed",
				"message_id", stub.MessageID, "error", err)
			continue
		}
		if exists {
			continue
		}

		msg, provErr := p.GetMessage(ctx, accessToken, stub.MessageID)
		if provErr != nil {
			if provErr.Kind == domain.ErrNotFound {
				log.WarnContext(ctx, "message deleted before fetch",
					"message_id", stub.MessageID)
				continue
			}
			log.ErrorContext(ctx, "failed to get message",
				"message_id", stub.MessageID, "error", provErr)
			continue
		}

		// TODO: pass msg to LLM extraction pipeline and persist transaction.
		// Raw body is discarded when msg goes out of scope at end of iteration.
		log.InfoContext(ctx, "message fetched for processing",
			"message_id", msg.MessageID,
			"from", msg.From,
			"subject", msg.Subject)

		processed++
	}

	log.InfoContext(ctx, "ingestion batch complete",
		"listed", len(messages), "processed", processed)

	if err := s.oauthRepo.UpdateLastSync(ctx, userID, p.OAuthProvider()); err != nil {
		log.ErrorContext(ctx, "failed to update last sync", "error", err)
	}
	return nil
}
