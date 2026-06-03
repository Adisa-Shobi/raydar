package service

import (
	"context"
	"errors"
	"log/slog"
	"time"
	"unicode/utf8"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/repository/templatesubmission"
)

// Client-facing error codes carried by ProviderError.Code.
const (
	CodeBankAlreadyApproved = "BANK_ALREADY_APPROVED"
	CodeIntentNotFound      = "INTENT_NOT_FOUND"
	CodeWrongState          = "WRONG_STATE"
)

// ErrStaleSubmissionToken signals to the worker that a forward matched no
// active intent — a benign no-op, not a failure.
var ErrStaleSubmissionToken = errors.New("submission token matches no active intent")

const tokenRetries = 3

type TemplateSubmissionService struct {
	repo     templatesubmission.Repository
	redactor PIIRedactor
	logger   *slog.Logger
}

func NewTemplateSubmissionService(repo templatesubmission.Repository, redactor PIIRedactor, logger *slog.Logger) *TemplateSubmissionService {
	return &TemplateSubmissionService{
		repo:     repo,
		redactor: redactor,
		logger:   logger,
	}
}

// CreateIntent issues a new submission token and persists an awaiting_forward
// row. The "one in-flight or approved per bank" guard is enforced by the
// partial unique index in migration 000003 — no service-level pre-check.
func (s *TemplateSubmissionService) CreateIntent(ctx context.Context, userID string, params domain.CreateIntentParams) (*domain.TemplateSubmission, *domain.ProviderError) {
	expiry := time.Now().Add(SubmissionTokenLifetime)

	var lastErr error
	for attempt := 0; attempt < tokenRetries; attempt++ {
		token, err := GenerateSubmissionToken()
		if err != nil {
			return nil, domain.NewInternalError("template_submission", "CreateIntent", err)
		}
		sub, err := s.repo.CreateIntent(ctx, templatesubmission.CreateIntentParams{
			UserID:         userID,
			BankName:       params.BankName,
			Country:        params.Country,
			Token:          token,
			TokenExpiresAt: expiry,
		})
		if err == nil {
			return sub, nil
		}
		if errors.Is(err, templatesubmission.ErrBankAlreadyApproved) {
			provErr := domain.NewConflictError(
				"template_submission", "CreateIntent",
				"this bank already has an approved submission; updates go through support",
				nil,
			)
			provErr.Code = CodeBankAlreadyApproved
			return nil, provErr
		}
		if !errors.Is(err, templatesubmission.ErrTokenCollision) {
			return nil, domain.NewInternalError("template_submission", "CreateIntent", err)
		}
		s.logger.WarnContext(ctx, "submission token collision, retrying", "attempt", attempt+1)
		lastErr = err
	}
	return nil, domain.NewInternalError("template_submission", "CreateIntent", lastErr)
}

// MaxForwardBodyBytes caps the redactor input to bound worker CPU/heap on
// malicious payloads. Bank emails are typically <50KB.
const MaxForwardBodyBytes = 256 * 1024

// AttachForward redacts a forwarded message and flips the intent owned by
// userID to redacted_preview. Returns ErrStaleSubmissionToken when the
// (userID, token) pair matches no active intent.
func (s *TemplateSubmissionService) AttachForward(ctx context.Context, userID, token string, msg *domain.EmailMessage) error {
	intent, err := s.repo.FindActiveByToken(ctx, userID, token)
	if err != nil {
		if errors.Is(err, templatesubmission.ErrNotFound) {
			return ErrStaleSubmissionToken
		}
		return err
	}

	bodyToRedact := msg.BodyHTML
	if bodyToRedact == "" {
		bodyToRedact = msg.Body
	}
	bodyToRedact = truncateUTF8(bodyToRedact, MaxForwardBodyBytes)
	redactedBody, meta, err := s.redactor.Redact(bodyToRedact)
	if err != nil {
		s.logger.ErrorContext(ctx, "pii redaction failed on forwarded email",
			"intent_id", intent.ID, "message_id", msg.MessageID, "error", err)
		return err
	}

	var receivedAt *time.Time
	if !msg.ReceivedAt.IsZero() {
		t := msg.ReceivedAt
		receivedAt = &t
	}
	_, err = s.repo.AttachRedactedEmail(ctx, intent.ID, templatesubmission.AttachEmailParams{
		Subject:           msg.Subject,
		Body:              redactedBody,
		SenderEmail:       msg.From,
		ReceivedAt:        receivedAt,
		RedactionMetadata: meta,
	})
	if err != nil {
		// Two pods racing the same Gmail message: the loser's status guard
		// fails. Treat as stale (the redacted_preview already exists).
		if errors.Is(err, templatesubmission.ErrNotFound) {
			return ErrStaleSubmissionToken
		}
		return err
	}
	s.logger.InfoContext(ctx, "forwarded email attached to intent",
		"intent_id", intent.ID, "message_id", msg.MessageID)
	return nil
}

// HasActiveIntent reports whether the user has a live awaiting_forward intent.
// The ingestion worker calls this to decide whether to run a submission scan.
func (s *TemplateSubmissionService) HasActiveIntent(ctx context.Context, userID string) (bool, error) {
	return s.repo.HasActiveAwaitingForward(ctx, userID)
}

// truncateUTF8 trims s to at most maxBytes while never splitting a rune.
func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	// Walk back to the start of the rune that straddles the cut point.
	for maxBytes > 0 && !utf8.RuneStart(s[maxBytes]) {
		maxBytes--
	}
	return s[:maxBytes]
}

func (s *TemplateSubmissionService) Get(ctx context.Context, userID, intentID string) (*domain.TemplateSubmission, *domain.ProviderError) {
	sub, err := s.repo.Get(ctx, userID, intentID)
	if errors.Is(err, templatesubmission.ErrNotFound) {
		return nil, s.notFoundErr("Get")
	}
	if err != nil {
		return nil, domain.NewInternalError("template_submission", "Get", err)
	}
	return sub, nil
}

// Confirm flips redacted_preview -> pending.
func (s *TemplateSubmissionService) Confirm(ctx context.Context, userID, intentID string) (*domain.TemplateSubmission, *domain.ProviderError) {
	sub, err := s.repo.Confirm(ctx, userID, intentID)
	switch {
	case err == nil:
		return sub, nil
	case errors.Is(err, templatesubmission.ErrNotFound):
		return nil, s.notFoundErr("Confirm")
	case errors.Is(err, templatesubmission.ErrWrongState):
		return nil, s.wrongStateErr("Confirm")
	default:
		return nil, domain.NewInternalError("template_submission", "Confirm", err)
	}
}

// Discard deletes an awaiting_forward or redacted_preview intent. Terminal
// states (pending, approved, rejected) belong to the admin queue.
func (s *TemplateSubmissionService) Discard(ctx context.Context, userID, intentID string) *domain.ProviderError {
	err := s.repo.Discard(ctx, userID, intentID)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, templatesubmission.ErrNotFound):
		return s.notFoundErr("Discard")
	case errors.Is(err, templatesubmission.ErrWrongState):
		return s.wrongStateErr("Discard")
	default:
		return domain.NewInternalError("template_submission", "Discard", err)
	}
}

func (s *TemplateSubmissionService) ListMine(ctx context.Context, userID string) ([]domain.TemplateSubmission, *domain.ProviderError) {
	submissions, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, domain.NewInternalError("template_submission", "ListMine", err)
	}
	return submissions, nil
}

func (s *TemplateSubmissionService) notFoundErr(op string) *domain.ProviderError {
	e := domain.NewNotFoundError("template_submission", op, nil)
	e.Code = CodeIntentNotFound
	return e
}

func (s *TemplateSubmissionService) wrongStateErr(op string) *domain.ProviderError {
	e := domain.NewConflictError(
		"template_submission", op,
		"this submission is not in a valid state for that action",
		nil,
	)
	e.Code = CodeWrongState
	return e
}
