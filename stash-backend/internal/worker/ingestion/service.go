package ingestion

import (
	"context"
	"log/slog"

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
		logger:          logger,
	}
}

// HandleNotification parses a push notification and enqueues an ingestion job.
// This must be fast — it only validates the provider, parses the payload,
// enqueues, and acks. All heavy work happens in ProcessJob.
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

	job := Job{
		ProviderName: providerName,
		EmailAddress: notification.EmailAddress,
	}

	if err := s.queue.Enqueue(ctx, job); err != nil {
		return domain.NewInternalError("email_ingestion", "HandleNotification", err)
	}

	s.logger.InfoContext(ctx, "ingestion job enqueued",
		"provider", providerName, "email", notification.EmailAddress)

	return nil
}

// ProcessJob resolves the user, fetches new messages, deduplicates, and processes them.
// Raw email bodies are discarded from memory after each message is handled.
func (s *Service) ProcessJob(ctx context.Context, job Job) {
	log := s.logger.With("provider", job.ProviderName, "email", job.EmailAddress)

	user, err := s.userRepo.FindByEmail(ctx, job.EmailAddress)
	if err != nil {
		log.ErrorContext(ctx, "failed to find user by email", "error", err)
		return
	}
	if user == nil {
		log.WarnContext(ctx, "notification for unknown user, discarding job")
		return
	}

	userID := user.ID
	log = log.With("user_id", userID)

	p, err := s.providers.Get(job.ProviderName)
	if err != nil {
		log.ErrorContext(ctx, "unknown provider in job", "error", err)
		return
	}

	accessToken, provErr := s.oauthSvc.GetAccessToken(ctx, userID, p.OAuthProvider(), false)
	if provErr != nil {
		log.ErrorContext(ctx, "failed to get access token", "error", provErr)
		return
	}

	addresses, err := s.senderRepo.ListActiveAddresses(ctx, userID, job.ProviderName)
	if err != nil {
		log.ErrorContext(ctx, "failed to list sender addresses", "error", err)
		return
	}
	if len(addresses) == 0 {
		log.InfoContext(ctx, "no active sender configurations, skipping")
		return
	}

	query := p.BuildSenderQuery(addresses)

	messages, provErr := p.ListMessages(ctx, accessToken, query, maxMessagesPerFetch)
	if provErr != nil {
		log.ErrorContext(ctx, "failed to list messages", "error", provErr)
		return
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
}
