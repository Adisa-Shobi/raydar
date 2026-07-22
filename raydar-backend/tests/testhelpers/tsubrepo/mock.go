// Package tsubrepo is a test-only in-memory implementation of
// templatesubmission.Repository. Used by both service and handler tests.
package tsubrepo

import (
	"context"
	"sync"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/repository/templatesubmission"
)

// Mock implements templatesubmission.Repository in memory. All counters and
// error-injection fields are opt-in; zero-value behaviour is "succeed".
type Mock struct {
	mu sync.Mutex

	Intents       map[string]*domain.TemplateSubmission // by id
	ApprovedByKey map[string]bool                       // key = user|bank|txtype

	// Error injection — leave nil for the default code path.
	CreateErr          error
	ConfirmErr         error
	DiscardErr         error
	HasActiveIntentErr error
	SystemRejectErr    error

	// Admin injection — leave nil for default (not-found / success).
	ForAdminResult *domain.TemplateSubmission
	ForAdminErr    error
	ApproveErr     error
	RejectErr      error

	// Coverage injection.
	InReviewResult []templatesubmission.InReviewBank
	InReviewErr    error

	// Call counters (always tracked).
	CreateCalls          int
	ConfirmCalls         int
	DiscardCalls         int
	AttachCalls          int
	HasActiveIntentCalls int
	SystemRejectCalls    int
}

func derefOr(s *string, fallback string) string {
	if s == nil {
		return fallback
	}
	return *s
}

func New() *Mock {
	return &Mock{
		Intents:       map[string]*domain.TemplateSubmission{},
		ApprovedByKey: map[string]bool{},
	}
}

func Key(user, bank, txType string) string { return user + "|" + bank + "|" + txType }

func (m *Mock) CreateIntent(_ context.Context, p templatesubmission.CreateIntentParams) (*domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CreateCalls++
	if m.CreateErr != nil {
		return nil, m.CreateErr
	}
	if m.ApprovedByKey[Key(p.UserID, p.BankName, p.TransactionType)] {
		return nil, templatesubmission.ErrBankAlreadyApproved
	}
	now := time.Now()
	sub := &domain.TemplateSubmission{
		ID:              "intent-" + p.Token,
		UserID:          p.UserID,
		BankName:        p.BankName,
		TransactionType: p.TransactionType,
		Status:          domain.SubmissionStatusAwaitingForward,
		Token:           p.Token,
		TokenExpiresAt:  p.TokenExpiresAt,
		SubmittedAt:     now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	m.Intents[sub.ID] = sub
	return sub, nil
}

func (m *Mock) FindActiveByToken(_ context.Context, userID, token string) (*domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, in := range m.Intents {
		if in.UserID == userID && in.Token == token &&
			in.Status == domain.SubmissionStatusAwaitingForward &&
			in.TokenExpiresAt.After(time.Now()) {
			cp := *in
			return &cp, nil
		}
	}
	return nil, templatesubmission.ErrNotFound
}

func (m *Mock) HasActiveAwaitingForward(_ context.Context, userID string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.HasActiveIntentCalls++
	if m.HasActiveIntentErr != nil {
		return false, m.HasActiveIntentErr
	}
	now := time.Now()
	for _, in := range m.Intents {
		if in.UserID == userID &&
			in.Status == domain.SubmissionStatusAwaitingForward &&
			in.TokenExpiresAt.After(now) {
			return true, nil
		}
	}
	return false, nil
}

func (m *Mock) AttachRedactedEmail(_ context.Context, intentID string, p templatesubmission.AttachEmailParams) (*domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.AttachCalls++
	in, ok := m.Intents[intentID]
	if !ok || in.Status != domain.SubmissionStatusAwaitingForward {
		return nil, templatesubmission.ErrNotFound
	}
	in.Status = domain.SubmissionStatusRedactedPreview
	in.Emails = []domain.TemplateSubmissionEmail{{
		ID:                "email-1",
		SubmissionID:      intentID,
		Subject:           p.Subject,
		Body:              p.Body,
		BankEmail:         derefOr(p.BankEmail, ""),
		RedactionMetadata: p.RedactionMetadata,
	}}
	cp := *in
	return &cp, nil
}

func (m *Mock) Confirm(_ context.Context, userID, intentID string) (*domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ConfirmCalls++
	if m.ConfirmErr != nil {
		return nil, m.ConfirmErr
	}
	in, ok := m.Intents[intentID]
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

func (m *Mock) Discard(_ context.Context, userID, intentID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.DiscardCalls++
	if m.DiscardErr != nil {
		return m.DiscardErr
	}
	in, ok := m.Intents[intentID]
	if !ok || in.UserID != userID {
		return templatesubmission.ErrNotFound
	}
	if in.Status != domain.SubmissionStatusAwaitingForward && in.Status != domain.SubmissionStatusRedactedPreview {
		return templatesubmission.ErrWrongState
	}
	delete(m.Intents, intentID)
	return nil
}

func (m *Mock) Get(_ context.Context, userID, intentID string) (*domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	in, ok := m.Intents[intentID]
	if !ok || in.UserID != userID {
		return nil, templatesubmission.ErrNotFound
	}
	cp := *in
	return &cp, nil
}

func (m *Mock) ListByUser(_ context.Context, userID string) ([]domain.TemplateSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.TemplateSubmission
	now := time.Now()
	for _, in := range m.Intents {
		if in.UserID != userID {
			continue
		}
		// Expired awaiting_forward rows drop; redacted_preview survives.
		if in.Status == domain.SubmissionStatusAwaitingForward && !in.TokenExpiresAt.After(now) {
			continue
		}
		out = append(out, *in)
	}
	return out, nil
}

func (m *Mock) DeleteExpired(_ context.Context) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var deleted int64
	now := time.Now()
	for id, in := range m.Intents {
		if in.Status == domain.SubmissionStatusAwaitingForward && !in.TokenExpiresAt.After(now) {
			delete(m.Intents, id)
			deleted++
		}
	}
	return deleted, nil
}

// SeedRedactedPreview flips an existing intent to redacted_preview with one
// attached email — useful for tests that exercise Confirm/Discard transitions
// without going through AttachRedactedEmail.
func (m *Mock) SeedRedactedPreview(intentID, redactedBody string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	in, ok := m.Intents[intentID]
	if !ok {
		return
	}
	in.Status = domain.SubmissionStatusRedactedPreview
	in.Emails = []domain.TemplateSubmissionEmail{{
		ID: "email-seed", SubmissionID: intentID, Body: redactedBody,
	}}
}

// ExpireIntent rewinds the intent's token expiry into the past. Use to test
// the ListByUser / DeleteExpired filter without exposing the mutex.
func (m *Mock) ExpireIntent(intentID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if in, ok := m.Intents[intentID]; ok {
		in.TokenExpiresAt = time.Now().Add(-1 * time.Hour)
	}
}

func (m *Mock) SystemReject(_ context.Context, submissionID, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.SystemRejectCalls++
	if m.SystemRejectErr != nil {
		return m.SystemRejectErr
	}
	in, ok := m.Intents[submissionID]
	if !ok || in.Status != domain.SubmissionStatusAwaitingForward {
		return templatesubmission.ErrWrongState
	}
	in.Status = domain.SubmissionStatusRejected
	in.RejectionReason = &reason
	return nil
}

// --- Admin methods ---

func (m *Mock) ListPending(_ context.Context, _, _ string, _, _ int) ([]domain.TemplateSubmission, int, error) {
	return nil, 0, nil
}

func (m *Mock) GetForAdmin(_ context.Context, _ string) (*domain.TemplateSubmission, error) {
	if m.ForAdminErr != nil {
		return nil, m.ForAdminErr
	}
	if m.ForAdminResult != nil {
		cp := *m.ForAdminResult
		return &cp, nil
	}
	return nil, templatesubmission.ErrNotFound
}

func (m *Mock) GetApprovedContributorIDsForBankTemplate(_ context.Context, _ string) ([]string, error) {
	return nil, nil
}

func (m *Mock) Approve(_ context.Context, _, _ string, _ []string) error {
	return m.ApproveErr
}

func (m *Mock) Reject(_ context.Context, _, _, _ string) error {
	return m.RejectErr
}

func (m *Mock) ListInReview(_ context.Context) ([]templatesubmission.InReviewBank, error) {
	if m.InReviewErr != nil {
		return nil, m.InReviewErr
	}
	return m.InReviewResult, nil
}

var _ templatesubmission.Repository = (*Mock)(nil)
