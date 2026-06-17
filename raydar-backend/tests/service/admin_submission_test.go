package service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
	trepo "github.com/shobi/raydar-backend/internal/repository/template"
	"github.com/shobi/raydar-backend/internal/repository/templatesubmission"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/tests/testhelpers/tsubrepo"
)

// --- mock template.Repository for admin service tests ---

type mockTplRepo struct {
	mu        sync.Mutex
	store     map[string]*domain.ParsingTemplate
	nextID    int
	createErr error
}

func newMockTplRepo() *mockTplRepo {
	return &mockTplRepo{store: map[string]*domain.ParsingTemplate{}}
}

func (m *mockTplRepo) Create(_ context.Context, t domain.ParsingTemplate, _ []string) (*domain.ParsingTemplate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.createErr != nil {
		return nil, m.createErr
	}
	m.nextID++
	cp := t
	cp.ID = fmt.Sprintf("tpl-%d", m.nextID)
	cp.IsCurrent = true
	m.store[cp.ID] = &cp
	return &cp, nil
}

func (m *mockTplRepo) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.store, id)
	return nil
}

func (m *mockTplRepo) DeleteByID(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.store, id)
	return nil
}

func (m *mockTplRepo) liveCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.store)
}

func (m *mockTplRepo) FindByID(_ context.Context, _ string) (*domain.ParsingTemplate, error) {
	return nil, nil
}
func (m *mockTplRepo) FindByBankEmail(_ context.Context, _, _ string) (*domain.ParsingTemplate, error) {
	return nil, nil
}
func (m *mockTplRepo) List(_ context.Context, _, _ string, _ int, _ bool) ([]domain.ParsingTemplate, error) {
	return nil, nil
}
func (m *mockTplRepo) ListRegions(_ context.Context) ([]domain.Region, error) {
	return nil, nil
}
func (m *mockTplRepo) UpdateRules(_ context.Context, _ string, _ domain.ParsingTemplate, _ []string) (*domain.ParsingTemplate, error) {
	return nil, nil
}
func (m *mockTplRepo) Publish(_ context.Context, _ string) (*domain.ParsingTemplate, bool, error) {
	return nil, false, nil
}

// --- helpers ---

func newAdminSvc(subRepo templatesubmission.Repository, tplRepo trepo.Repository) *service.TemplateSubmissionService {
	logger := discardLog()
	tplSvc := service.NewTemplateService(tplRepo, logger)
	svc := service.NewTemplateSubmissionService(subRepo, service.NewRegexPIIRedactor(), logger)
	svc.WithAdminDeps(tplSvc, nil)
	return svc
}

func pendingSub(id, bankName string) *domain.TemplateSubmission {
	return &domain.TemplateSubmission{
		ID:       id,
		UserID:   "user-1",
		BankName: bankName,
		Country:  "KE",
		Status:   domain.SubmissionStatusPending,
		Emails: []domain.TemplateSubmissionEmail{
			{ID: "e1", SubmissionID: id, BankEmail: "alerts@bank.ke", Subject: "Debit alert", Body: "You were debited KES 500.00"},
		},
	}
}

func simpleRules() domain.ParsingRules {
	kes := "KES"
	return domain.ParsingRules{
		AmountPattern: `KES\s+([\d,]+\.\d{2})`,
		Currency:      &kes,
	}
}

// --- AdminApprove ---

func TestAdminApprove_HappyPath_SingleType(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-1", "Equity Bank")
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	created, provErr := svc.AdminApprove(context.Background(), "sub-1", "admin@raydar.io",
		service.AdminApproveInput{
			BankEmail:   "alerts@equitybank.co.ke",
			Rules:       simpleRules(),
			Types:       []string{"debit"},
		})
	if provErr != nil {
		t.Fatalf("unexpected error: %+v", provErr)
	}
	if len(created) != 1 {
		t.Fatalf("expected 1 template, got %d", len(created))
	}
	if created[0].TransactionType != "debit" {
		t.Errorf("expected transaction_type=debit, got %q", created[0].TransactionType)
	}
	if tplRepo.liveCount() != 1 {
		t.Errorf("expected 1 live template in repo, got %d", tplRepo.liveCount())
	}
}

func TestAdminApprove_HappyPath_MultipleTypes(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-2", "Equity Bank")
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	created, provErr := svc.AdminApprove(context.Background(), "sub-2", "admin@raydar.io",
		service.AdminApproveInput{
			BankEmail:   "alerts@equitybank.co.ke",
			Rules:       simpleRules(),
			Types:       []string{"debit", "credit"},
		})
	if provErr != nil {
		t.Fatalf("unexpected error: %+v", provErr)
	}
	if len(created) != 2 {
		t.Fatalf("expected 2 templates, got %d", len(created))
	}
	if tplRepo.liveCount() != 2 {
		t.Errorf("expected 2 live templates in repo, got %d", tplRepo.liveCount())
	}
}

func TestAdminApprove_NotFound(t *testing.T) {
	subRepo := tsubrepo.New()
	// ForAdminResult left nil → GetForAdmin returns ErrNotFound
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	_, provErr := svc.AdminApprove(context.Background(), "sub-missing", "admin@raydar.io",
		service.AdminApproveInput{Rules: simpleRules(), Types: []string{"debit"}})
	if provErr == nil || provErr.Kind != domain.ErrNotFound {
		t.Fatalf("expected not-found, got %+v", provErr)
	}
}

func TestAdminApprove_WrongState(t *testing.T) {
	subRepo := tsubrepo.New()
	sub := pendingSub("sub-3", "Equity Bank")
	sub.Status = domain.SubmissionStatusApproved
	subRepo.ForAdminResult = sub
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	_, provErr := svc.AdminApprove(context.Background(), "sub-3", "admin@raydar.io",
		service.AdminApproveInput{Rules: simpleRules(), Types: []string{"debit"}})
	if provErr == nil || provErr.Kind != domain.ErrConflict || provErr.Code != service.CodeWrongState {
		t.Fatalf("expected wrong-state, got %+v", provErr)
	}
}

func TestAdminApprove_EmptyTypes(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-4", "Equity Bank")
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	_, provErr := svc.AdminApprove(context.Background(), "sub-4", "admin@raydar.io",
		service.AdminApproveInput{Rules: simpleRules(), Types: []string{}})
	if provErr == nil || provErr.Kind != domain.ErrValidation {
		t.Fatalf("expected validation error for empty types, got %+v", provErr)
	}
}

func TestAdminApprove_InvalidType(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-5", "Equity Bank")
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	_, provErr := svc.AdminApprove(context.Background(), "sub-5", "admin@raydar.io",
		service.AdminApproveInput{Rules: simpleRules(), Types: []string{"unknown"}})
	if provErr == nil || provErr.Kind != domain.ErrValidation {
		t.Fatalf("expected validation error for unknown type, got %+v", provErr)
	}
}

func TestAdminApprove_ConflictTypeAlreadyCovered(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-6", "Equity Bank")
	tplRepo := newMockTplRepo()
	tplRepo.createErr = trepo.ErrSenderTypeExists
	svc := newAdminSvc(subRepo, tplRepo)

	_, provErr := svc.AdminApprove(context.Background(), "sub-6", "admin@raydar.io",
		service.AdminApproveInput{Rules: simpleRules(), Types: []string{"debit"}})
	if provErr == nil || provErr.Kind != domain.ErrConflict {
		t.Fatalf("expected conflict, got %+v", provErr)
	}
	if provErr.Code != service.CodeTypeAlreadyCovered {
		t.Errorf("expected code %q, got %q", service.CodeTypeAlreadyCovered, provErr.Code)
	}
}

func TestAdminApprove_OrphansCleanedOnMidLoopFailure(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-7", "Equity Bank")

	// Use a custom repo that succeeds on the first call and fails on the second.
	failOnSecondRepo := &failSecondCreateRepo{store: map[string]*domain.ParsingTemplate{}}
	tplSvc := service.NewTemplateService(failOnSecondRepo, discardLog())
	svc2 := service.NewTemplateSubmissionService(subRepo, service.NewRegexPIIRedactor(), discardLog())
	svc2.WithAdminDeps(tplSvc, nil)

	_, provErr := svc2.AdminApprove(context.Background(), "sub-7", "admin@raydar.io",
		service.AdminApproveInput{Rules: simpleRules(), Types: []string{"debit", "credit"}})
	if provErr == nil {
		t.Fatal("expected error on second create")
	}
	// First template must have been cleaned up.
	if failOnSecondRepo.liveCount() != 0 {
		t.Errorf("expected 0 live templates after rollback, got %d", failOnSecondRepo.liveCount())
	}
}

func TestAdminApprove_ConcurrentRaceCleanedUp(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-8", "Equity Bank")
	subRepo.ApproveErr = templatesubmission.ErrWrongState
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	_, provErr := svc.AdminApprove(context.Background(), "sub-8", "admin@raydar.io",
		service.AdminApproveInput{Rules: simpleRules(), Types: []string{"debit"}})
	if provErr == nil || provErr.Kind != domain.ErrConflict || provErr.Code != service.CodeWrongState {
		t.Fatalf("expected wrong-state from race, got %+v", provErr)
	}
	// Template created during the loop must be deleted on race loss.
	if tplRepo.liveCount() != 0 {
		t.Errorf("expected 0 live templates after race cleanup, got %d", tplRepo.liveCount())
	}
}

// failSecondCreateRepo succeeds on the first Create call and fails on all subsequent ones.
type failSecondCreateRepo struct {
	mu      sync.Mutex
	store   map[string]*domain.ParsingTemplate
	calls   int
	nextID  int
}

func (r *failSecondCreateRepo) Create(_ context.Context, t domain.ParsingTemplate, _ []string) (*domain.ParsingTemplate, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls++
	if r.calls > 1 {
		return nil, trepo.ErrSenderTypeExists
	}
	r.nextID++
	cp := t
	cp.ID = fmt.Sprintf("tpl-%d", r.nextID)
	cp.IsCurrent = true
	r.store[cp.ID] = &cp
	return &cp, nil
}

func (r *failSecondCreateRepo) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.store, id)
	return nil
}

func (r *failSecondCreateRepo) DeleteByID(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.store, id)
	return nil
}

func (r *failSecondCreateRepo) liveCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.store)
}

func (r *failSecondCreateRepo) FindByID(_ context.Context, _ string) (*domain.ParsingTemplate, error) {
	return nil, nil
}
func (r *failSecondCreateRepo) FindByBankEmail(_ context.Context, _, _ string) (*domain.ParsingTemplate, error) {
	return nil, nil
}
func (r *failSecondCreateRepo) List(_ context.Context, _, _ string, _ int, _ bool) ([]domain.ParsingTemplate, error) {
	return nil, nil
}
func (r *failSecondCreateRepo) ListRegions(_ context.Context) ([]domain.Region, error) {
	return nil, nil
}
func (r *failSecondCreateRepo) UpdateRules(_ context.Context, _ string, _ domain.ParsingTemplate, _ []string) (*domain.ParsingTemplate, error) {
	return nil, nil
}
func (r *failSecondCreateRepo) Publish(_ context.Context, _ string) (*domain.ParsingTemplate, bool, error) {
	return nil, false, nil
}

// --- AdminReject ---

func TestAdminReject_HappyPath(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-9", "Equity Bank")
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	provErr := svc.AdminReject(context.Background(), "sub-9", "admin@raydar.io", "Rules do not match sample email")
	if provErr != nil {
		t.Fatalf("unexpected error: %+v", provErr)
	}
}

func TestAdminReject_NotFound(t *testing.T) {
	subRepo := tsubrepo.New()
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	provErr := svc.AdminReject(context.Background(), "missing", "admin@raydar.io", "bad")
	if provErr == nil || provErr.Kind != domain.ErrNotFound {
		t.Fatalf("expected not-found, got %+v", provErr)
	}
}

func TestAdminReject_WrongState(t *testing.T) {
	subRepo := tsubrepo.New()
	sub := pendingSub("sub-10", "Equity Bank")
	sub.Status = domain.SubmissionStatusApproved
	subRepo.ForAdminResult = sub
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	provErr := svc.AdminReject(context.Background(), "sub-10", "admin@raydar.io", "reason")
	if provErr == nil || provErr.Kind != domain.ErrConflict || provErr.Code != service.CodeWrongState {
		t.Fatalf("expected wrong-state, got %+v", provErr)
	}
}

func TestAdminReject_ConcurrentRace(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-11", "Equity Bank")
	subRepo.RejectErr = templatesubmission.ErrWrongState
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	provErr := svc.AdminReject(context.Background(), "sub-11", "admin@raydar.io", "reason")
	if provErr == nil || provErr.Kind != domain.ErrConflict || provErr.Code != service.CodeWrongState {
		t.Fatalf("expected wrong-state from race, got %+v", provErr)
	}
}

// --- GetForAdmin ---

func TestGetForAdmin_HappyPath(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-12", "Equity Bank")
	svc := newSvc(subRepo)

	sub, provErr := svc.GetForAdmin(context.Background(), "sub-12")
	if provErr != nil {
		t.Fatalf("unexpected error: %+v", provErr)
	}
	if sub.ID != "sub-12" {
		t.Errorf("expected sub-12, got %q", sub.ID)
	}
}

func TestGetForAdmin_NotFound(t *testing.T) {
	subRepo := tsubrepo.New()
	svc := newSvc(subRepo)

	_, provErr := svc.GetForAdmin(context.Background(), "missing")
	if provErr == nil || provErr.Kind != domain.ErrNotFound {
		t.Fatalf("expected not-found, got %+v", provErr)
	}
}

// --- ListPending ---

func TestListPending_DelegatesToRepo(t *testing.T) {
	subRepo := tsubrepo.New()
	svc := newSvc(subRepo)

	subs, total, provErr := svc.ListPending(context.Background(), "submitted_at", "desc", 20, 0)
	if provErr != nil {
		t.Fatalf("unexpected error: %+v", provErr)
	}
	if subs == nil {
		subs = []domain.TemplateSubmission{}
	}
	if total != 0 {
		t.Errorf("expected 0 total, got %d", total)
	}
	_ = subs
}

// --- TestSubmissionRules ---

func TestTestSubmissionRules_HappyPath(t *testing.T) {
	subRepo := tsubrepo.New()
	rules, _ := json.Marshal(simpleRules())
	subRepo.ForAdminResult = &domain.TemplateSubmission{
		ID:     "sub-20",
		Status: domain.SubmissionStatusPending,
		Emails: []domain.TemplateSubmissionEmail{
			{BankEmail: "alerts@bank.ke", Subject: "Debit", Body: "You were debited KES 500.00"},
		},
	}
	svc := newSvc(subRepo)
	_ = rules

	extracted, provErr := svc.TestSubmissionRules(context.Background(), "sub-20", 0, simpleRules())
	if provErr != nil {
		t.Fatalf("unexpected error: %+v", provErr)
	}
	if extracted == nil {
		t.Fatal("expected extracted result, got nil")
	}
}

func TestTestSubmissionRules_NoEmails(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = &domain.TemplateSubmission{
		ID:     "sub-21",
		Status: domain.SubmissionStatusPending,
		Emails: []domain.TemplateSubmissionEmail{},
	}
	svc := newSvc(subRepo)

	_, provErr := svc.TestSubmissionRules(context.Background(), "sub-21", 0, simpleRules())
	if provErr == nil || provErr.Kind != domain.ErrValidation {
		t.Fatalf("expected validation error for no emails, got %+v", provErr)
	}
}

func TestTestSubmissionRules_OutOfRange(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-22", "Equity Bank")
	svc := newSvc(subRepo)

	_, provErr := svc.TestSubmissionRules(context.Background(), "sub-22", 5, simpleRules())
	if provErr == nil || provErr.Kind != domain.ErrValidation {
		t.Fatalf("expected validation error for out-of-range index, got %+v", provErr)
	}
}

func TestTestSubmissionRules_NotFound(t *testing.T) {
	subRepo := tsubrepo.New()
	svc := newSvc(subRepo)

	_, provErr := svc.TestSubmissionRules(context.Background(), "missing", 0, simpleRules())
	if provErr == nil || provErr.Kind != domain.ErrNotFound {
		t.Fatalf("expected not-found, got %+v", provErr)
	}
}
