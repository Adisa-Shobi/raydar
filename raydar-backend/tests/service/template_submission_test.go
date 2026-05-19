package service_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/repository/templatesubmission"
	"github.com/shobi/raydar-backend/internal/service"
)

// --- Mock repo ---

type mockRepo struct {
	mu            sync.Mutex
	intents       map[string]*domain.TemplateSubmission // by id
	approvedByKey map[string]bool                       // key = user|bank|country
	createErr     error
	confirmErr    error
	discardErr    error
	createCalls   int
	confirmCalls  int
	discardCalls  int
	attachCalls   int
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		intents:       map[string]*domain.TemplateSubmission{},
		approvedByKey: map[string]bool{},
	}
}

func approvedKey(user, bank, country string) string { return user + "|" + bank + "|" + country }

func (m *mockRepo) CreateIntent(_ context.Context, p templatesubmission.CreateIntentParams) (*domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.createCalls++
	if m.createErr != nil {
		return nil, m.createErr
	}
	// Mirror the partial unique index: at most one approved row per (user, bank, country).
	if m.approvedByKey[approvedKey(p.UserID, p.BankName, p.Country)] {
		return nil, templatesubmission.ErrBankAlreadyApproved
	}
	sub := &domain.TemplateSubmission{
		ID:             "intent-" + p.Token,
		UserID:         p.UserID,
		BankName:       p.BankName,
		Country:        p.Country,
		Status:         domain.SubmissionStatusAwaitingForward,
		Token:          p.Token,
		TokenExpiresAt: p.TokenExpiresAt,
		SubmittedAt:    time.Now(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	m.intents[sub.ID] = sub
	return sub, nil
}

func (m *mockRepo) FindActiveByToken(_ context.Context, userID, token string) (*domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, in := range m.intents {
		if in.UserID == userID && in.Token == token && in.Status == domain.SubmissionStatusAwaitingForward && in.TokenExpiresAt.After(time.Now()) {
			cp := *in
			return &cp, nil
		}
	}
	return nil, templatesubmission.ErrNotFound
}

func (m *mockRepo) AttachRedactedEmail(_ context.Context, intentID string, p templatesubmission.AttachEmailParams) (*domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.attachCalls++
	in, ok := m.intents[intentID]
	if !ok || in.Status != domain.SubmissionStatusAwaitingForward {
		return nil, templatesubmission.ErrNotFound
	}
	in.Status = domain.SubmissionStatusRedactedPreview
	in.Emails = []domain.TemplateSubmissionEmail{{
		ID:                "email-1",
		SubmissionID:      intentID,
		Subject:           p.Subject,
		Body:              p.Body,
		SenderEmail:       p.SenderEmail,
		RedactionMetadata: p.RedactionMetadata,
	}}
	cp := *in
	return &cp, nil
}

func (m *mockRepo) Confirm(_ context.Context, userID, intentID string) (*domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.confirmCalls++
	if m.confirmErr != nil {
		return nil, m.confirmErr
	}
	in, ok := m.intents[intentID]
	if !ok || in.UserID != userID {
		return nil, templatesubmission.ErrNotFound
	}
	if in.Status != domain.SubmissionStatusRedactedPreview {
		return nil, templatesubmission.ErrWrongState
	}
	in.Status = domain.SubmissionStatusPending
	cp := *in
	return &cp, nil
}

func (m *mockRepo) Discard(_ context.Context, userID, intentID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.discardCalls++
	if m.discardErr != nil {
		return m.discardErr
	}
	in, ok := m.intents[intentID]
	if !ok || in.UserID != userID {
		return templatesubmission.ErrNotFound
	}
	if in.Status != domain.SubmissionStatusAwaitingForward && in.Status != domain.SubmissionStatusRedactedPreview {
		return templatesubmission.ErrWrongState
	}
	delete(m.intents, intentID)
	return nil
}

func (m *mockRepo) Get(_ context.Context, userID, intentID string) (*domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	in, ok := m.intents[intentID]
	if !ok || in.UserID != userID {
		return nil, templatesubmission.ErrNotFound
	}
	cp := *in
	return &cp, nil
}

func (m *mockRepo) ListByUser(_ context.Context, userID string) ([]domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.TemplateSubmission
	now := time.Now()
	for _, in := range m.intents {
		if in.UserID != userID {
			continue
		}
		// Only awaiting_forward rows drop out when the token expires; redacted
		// previews survive so the user can still confirm.
		if in.Status == domain.SubmissionStatusAwaitingForward && !in.TokenExpiresAt.After(now) {
			continue
		}
		out = append(out, *in)
	}
	return out, nil
}

func (m *mockRepo) DeleteExpired(_ context.Context) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var deleted int64
	now := time.Now()
	for id, in := range m.intents {
		if in.Status == domain.SubmissionStatusAwaitingForward && !in.TokenExpiresAt.After(now) {
			delete(m.intents, id)
			deleted++
		}
	}
	return deleted, nil
}

var _ templatesubmission.Repository = (*mockRepo)(nil)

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
	repo := newMockRepo()
	svc := newSvc(repo)

	sub, provErr := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity Bank",
		Country:  "KE",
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
	repo := newMockRepo()
	repo.approvedByKey[approvedKey("user-1", "Equity Bank", "KE")] = true
	svc := newSvc(repo)

	_, provErr := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity Bank", Country: "KE",
	})
	if provErr == nil {
		t.Fatal("expected conflict, got nil")
	}
	if provErr.Kind != domain.ErrConflict || provErr.Code != service.CodeBankAlreadyApproved {
		t.Fatalf("expected BANK_ALREADY_APPROVED conflict, got kind=%v code=%q", provErr.Kind, provErr.Code)
	}
}

// --- AttachForward ---

func TestAttachForward_MatchesActiveIntent(t *testing.T) {
	repo := newMockRepo()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity Bank", Country: "KE",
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
	if repo.attachCalls != 1 {
		t.Fatalf("expected 1 attach call, got %d", repo.attachCalls)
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
	repo := newMockRepo()
	svc := newSvc(repo)
	msg := &domain.EmailMessage{Subject: "[RDR-AAAA-AAAA] Receipt"}
	// No intent exists; the worker hand-off should return the typed sentinel
	// (rather than a real DB error) so the caller can log at info level and
	// keep the pipeline moving.
	err := svc.AttachForward(context.Background(), "user-1", "RDR-AAAA-AAAA-AAAA", msg)
	if !errors.Is(err, service.ErrStaleSubmissionToken) {
		t.Fatalf("expected ErrStaleSubmissionToken, got %v", err)
	}
	if repo.attachCalls != 0 {
		t.Fatalf("expected no attach on stale token, got %d calls", repo.attachCalls)
	}
}

func TestAttachForward_RedactorFailurePropagates(t *testing.T) {
	repo := newMockRepo()
	svc := service.NewTemplateSubmissionService(repo, failingRedactor{}, discardLog())
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", Country: "KE",
	})
	msg := &domain.EmailMessage{Body: "anything"}
	if err := svc.AttachForward(context.Background(), "user-1", sub.Token, msg); err == nil {
		t.Fatal("expected redactor failure to propagate, got nil")
	}
	if repo.attachCalls != 0 {
		t.Fatalf("expected no attach when redaction fails, got %d", repo.attachCalls)
	}
}

// --- Confirm ---

func TestConfirm_FlipsRedactedPreviewToPending(t *testing.T) {
	repo := newMockRepo()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", Country: "KE",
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
	repo := newMockRepo()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", Country: "KE",
	})
	// No forward yet — state is awaiting_forward.
	_, provErr := svc.Confirm(context.Background(), "user-1", sub.ID)
	if provErr == nil {
		t.Fatal("expected wrong-state error, got nil")
	}
	if provErr.Code != service.CodeWrongState {
		t.Fatalf("expected WRONG_STATE code, got %q", provErr.Code)
	}
}

func TestConfirm_NotFound(t *testing.T) {
	repo := newMockRepo()
	svc := newSvc(repo)
	_, provErr := svc.Confirm(context.Background(), "user-1", "nonexistent")
	if provErr == nil || provErr.Code != service.CodeIntentNotFound {
		t.Fatalf("expected INTENT_NOT_FOUND, got %+v", provErr)
	}
}

// --- Discard ---

func TestDiscard_AwaitingForward(t *testing.T) {
	repo := newMockRepo()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", Country: "KE",
	})
	if provErr := svc.Discard(context.Background(), "user-1", sub.ID); provErr != nil {
		t.Fatalf("Discard err: %+v", provErr)
	}
	if _, ok := repo.intents[sub.ID]; ok {
		t.Fatal("intent should have been deleted")
	}
}

func TestDiscard_WrongState(t *testing.T) {
	repo := newMockRepo()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", Country: "KE",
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
	repo := newMockRepo()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", Country: "KE",
	})
	// Force the row to be expired.
	repo.mu.Lock()
	repo.intents[sub.ID].TokenExpiresAt = time.Now().Add(-1 * time.Hour)
	repo.mu.Unlock()

	got, provErr := svc.ListMine(context.Background(), "user-1")
	if provErr != nil {
		t.Fatal(provErr)
	}
	if len(got) != 0 {
		t.Fatalf("expected expired intents filtered, got %d", len(got))
	}
}

func TestListMine_KeepsTerminalAndPendingRegardlessOfTokenAge(t *testing.T) {
	repo := newMockRepo()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", Country: "KE",
	})
	_ = svc.AttachForward(context.Background(), "user-1", sub.Token, &domain.EmailMessage{Body: "x"})
	_, _ = svc.Confirm(context.Background(), "user-1", sub.ID)

	repo.mu.Lock()
	repo.intents[sub.ID].TokenExpiresAt = time.Now().Add(-1 * time.Hour)
	repo.mu.Unlock()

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
	repo := newMockRepo()
	svc := newSvc(repo)
	sub, _ := svc.CreateIntent(context.Background(), "user-1", domain.CreateIntentParams{
		BankName: "Equity", Country: "KE",
	})
	_ = svc.AttachForward(context.Background(), "user-1", sub.Token, &domain.EmailMessage{Body: "x"})

	repo.mu.Lock()
	repo.intents[sub.ID].TokenExpiresAt = time.Now().Add(-1 * time.Hour)
	repo.mu.Unlock()

	got, _ := svc.ListMine(context.Background(), "user-1")
	if len(got) != 1 || got[0].Status != domain.SubmissionStatusRedactedPreview {
		t.Fatalf("redacted_preview must survive token expiry, got %+v", got)
	}
}
