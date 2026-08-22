package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"regexp"
	"strings"

	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/parser"
	"github.com/shobi/raydar-backend/internal/repository/templatesubmission"
)

// Client-facing error codes carried by ProviderError.Code.
const (
	CodeBankAlreadyApproved    = "BANK_ALREADY_APPROVED"
	CodeIntentNotFound         = "INTENT_NOT_FOUND"
	CodeWrongState             = "WRONG_STATE"
	CodeTemplateAlreadyCovered = "TEMPLATE_ALREADY_COVERED"
)

// ErrStaleSubmissionToken signals to the worker that a forward matched no
// active intent — a benign no-op, not a failure.
var ErrStaleSubmissionToken = errors.New("submission token matches no active intent")

const tokenRetries = 3

type TemplateSubmissionService struct {
	repo        templatesubmission.Repository
	redactor    PIIRedactor
	templateSvc *TemplateService
	notifSvc    *NotificationService
	logger      *slog.Logger
}

func NewTemplateSubmissionService(repo templatesubmission.Repository, redactor PIIRedactor, logger *slog.Logger) *TemplateSubmissionService {
	return &TemplateSubmissionService{
		repo:     repo,
		redactor: redactor,
		logger:   logger,
	}
}

func (s *TemplateSubmissionService) WithAdminDeps(tplSvc *TemplateService, notifSvc *NotificationService) *TemplateSubmissionService {
	s.templateSvc = tplSvc
	s.notifSvc = notifSvc
	return s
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
		var sub *domain.TemplateSubmission
		err = rls.Do(ctx, func(ctx context.Context) error {
			var err error
			sub, err = s.repo.CreateIntent(ctx, templatesubmission.CreateIntentParams{
				UserID:          userID,
				BankName:        params.BankName,
				Country:         params.Country,
				TransactionType: params.TransactionType,
				Token:           token,
				TokenExpiresAt:  expiry,
			})
			return err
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

// AttachForward redacts a forwarded message and flips the intent owned by
// userID to redacted_preview. Returns ErrStaleSubmissionToken when the
// (userID, token) pair matches no active intent.
func (s *TemplateSubmissionService) AttachForward(ctx context.Context, userID, token string, msg *domain.EmailMessage) error {
	var intent *domain.TemplateSubmission
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		intent, err = s.repo.FindActiveByToken(ctx, userID, token)
		return err
	})
	if err != nil {
		if errors.Is(err, templatesubmission.ErrNotFound) {
			return ErrStaleSubmissionToken
		}
		return err
	}

	bankEmail := ExtractForwardedFrom(msg.Body)
	var bankEmailPtr *string
	if bankEmail == "" {
		s.logger.WarnContext(ctx, "could not extract bank email from forwarded body",
			"intent_id", intent.ID,
			"event", "bank_email_extraction_failed")
	} else {
		bankEmailPtr = &bankEmail
	}

	// Dedup gate: if an approved template already covers this bank×type, reject
	// the intent immediately — no preview needed, no admin queue entry.
	// Skip when bankEmail is unknown (extraction failed); admin fills it in manually.
	if s.templateSvc != nil && bankEmail != "" {
		existing, tplErr := s.templateSvc.FindByBankEmail(ctx, domain.NormalizeBankEmail(bankEmail))
		if tplErr == nil {
			extracted, parseErr := parser.Parse(msg, existing)
			if parseErr == nil && extracted.TransactionType == intent.TransactionType {
				reason := fmt.Sprintf("%s: approved template already exists for %s %s",
					CodeTemplateAlreadyCovered, bankEmail, intent.TransactionType)
				if rejectErr := rls.Do(ctx, func(ctx context.Context) error {
					return s.repo.SystemReject(ctx, intent.ID, reason)
				}); rejectErr != nil {
					if errors.Is(rejectErr, templatesubmission.ErrWrongState) {
						// Another worker already advanced the submission past awaiting_forward;
						// the dedup reject is moot.
						return nil
					}
					s.logger.ErrorContext(ctx, "dedup system-reject failed",
						"intent_id", intent.ID, "error", rejectErr)
					return fmt.Errorf("system-reject failed: %w", rejectErr)
				}
				return nil
			}
		} else if tplErr.Kind != domain.ErrNotFound {
			return tplErr
		}
	}

	bodyToRedact := msg.BodyHTML
	if bodyToRedact == "" {
		bodyToRedact = msg.Body
	}
	redactedBody, meta, err := s.redactor.Redact(ctx, bodyToRedact)
	if err != nil {
		s.logger.ErrorContext(ctx, "pii redaction failed on forwarded email",
			"intent_id", intent.ID, "message_id", msg.MessageID, "error", err)
		return err
	}

	redactedBody = maskForwardedRecipients(msg.Body, redactedBody, &meta)

	var receivedAt *time.Time
	if !msg.ReceivedAt.IsZero() {
		t := msg.ReceivedAt
		receivedAt = &t
	}
	err = rls.Do(ctx, func(ctx context.Context) error {
		_, err := s.repo.AttachRedactedEmail(ctx, intent.ID, templatesubmission.AttachEmailParams{
			Subject:           msg.Subject,
			Body:              redactedBody,
			BankEmail:         bankEmailPtr,
			ReceivedAt:        receivedAt,
			RedactionMetadata: meta,
		})
		return err
	})
	if err != nil {
		// Two pods racing the same Gmail message: the loser's status guard
		// fails. Treat as stale (the redacted_preview already exists).
		if errors.Is(err, templatesubmission.ErrNotFound) {
			return ErrStaleSubmissionToken
		}
		// Another user's submission already reached redacted_preview for this
		// bank+type. Reject this intent and treat the call as a no-op.
		if errors.Is(err, templatesubmission.ErrBankAlreadyApproved) {
			bankLabel := bankEmail
			if bankLabel == "" {
				bankLabel = "<unknown>"
			}
			reason := fmt.Sprintf("%s: another submission already covers %s %s",
				CodeTemplateAlreadyCovered, bankLabel, intent.TransactionType)
			if rejectErr := rls.Do(ctx, func(ctx context.Context) error {
				return s.repo.SystemReject(ctx, intent.ID, reason)
			}); rejectErr != nil {
				if !errors.Is(rejectErr, templatesubmission.ErrWrongState) {
					s.logger.ErrorContext(ctx, "race-reject failed",
						"intent_id", intent.ID, "error", rejectErr)
				}
			}
			return nil
		}
		return err
	}
	s.logger.InfoContext(ctx, "forwarded email attached to intent",
		"intent_id", intent.ID, "message_id", msg.MessageID)
	return nil
}

// maskForwardedRecipients masks every occurrence of the forwarded message's
// To: recipient(s) — the contributor's own address, not the bank's — in the
// already-redacted body, and records the count in meta. The bank's From
// address is extracted separately and deliberately left untouched.
func maskForwardedRecipients(plainBody, redactedBody string, meta *domain.RedactionMetadata) string {
	for _, recipient := range ExtractForwardedRecipients(plainBody) {
		re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(recipient) + `\b`)
		n := 0
		redactedBody = re.ReplaceAllStringFunc(redactedBody, func(string) string {
			n++
			return maskEmail(recipient)
		})
		if n > 0 {
			meta.Counts["RECIPIENT_EMAIL"] += n
		}
	}
	if _, ok := meta.Counts["RECIPIENT_EMAIL"]; ok {
		meta.Rules = sortedKeys(meta.Counts)
	}
	return redactedBody
}

// HasActiveIntent reports whether the user has a live awaiting_forward intent.
// The ingestion worker calls this to decide whether to run a submission scan.
func (s *TemplateSubmissionService) HasActiveIntent(ctx context.Context, userID string) (bool, error) {
	var has bool
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		has, err = s.repo.HasActiveAwaitingForward(ctx, userID)
		return err
	})
	return has, err
}

func (s *TemplateSubmissionService) Get(ctx context.Context, userID, intentID string) (*domain.TemplateSubmission, *domain.ProviderError) {
	var sub *domain.TemplateSubmission
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		sub, err = s.repo.Get(ctx, userID, intentID)
		return err
	})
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
	var sub *domain.TemplateSubmission
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		sub, err = s.repo.Confirm(ctx, userID, intentID)
		return err
	})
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
	err := rls.Do(ctx, func(ctx context.Context) error {
		return s.repo.Discard(ctx, userID, intentID)
	})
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
	var submissions []domain.TemplateSubmission
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		submissions, err = s.repo.ListByUser(ctx, userID)
		return err
	})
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

// --- Admin methods ---

// AdminApproveInput is the payload for AdminApprove.
type AdminApproveInput struct {
	BankEmail       string
	LogoURL         *string
	CategoryDefault *string
	Regions         []string
	Rules           domain.ParsingRules
}

// AdminApprove creates or updates the parsing template for this bank
// and flips the submission to approved.
func (s *TemplateSubmissionService) AdminApprove(
	ctx context.Context,
	submissionID, adminEmail string,
	input AdminApproveInput,
) ([]*domain.ParsingTemplate, *domain.ProviderError) {
	var sub *domain.TemplateSubmission
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		sub, err = s.repo.GetForAdmin(ctx, submissionID)
		return err
	})
	if err != nil {
		if errors.Is(err, templatesubmission.ErrNotFound) {
			return nil, s.notFoundErr("AdminApprove")
		}
		return nil, domain.NewInternalError("template_submission", "AdminApprove", err)
	}

	// Explicit status guard before any template creation (CQ1).
	if sub.Status != domain.SubmissionStatusPending {
		return nil, s.wrongStateErr("AdminApprove")
	}

	existing, tplErr := s.templateSvc.FindByBankEmail(ctx, domain.NormalizeBankEmail(input.BankEmail))
	if tplErr != nil && tplErr.Kind != domain.ErrNotFound {
		return nil, tplErr
	}

	var saved *domain.ParsingTemplate
	var provErr *domain.ProviderError

	if existing != nil {
		var merged domain.ParsingRules
		if err := json.Unmarshal(existing.ParsingRules, &merged); err != nil {
			return nil, domain.NewInternalError("template_submission", "AdminApprove", fmt.Errorf("unmarshaling existing template rules: %w", err))
		}
		for _, submittedVariant := range input.Rules.Variants {
			found := false
			for i, existingVariant := range merged.Variants {
				if existingVariant.Type == submittedVariant.Type {
					merged.Variants[i] = diffVariant(merged, &existingVariant, submittedVariant)
					found = true
					break
				}
			}
			if !found {
				merged.Variants = append(merged.Variants, diffVariant(merged, nil, submittedVariant))
			}
		}
		input.Rules = merged

		saved, provErr = s.templateSvc.Update(ctx, existing.ID, UpdateTemplateInput{
			ProviderName:    sub.BankName,
			CategoryDefault: input.CategoryDefault,
			LogoURL:         input.LogoURL,
			Regions:         input.Regions,
			Rules:           input.Rules,
		})
	} else {
		saved, provErr = s.templateSvc.Create(ctx, CreateTemplateInput{
			ProviderName:       sub.BankName,
			BankEmail:          input.BankEmail,
			CategoryDefault:    input.CategoryDefault,
			LogoURL:            input.LogoURL,
			Regions:            input.Regions,
			Rules:              input.Rules,
			SourceSubmissionID: &submissionID,
			IsPublished:        false,
		})
	}

	if provErr != nil {
		return nil, provErr
	}

	// Atomic approve; ErrWrongState means a concurrent request beat us.
	if err := rls.Do(ctx, func(ctx context.Context) error {
		return s.repo.Approve(ctx, submissionID, adminEmail, []string{saved.ID})
	}); err != nil {
		if existing == nil {
			if errDel := s.templateSvc.DeleteByID(ctx, saved.ID); errDel != nil {
				s.logger.WarnContext(ctx, "AdminApprove rollback: failed to delete orphaned template",
					"template_id", saved.ID, "error", errDel)
			}
		} else {
			// Update already committed a new current version before this failed;
			// leaving it live would apply unapproved rule changes in production.
			if errRevert := s.templateSvc.RevertVersion(ctx, existing.ID, saved.ID); errRevert != nil {
				s.logger.WarnContext(ctx, "AdminApprove rollback: failed to revert template version",
					"old_template_id", existing.ID, "new_template_id", saved.ID, "error", errRevert)
			}
		}
		if errors.Is(err, templatesubmission.ErrWrongState) {
			s.logger.WarnContext(ctx, "approve lost race; templates cleaned up",
				"submission_id", submissionID)
			return nil, s.wrongStateErr("AdminApprove")
		}
		return nil, domain.NewInternalError("template_submission", "AdminApprove", err)
	}

	// Notify if the edited row was already published
	if existing != nil && existing.IsPublished {
		s.NotifyContributorPublished(ctx, submissionID, sub.BankName)
	}

	return []*domain.ParsingTemplate{saved}, nil
}

// AdminReject flips the submission to rejected and notifies the contributor.
func (s *TemplateSubmissionService) AdminReject(
	ctx context.Context,
	submissionID, adminEmail, reason string,
) *domain.ProviderError {
	var sub *domain.TemplateSubmission
	var provErr *domain.ProviderError
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		sub, err = s.repo.GetForAdmin(ctx, submissionID)
		if err != nil {
			if errors.Is(err, templatesubmission.ErrNotFound) {
				provErr = s.notFoundErr("AdminReject")
				return nil
			}
			return err
		}
		if sub.Status != domain.SubmissionStatusPending {
			provErr = s.wrongStateErr("AdminReject")
			return nil
		}

		if err := s.repo.Reject(ctx, submissionID, adminEmail, reason); err != nil {
			if errors.Is(err, templatesubmission.ErrWrongState) {
				provErr = s.wrongStateErr("AdminReject")
				return nil
			}
			return err
		}
		return nil
	})
	if provErr != nil {
		return provErr
	}
	if err != nil {
		return domain.NewInternalError("template_submission", "AdminReject", err)
	}

	s.notifyContributorRejected(ctx, sub)

	return nil
}

// notifyContributorRejected fires the rejection push + email to the
// submission's contributor. Best-effort: logs on failure, never returns an
// error. The raw rejection reason stays out of the body — it can be a machine
// sentinel or long admin text; My Submissions shows the friendly version.
func (s *TemplateSubmissionService) notifyContributorRejected(ctx context.Context, sub *domain.TemplateSubmission) {
	if s.notifSvc == nil {
		return
	}
	if dispatchErr := s.notifSvc.Dispatch(ctx, domain.DispatchParams{
		UserID:   sub.UserID,
		Category: domain.CategoryTemplateRejected,
		Title:    "Submission update",
		Body:     fmt.Sprintf("Your %s submission wasn't approved. Tap to see why.", sub.BankName),
		Data:     map[string]string{"bank_name": sub.BankName, "route": domain.RouteMySubmissions},
		DedupKey: fmt.Sprintf("submission_rejected_%s", sub.ID),
	}); dispatchErr != nil {
		s.logger.WarnContext(ctx, "notifyContributorRejected dispatch failed (best-effort)",
			"submission_id", sub.ID, "error", dispatchErr)
	}
}

// NotifyContributorPublished fires the "template now live" push + email to the
// submission's contributor. Best-effort: logs on failure, never returns an error.
func (s *TemplateSubmissionService) NotifyContributorPublished(ctx context.Context, submissionID, bankName string) {
	if s.notifSvc == nil {
		return
	}
	var sub *domain.TemplateSubmission
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		sub, err = s.repo.GetForAdmin(ctx, submissionID)
		return err
	})
	if err != nil || sub == nil {
		s.logger.WarnContext(ctx, "NotifyContributorPublished: submission lookup failed",
			"submission_id", submissionID, "error", err)
		return
	}
	if dispatchErr := s.notifSvc.Dispatch(ctx, domain.DispatchParams{
		UserID:   sub.UserID,
		Category: domain.CategoryTemplateLive,
		Title:    "Template now live",
		Body:     fmt.Sprintf("Your %s template is now live! Thank you for contributing.", bankName),
		Data:     map[string]string{"bank_name": bankName, "route": domain.RouteMySubmissions},
		DedupKey: fmt.Sprintf("submission_published_%s", submissionID),
	}); dispatchErr != nil {
		s.logger.WarnContext(ctx, "NotifyContributorPublished FCM failed (best-effort)",
			"submission_id", submissionID, "error", dispatchErr)
	}
}

// NotifyContributorsForPublishedTemplate fires the "template now live" push + email to
// all approved contributors of the given template.
func (s *TemplateSubmissionService) NotifyContributorsForPublishedTemplate(ctx context.Context, templateID, bankName string) {
	if s.notifSvc == nil {
		return
	}
	var userIds []string
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		userIds, err = s.repo.GetApprovedContributorIDsForBankTemplate(ctx, templateID)
		return err
	})
	if err != nil {
		s.logger.WarnContext(ctx, "NotifyContributorsForPublishedTemplate: querying contributors failed",
			"template_id", templateID, "error", err)
		return
	}
	for _, userID := range userIds {
		if dispatchErr := s.notifSvc.Dispatch(ctx, domain.DispatchParams{
			UserID:   userID,
			Category: domain.CategoryTemplateLive,
			Title:    "Template now live",
			Body:     fmt.Sprintf("Your %s template is now live! Thank you for contributing.", bankName),
			Data:     map[string]string{"bank_name": bankName, "route": domain.RouteMySubmissions},
			DedupKey: fmt.Sprintf("submission_published_template_%s_user_%s", templateID, userID),
		}); dispatchErr != nil {
			s.logger.WarnContext(ctx, "NotifyContributorsForPublishedTemplate FCM failed (best-effort)",
				"user_id", userID, "error", dispatchErr)
		}
	}
}

// ListPending returns pending submissions (no emails loaded) for the admin queue.
func (s *TemplateSubmissionService) ListPending(ctx context.Context, sort, order string, limit, offset int) ([]domain.TemplateSubmission, int, *domain.ProviderError) {
	var subs []domain.TemplateSubmission
	var total int
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		subs, total, err = s.repo.ListPending(ctx, sort, order, limit, offset)
		return err
	})
	if err != nil {
		return nil, 0, domain.NewInternalError("template_submission", "ListPending", err)
	}
	return subs, total, nil
}

// GetForAdmin returns a submission by ID with all emails, no user_id check.
func (s *TemplateSubmissionService) GetForAdmin(ctx context.Context, submissionID string) (*domain.TemplateSubmission, *domain.ProviderError) {
	var sub *domain.TemplateSubmission
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		sub, err = s.repo.GetForAdmin(ctx, submissionID)
		return err
	})
	if err != nil {
		if errors.Is(err, templatesubmission.ErrNotFound) {
			return nil, s.notFoundErr("GetForAdmin")
		}
		return nil, domain.NewInternalError("template_submission", "GetForAdmin", err)
	}
	return sub, nil
}

// TestSubmissionRules parses the sample email at emailIndex using the supplied
// rules without persisting anything.
func (s *TemplateSubmissionService) TestSubmissionRules(
	ctx context.Context,
	submissionID string,
	emailIndex int,
	rules domain.ParsingRules,
) (*domain.ExtractedTransaction, *domain.ProviderError) {
	var sub *domain.TemplateSubmission
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		sub, err = s.repo.GetForAdmin(ctx, submissionID)
		return err
	})
	if err != nil {
		if errors.Is(err, templatesubmission.ErrNotFound) {
			return nil, s.notFoundErr("TestSubmissionRules")
		}
		return nil, domain.NewInternalError("template_submission", "TestSubmissionRules", err)
	}
	if len(sub.Emails) == 0 {
		return nil, domain.NewValidationError("template_submission", "TestSubmissionRules",
			"submission has no sample emails", nil)
	}
	if emailIndex < 0 || emailIndex >= len(sub.Emails) {
		return nil, domain.NewValidationError("template_submission", "TestSubmissionRules",
			fmt.Sprintf("email_index %d out of range (0–%d)", emailIndex, len(sub.Emails)-1), nil)
	}

	sample := sub.Emails[emailIndex]
	rulesJSON, provErr := marshalRules(rules)
	if provErr != nil {
		return nil, provErr
	}
	msg := &domain.EmailMessage{
		From:    sample.BankEmail,
		Subject: sample.Subject,
		Body:    sample.Body,
	}
	if sample.ReceivedAt != nil {
		msg.ReceivedAt = *sample.ReceivedAt
	}
	extracted, parseErr := parser.Parse(msg, &domain.ParsingTemplate{ParsingRules: rulesJSON})
	if parseErr != nil {
		return nil, domain.NewValidationError("template_submission", "TestSubmissionRules",
			"parsing failed: "+parseErr.Error(), parseErr)
	}
	return extracted, nil
}

// diffVariant builds the stored variant for a submission, keeping only the
// override fields that differ from the base. existing is the variant being
// replaced (nil for a brand-new type); any field the submission leaves unset
// falls back to existing's value instead of silently reverting to the base,
// so an update that only touches one field doesn't wipe out the others.
func diffVariant(base domain.ParsingRules, existing *domain.TypeVariant, sub domain.TypeVariant) domain.TypeVariant {
	discriminator := sub.Discriminator
	if discriminator == nil && existing != nil {
		discriminator = existing.Discriminator
	} else if discriminator != nil && *discriminator == "" {
		// Explicit empty string clears a previously-set discriminator,
		// converting this variant back into the fallback slot — nil alone
		// is ambiguous with "field omitted" over JSON.
		discriminator = nil
	}

	res := domain.TypeVariant{
		Type:          sub.Type,
		Discriminator: discriminator,
	}

	amountPattern := sub.AmountPattern
	if amountPattern == nil && existing != nil {
		amountPattern = existing.AmountPattern
	}
	if amountPattern != nil && *amountPattern != base.AmountPattern {
		res.AmountPattern = amountPattern
	}

	merchantExtraction := sub.MerchantExtraction
	if merchantExtraction == nil && existing != nil {
		merchantExtraction = existing.MerchantExtraction
	}
	if merchantExtraction != nil {
		if merchantExtraction.Type != base.MerchantExtraction.Type || merchantExtraction.Pattern != base.MerchantExtraction.Pattern {
			res.MerchantExtraction = merchantExtraction
		}
	}

	dateFormats := sub.DateFormats
	if len(dateFormats) == 0 && existing != nil {
		dateFormats = existing.DateFormats
	}
	if len(dateFormats) > 0 && !reflect.DeepEqual(dateFormats, base.DateFormats) {
		res.DateFormats = dateFormats
	}

	currency := sub.Currency
	if currency == nil && existing != nil {
		currency = existing.Currency
	}
	if currency != nil {
		if base.Currency == nil || *currency != *base.Currency {
			res.Currency = currency
		}
	}

	currencyPattern := sub.CurrencyPattern
	if currencyPattern == nil && existing != nil {
		currencyPattern = existing.CurrencyPattern
	}
	if currencyPattern != nil {
		if base.CurrencyPattern == nil || *currencyPattern != *base.CurrencyPattern {
			res.CurrencyPattern = currencyPattern
		}
	}

	return res
}

// --- Bank coverage (create-step gating) ---

const (
	CoverageStatusLive     = "live"
	CoverageStatusInReview = "in_review"
)

// BankTakenType marks one transaction type as unavailable for a bank, either
// because a published template parses it or a submission in review claims it.
type BankTakenType struct {
	Type   string
	Status string // CoverageStatusLive | CoverageStatusInReview
}

// BankCoverage is one known bank and the transaction types already taken.
type BankCoverage struct {
	BankName string
	LogoURL  *string
	Taken    []BankTakenType
}

// Coverage returns every bank known to the system (published templates plus
// submissions in review) with the transaction types already taken. Powers the
// create-step suggestions and type gating; enforcement stays at ingestion.
func (s *TemplateSubmissionService) Coverage(ctx context.Context) ([]BankCoverage, *domain.ProviderError) {
	type entry struct {
		name  string
		logo  *string
		taken map[string]string // type → status; live wins over in_review
	}
	var order []string
	entries := map[string]*entry{}
	// Merge by bank email when known, else by normalised name.
	// ponytail: name-level merge is best-effort; duplicate spellings just
	// yield two suggestion rows and ingestion still enforces uniqueness.
	upsert := func(bankEmail, name string) *entry {
		key := "email:" + strings.ToLower(strings.TrimSpace(bankEmail))
		if strings.TrimSpace(bankEmail) == "" {
			key = "name:" + strings.ToLower(strings.TrimSpace(name))
		}
		if e, ok := entries[key]; ok {
			return e
		}
		e := &entry{name: name, taken: map[string]string{}}
		entries[key] = e
		order = append(order, key)
		return e
	}

	if s.templateSvc != nil {
		// ponytail: one oversized page instead of cursor-walking; revisit if
		// published templates ever approach this limit.
		templates, _, provErr := s.templateSvc.List(ctx, "", "", 10000, true)
		if provErr != nil {
			return nil, provErr
		}
		for i := range templates {
			t := &templates[i]
			var rules domain.ParsingRules
			if err := json.Unmarshal(t.ParsingRules, &rules); err != nil {
				s.logger.WarnContext(ctx, "Coverage: unparsable rules, skipping template",
					"template_id", t.ID, "error", err)
				continue
			}
			e := upsert(t.BankEmail, t.ProviderName)
			if e.logo == nil {
				e.logo = t.LogoURL
			}
			for _, v := range rules.Variants {
				if v.Type != "" {
					e.taken[v.Type] = CoverageStatusLive
				}
			}
		}
	}

	var inReview []templatesubmission.InReviewBank
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		inReview, err = s.repo.ListInReview(ctx)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("template_submission", "Coverage", err)
	}
	for _, r := range inReview {
		bankEmail := ""
		if r.BankEmail != nil {
			bankEmail = *r.BankEmail
		}
		e := upsert(bankEmail, r.BankName)
		if _, ok := e.taken[r.TransactionType]; !ok {
			e.taken[r.TransactionType] = CoverageStatusInReview
		}
	}

	out := make([]BankCoverage, 0, len(order))
	for _, key := range order {
		e := entries[key]
		taken := make([]BankTakenType, 0, len(e.taken))
		for _, tx := range []string{"debit", "credit", "reversal"} {
			if status, ok := e.taken[tx]; ok {
				taken = append(taken, BankTakenType{Type: tx, Status: status})
			}
		}
		out = append(out, BankCoverage{BankName: e.name, LogoURL: e.logo, Taken: taken})
	}
	return out, nil
}
