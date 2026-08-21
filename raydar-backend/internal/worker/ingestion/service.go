package ingestion

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/access"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	oauthRepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"github.com/shobi/raydar-backend/internal/repository/parsingfailure"
	"github.com/shobi/raydar-backend/internal/repository/senderconfig"
	"github.com/shobi/raydar-backend/internal/repository/transaction"
	"github.com/shobi/raydar-backend/internal/service"
)

const (
	maxMessagesPerFetch = 20
	SyncOverlapSeconds  = 5
	// dispatchTimeout bounds async notification dispatch so a stuck Redis
	// can't accumulate goroutines indefinitely under burst load.
	dispatchTimeout = 10 * time.Second
	scanMaxMessages = 500
)

// SubmissionIngester routes forwarded emails matched by token. A nil
// ingester makes the fork a no-op. userID is required to prevent cross-user
// binding via a leaked token.
type SubmissionIngester interface {
	AttachForward(ctx context.Context, userID, token string, msg *domain.EmailMessage) error
	// HasActiveIntent gates the submission scan: false skips the RDR- fetch.
	HasActiveIntent(ctx context.Context, userID string) (bool, error)
}

// SubmissionTokenExtractor returns the token in subject, or "" if none.
type SubmissionTokenExtractor func(subject string) string

type Service struct {
	pool            *pgxpool.Pool // for per-job RLS tx; may be nil in tests
	providers       *provider.Registry[email.EmailProvider]
	oauthSvc        *service.OAuthService
	oauthRepo       oauthRepo.Repository
	senderRepo      senderconfig.Repository
	transactionRepo transaction.Repository
	failureRepo     parsingfailure.Repository
	queue           Queue
	dirtyFlags      DirtyFlagger
	mode            string
	templateSvc     *service.TemplateService
	txnSvc          *service.TransactionService

	// Optional template-submission fork; both nil disables it.
	submissions  SubmissionIngester
	extractToken SubmissionTokenExtractor

	accessGate *access.AccessGate
	txnParser  *service.TransactionParser

	// senderMaxActive defaults to 0 (unset) until WithSenderMaxActive is called.
	senderMaxActive int

	logger *slog.Logger
}

func NewService(
	pool *pgxpool.Pool,
	providers *provider.Registry[email.EmailProvider],
	oauthSvc *service.OAuthService,
	oauthRepo oauthRepo.Repository,
	senderRepo senderconfig.Repository,
	transactionRepo transaction.Repository,
	failureRepo parsingfailure.Repository,
	queue Queue,
	dirtyFlags DirtyFlagger,
	mode string,
	templateSvc *service.TemplateService,
	txnSvc *service.TransactionService,
	logger *slog.Logger,
) *Service {
	return &Service{
		pool:            pool,
		providers:       providers,
		oauthSvc:        oauthSvc,
		oauthRepo:       oauthRepo,
		senderRepo:      senderRepo,
		transactionRepo: transactionRepo,
		failureRepo:     failureRepo,
		queue:           queue,
		dirtyFlags:      dirtyFlags,
		mode:            mode,
		templateSvc:     templateSvc,
		txnSvc:          txnSvc,
		logger:          logger,
	}
}

// WithSubmissions activates the template-submission fork. Both args must be
// non-nil; otherwise messages flow to the normal parsing path. Must be called
// during startup before HandleNotification / ProcessJob run — these fields
// are read without synchronisation.
func (s *Service) WithSubmissions(submissions SubmissionIngester, extractor SubmissionTokenExtractor) *Service {
	s.submissions = submissions
	s.extractToken = extractor
	return s
}

// WithAI wires the AI parsing dependencies.
func (s *Service) WithAI(accessGate *access.AccessGate, txnParser *service.TransactionParser) *Service {
	s.accessGate = accessGate
	s.txnParser = txnParser
	return s
}

// WithSenderMaxActive wires the config-driven sender cap, surfaced to the
// discovery response so the picker can enforce it.
func (s *Service) WithSenderMaxActive(maxActive int) *Service {
	s.senderMaxActive = maxActive
	return s
}

// submissionsEnabled reports whether the template-submission fork is wired.
func (s *Service) submissionsEnabled() bool {
	return s.submissions != nil && s.extractToken != nil
}
