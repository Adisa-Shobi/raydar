package service_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/repository/templatesubmission"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/tests/testhelpers/tsubrepo"
)

type failingRedactor struct{}

func (failingRedactor) Redact(_ context.Context, _ string) (string, domain.RedactionMetadata, error) {
	return "", domain.RedactionMetadata{}, errors.New("redactor boom")
}

func discardLog() *slog.Logger { return slog.New(slog.DiscardHandler) }

func newSvc(repo templatesubmission.Repository) *service.TemplateSubmissionService {
	return service.NewTemplateSubmissionService(repo, service.NewRegexPIIRedactor(), discardLog())
}

// --- CreateIntent ---

func TestCreateIntent_HappyPath(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)

	sub, provErr := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName:        "Equity Bank",
		TransactionType: "debit",
	})
	if provErr != nil {
		t.Fatalf("unexpected err: %+v", provErr)
	}
	if sub.Status != domain.SubmissionStatusAwaitingForward {
		t.Fatalf("expected awaiting_forward, got %s", sub.Status)
	}
	if service.ExtractSubmissionToken(sub.Token) != sub.Token {
		t.Fatalf("malformed token: %q", sub.Token)
	}
	if !sub.TokenExpiresAt.After(time.Now()) {
		t.Fatalf("token already expired: %v", sub.TokenExpiresAt)
	}
}

func TestCreateIntent_BlockedWhenApproved(t *testing.T) {
	repo := tsubrepo.New()
	repo.ApprovedByKey[tsubrepo.Key("user-1", "Equity Bank", "debit")] = true
	svc := newSvc(repo)

	_, provErr := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity Bank", TransactionType: "debit",
	})
	if provErr == nil {
		t.Fatal("expected conflict, got nil")
		return
	}
	if provErr.Kind != domain.ErrConflict || provErr.Code != service.CodeBankAlreadyApproved {
		t.Fatalf("expected BANK_ALREADY_APPROVED conflict, got kind=%v code=%q", provErr.Kind, provErr.Code)
	}
}

// --- AttachForward ---

func TestAttachForward_MatchesActiveIntent(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity Bank", TransactionType: "debit",
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-1",
		From:      "alerts@equitybank.co.ke",
		Subject:   "[" + sub.Token + "] Fwd: Equity Transaction Alert",
		Body:      "From: alerts@equitybank.co.ke\nHi John, your account 0123456789 was debited KES 1,200.00",
	}
	if err := svc.AttachForward(context.Background(), "user-1", sub.Token, msg); err != nil {
		t.Fatalf("AttachForward err: %v", err)
	}
	if repo.AttachCalls != 1 {
		t.Fatalf("expected 1 attach call, got %d", repo.AttachCalls)
	}

	got, provErr := svc.Get(context.Background(), "user-1", sub.ID)
	if provErr != nil {
		t.Fatalf("Get err: %+v", provErr)
	}
	if got.Status != domain.SubmissionStatusRedactedPreview {
		t.Fatalf("status not flipped: %s", got.Status)
	}
	if len(got.Emails) != 1 {
		t.Fatalf("expected 1 redacted email, got %d", len(got.Emails))
	}
	body := got.Emails[0].Body
	if strings.Contains(body, "0123456789") {
		t.Fatalf("account number leaked: %q", body)
	}
	if !strings.Contains(body, "KES 1,200.00") {
		t.Fatalf("amount was redacted but should survive (admin needs it for parsing): %q", body)
	}
}

// TestAttachForward_RedactsRecipientKeepsSender pins the distinction between
// the bank's From address (kept — admins need it) and the contributor's own
// To address (their PII — must be masked).
func TestAttachForward_RedactsRecipientKeepsSender(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity Bank", TransactionType: "debit",
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-1",
		From:      "alerts@equitybank.co.ke",
		Subject:   "[" + sub.Token + "] Fwd: Equity Transaction Alert",
		Body: "---------- Forwarded message ---------\n" +
			"From: Equity Bank <alerts@equitybank.co.ke>\n" +
			"To: John Doe <john@personal.com>\n" +
			"Hi John, your account 0123456789 was debited KES 1,200.00\n" +
			"cc notjohn@personal.com for questions",
	}
	if err := svc.AttachForward(context.Background(), "user-1", sub.Token, msg); err != nil {
		t.Fatalf("AttachForward err: %v", err)
	}

	got, provErr := svc.Get(context.Background(), "user-1", sub.ID)
	if provErr != nil {
		t.Fatalf("Get err: %+v", provErr)
	}
	body := got.Emails[0].Body
	if strings.Contains(body, "<john@personal.com>") {
		t.Fatalf("recipient email leaked: %q", body)
	}
	if !strings.Contains(body, "alerts@equitybank.co.ke") {
		t.Fatalf("bank sender address should survive (admin needs it): %q", body)
	}
	if !strings.Contains(body, "KES 1,200.00") {
		t.Fatalf("amount was redacted but should survive: %q", body)
	}
	if !strings.Contains(body, "notjohn@personal.com") {
		t.Fatalf("unrelated address containing the recipient as a substring should survive intact: %q", body)
	}
	if got.Emails[0].RedactionMetadata.Counts["RECIPIENT_EMAIL"] != 1 {
		t.Fatalf("expected RECIPIENT_EMAIL count 1, got metadata %+v", got.Emails[0].RedactionMetadata)
	}
}

// TestAttachForward_RedactsRecipientRegardlessOfCase pins that masking is
// case-insensitive: the To: header and any other occurrence of the same
// address elsewhere in the body may differ in case (email addresses are
// case-insensitive) and must all be caught.
func TestAttachForward_RedactsRecipientRegardlessOfCase(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity Bank", TransactionType: "debit",
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-1",
		From:      "alerts@equitybank.co.ke",
		Subject:   "[" + sub.Token + "] Fwd: Equity Transaction Alert",
		Body: "---------- Forwarded message ---------\n" +
			"From: Equity Bank <alerts@equitybank.co.ke>\n" +
			"To: <JOHN@PERSONAL.COM>\n" +
			"Hi John, your account 0123456789 was debited KES 1,200.00\n" +
			"Regards, sent from john@personal.com",
	}
	if err := svc.AttachForward(context.Background(), "user-1", sub.Token, msg); err != nil {
		t.Fatalf("AttachForward err: %v", err)
	}

	got, provErr := svc.Get(context.Background(), "user-1", sub.ID)
	if provErr != nil {
		t.Fatalf("Get err: %+v", provErr)
	}
	body := got.Emails[0].Body
	if strings.Contains(strings.ToLower(body), "john@personal.com") {
		t.Fatalf("recipient email leaked in some case variant: %q", body)
	}
	if got.Emails[0].RedactionMetadata.Counts["RECIPIENT_EMAIL"] != 2 {
		t.Fatalf("expected RECIPIENT_EMAIL count 2 (header + signature occurrence), got metadata %+v", got.Emails[0].RedactionMetadata)
	}
}

func TestAttachForward_DedupGate(t *testing.T) {
	subRepo := tsubrepo.New()
	tplRepo := newMockTplRepo()
	logger := discardLog()

	// Create an existing template that covers debit
	rulesBytes, _ := json.Marshal(simpleRules())
	tplRepo.store["tpl-existing"] = &domain.ParsingTemplate{
		ID:           "tpl-existing",
		BankEmail:    "alerts@equitybank.co.ke",
		ParsingRules: rulesBytes,
		IsCurrent:    true,
	}

	tplSvc := service.NewTemplateService(tplRepo, logger)
	svc := service.NewTemplateSubmissionService(subRepo, service.NewRegexPIIRedactor(), logger)
	svc.WithAdminDeps(tplSvc, nil)

	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity Bank", TransactionType: "debit",
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-1",
		From:      "alerts@equitybank.co.ke",
		Subject:   "[" + sub.Token + "] Fwd: Equity Transaction Alert",
		Body:      "From: alerts@equitybank.co.ke\nHi John, your account 0123456789 was debited KES 1,200.00",
	}

	// The forward should succeed without error, but the submission should be system-rejected
	if err := svc.AttachForward(context.Background(), "user-1", sub.Token, msg); err != nil {
		t.Fatalf("AttachForward err: %v", err)
	}

	got, provErr := svc.Get(context.Background(), "user-1", sub.ID)
	if provErr != nil {
		t.Fatalf("Get err: %+v", provErr)
	}
	if got.Status != domain.SubmissionStatusRejected {
		t.Fatalf("expected status rejected due to dedup gate, got %s", got.Status)
	}
	if got.RejectionReason == nil || !strings.Contains(*got.RejectionReason, "ALREADY_COVERED") {
		reason := "<nil>"
		if got.RejectionReason != nil {
			reason = *got.RejectionReason
		}
		t.Fatalf("expected rejection reason to mention 'ALREADY_COVERED', got %q", reason)
	}
}

// TestAttachForward_NewTypeLetsThrough verifies the dedup gate only rejects
// what's genuinely already covered: a bank with an existing debit-only
// template must not block a credit contribution for the same bank.
func TestAttachForward_NewTypeLetsThrough(t *testing.T) {
	subRepo := tsubrepo.New()
	tplRepo := newMockTplRepo()
	logger := discardLog()

	// Existing template only recognizes debit (a real discriminator, not a
	// catch-all fallback) — it has no variant that covers credit.
	kes := "KES"
	rulesBytes, _ := json.Marshal(domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:          "debit",
			Discriminator: ptr("(?i)\\bdebit\\b"),
			AmountPattern: ptr(`KES\s+([\d,]+\.\d{2})`),
			Currency:      &kes,
		}},
	})
	tplRepo.store["tpl-existing"] = &domain.ParsingTemplate{
		ID:           "tpl-existing",
		BankEmail:    "alerts@equitybank.co.ke",
		ParsingRules: rulesBytes,
		IsCurrent:    true,
	}

	tplSvc := service.NewTemplateService(tplRepo, logger)
	svc := service.NewTemplateSubmissionService(subRepo, service.NewRegexPIIRedactor(), logger)
	svc.WithAdminDeps(tplSvc, nil)

	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity Bank", TransactionType: "credit",
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-1",
		From:      "alerts@equitybank.co.ke",
		Subject:   "[" + sub.Token + "] Fwd: Equity Transaction Alert",
		Body:      "From: alerts@equitybank.co.ke\nHi John, your account 0123456789 was credited KES 1,200.00",
	}

	if err := svc.AttachForward(context.Background(), "user-1", sub.Token, msg); err != nil {
		t.Fatalf("AttachForward err: %v", err)
	}

	got, provErr := svc.Get(context.Background(), "user-1", sub.ID)
	if provErr != nil {
		t.Fatalf("Get err: %+v", provErr)
	}
	if got.Status != domain.SubmissionStatusRedactedPreview {
		t.Fatalf("expected status redacted_preview (new type let through), got %s (reason: %v)", got.Status, got.RejectionReason)
	}
}

func TestAttachForward_StaleTokenReturnsSentinel(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	msg := &domain.EmailMessage{Subject: "[RDR-AAAA-AAAA] Receipt"}
	// No intent exists; the worker hand-off should return the typed sentinel
	// (rather than a real DB error) so the caller can log at info level and
	// keep the pipeline moving.
	err := svc.AttachForward(context.Background(), "user-1", "RDR-AAAA-AAAA-AAAA", msg)
	if !errors.Is(err, service.ErrStaleSubmissionToken) {
		t.Fatalf("expected ErrStaleSubmissionToken, got %v", err)
	}
	if repo.AttachCalls != 0 {
		t.Fatalf("expected no attach on stale token, got %d calls", repo.AttachCalls)
	}
}

func TestAttachForward_RedactorFailurePropagates(t *testing.T) {
	repo := tsubrepo.New()
	svc := service.NewTemplateSubmissionService(repo, failingRedactor{}, discardLog())
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", TransactionType: "debit",
	})
	msg := &domain.EmailMessage{Body: "anything"}
	if err := svc.AttachForward(context.Background(), "user-1", sub.Token, msg); err == nil {
		t.Fatal("expected redactor failure to propagate, got nil")
	}
	if repo.AttachCalls != 0 {
		t.Fatalf("expected no attach when redaction fails, got %d", repo.AttachCalls)
	}
}

// --- Confirm ---

func TestConfirm_FlipsRedactedPreviewToPending(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", TransactionType: "debit",
	})
	_ = svc.AttachForward(context.Background(), "user-1", sub.Token, &domain.EmailMessage{Body: "Hello"})

	got, provErr := svc.Confirm(context.Background(), "user-1", sub.ID)
	if provErr != nil {
		t.Fatalf("Confirm err: %+v", provErr)
	}
	if got.Status != domain.SubmissionStatusPending {
		t.Fatalf("expected pending, got %s", got.Status)
	}
}

func TestConfirm_WrongState(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", TransactionType: "debit",
	})
	// No forward yet — state is awaiting_forward.
	_, provErr := svc.Confirm(context.Background(), "user-1", sub.ID)
	if provErr == nil {
		t.Fatal("expected wrong-state error, got nil")
		return
	}
	if provErr.Code != service.CodeWrongState {
		t.Fatalf("expected WRONG_STATE code, got %q", provErr.Code)
	}
}

func TestConfirm_NotFound(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	_, provErr := svc.Confirm(context.Background(), "user-1", "nonexistent")
	if provErr == nil || provErr.Code != service.CodeIntentNotFound {
		t.Fatalf("expected INTENT_NOT_FOUND, got %+v", provErr)
	}
}

// --- Discard ---

func TestDiscard_AwaitingForward(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", TransactionType: "debit",
	})
	if provErr := svc.Discard(context.Background(), "user-1", sub.ID); provErr != nil {
		t.Fatalf("Discard err: %+v", provErr)
	}
	if _, ok := repo.Intents[sub.ID]; ok {
		t.Fatal("intent should have been deleted")
	}
}

func TestDiscard_WrongState(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", TransactionType: "debit",
	})
	_ = svc.AttachForward(context.Background(), "user-1", sub.Token, &domain.EmailMessage{Body: "x"})
	_, _ = svc.Confirm(context.Background(), "user-1", sub.ID)

	// Now pending — discard should refuse.
	provErr := svc.Discard(context.Background(), "user-1", sub.ID)
	if provErr == nil || provErr.Code != service.CodeWrongState {
		t.Fatalf("expected WRONG_STATE, got %+v", provErr)
	}
}

// --- ListMine ---

func TestListMine_FiltersExpiredAwaitingIntents(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", TransactionType: "debit",
	})
	// Force the row to be expired.
	repo.ExpireIntent(sub.ID)

	got, provErr := svc.ListMine(context.Background(), "user-1")
	if provErr != nil {
		t.Fatal(provErr)
	}
	if len(got) != 0 {
		t.Fatalf("expected expired intents filtered, got %d", len(got))
	}
}

func TestListMine_KeepsTerminalAndPendingRegardlessOfTokenAge(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", TransactionType: "debit",
	})
	_ = svc.AttachForward(context.Background(), "user-1", sub.Token, &domain.EmailMessage{Body: "x"})
	_, _ = svc.Confirm(context.Background(), "user-1", sub.ID)

	repo.ExpireIntent(sub.ID)

	got, _ := svc.ListMine(context.Background(), "user-1")
	if len(got) != 1 || got[0].Status != domain.SubmissionStatusPending {
		t.Fatalf("pending submission should survive token expiry, got %+v", got)
	}
}

// TestListMine_KeepsRedactedPreviewAfterTokenExpiry pins the contract that
// once redaction has run, the user keeps their preview indefinitely — only
// awaiting_forward rows drop out when the token expires. Regression on this
// would erase users' previews before they can confirm.
func TestListMine_KeepsRedactedPreviewAfterTokenExpiry(t *testing.T) {
	repo := tsubrepo.New()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", TransactionType: "debit",
	})
	_ = svc.AttachForward(context.Background(), "user-1", sub.Token, &domain.EmailMessage{Body: "x"})

	repo.ExpireIntent(sub.ID)

	got, _ := svc.ListMine(context.Background(), "user-1")
	if len(got) != 1 || got[0].Status != domain.SubmissionStatusRedactedPreview {
		t.Fatalf("redacted_preview must survive token expiry, got %+v", got)
	}
}
