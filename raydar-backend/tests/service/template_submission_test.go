package service_test

import (
	"context"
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

func (failingRedactor) Redact(_ string) (string, domain.RedactionMetadata, error) {
	return "", domain.RedactionMetadata{}, errors.New("redactor exploded")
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
		BankName: "Equity Bank",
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
		Body:      "Hi John, your account 0123456789 was debited KES 1,200.00",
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
	if strings.Contains(body, "John") {
		t.Fatalf("name leaked into redacted body: %q", body)
	}
	if strings.Contains(body, "0123456789") {
		t.Fatalf("account number leaked: %q", body)
	}
	if !strings.Contains(body, "KES 1,200.00") {
		t.Fatalf("amount was redacted but should survive (admin needs it for parsing): %q", body)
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
