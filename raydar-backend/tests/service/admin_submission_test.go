package service_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
	mu          sync.Mutex
	store       map[string]*domain.ParsingTemplate
	nextID      int
	createErr   error
	revertCalls []revertCall
}

type revertCall struct {
	oldID, newID string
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
func (m *mockTplRepo) FindCurrentIDsByBankEmails(_ context.Context, _ []string) (map[string]string, error) {
	return nil, nil
}
func (m *mockTplRepo) FindByBankEmail(_ context.Context, email string) (*domain.ParsingTemplate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range m.store {
		if strings.EqualFold(t.BankEmail, email) {
			return t, nil
		}
	}
	return nil, nil // Return nil, nil when not found
}
func (m *mockTplRepo) List(_ context.Context, _, _ string, _ int, _ bool) ([]domain.ParsingTemplate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.ParsingTemplate
	for _, t := range m.store {
		if t.IsCurrent {
			out = append(out, *t)
		}
	}
	return out, nil
}
func (m *mockTplRepo) ListRegions(_ context.Context) ([]domain.Region, error) {
	return nil, nil
}
func (m *mockTplRepo) UpdateRules(_ context.Context, id string, t domain.ParsingTemplate, _ []string) (*domain.ParsingTemplate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if existing, ok := m.store[id]; ok {
		existing.ParsingRules = t.ParsingRules
		return existing, nil
	}
	return nil, nil
}

func (m *mockTplRepo) RevertVersion(_ context.Context, oldID, newID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.revertCalls = append(m.revertCalls, revertCall{oldID: oldID, newID: newID})
	if newID != oldID {
		delete(m.store, newID)
	}
	if t, ok := m.store[oldID]; ok {
		t.IsCurrent = true
	}
	return nil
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
		Variants: []domain.TypeVariant{{
			Type:          "debit",
			AmountPattern: ptr(`KES\s+([\d,]+\.\d{2})`),
			Currency:      &kes,
		}},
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
			BankEmail: "alerts@equitybank.co.ke",
			Rules:     simpleRules(),
		})
	if provErr != nil {
		t.Fatalf("unexpected error: %+v", provErr)
	}
	if len(created) != 1 {
		t.Fatalf("expected 1 template, got %d", len(created))
	}
	if tplRepo.liveCount() != 1 {
		t.Errorf("expected 1 live template in repo, got %d", tplRepo.liveCount())
	}
}

func TestAdminApprove_Merge(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-1", "Equity Bank")
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	// Step 1: Approve debit variant.
	created, provErr := svc.AdminApprove(context.Background(), "sub-1", "admin@raydar.io",
		service.AdminApproveInput{
			BankEmail: "alerts@equitybank.co.ke",
			Rules:     simpleRules(),
		})
	if provErr != nil {
		t.Fatalf("unexpected error on first approve: %+v", provErr)
	}

	// Step 2: Approve credit variant for the same bank.
	subRepo.ForAdminResult = pendingSub("sub-2", "Equity Bank")
	creditRules := domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:          "credit",
			AmountPattern: ptr(`KES\s+([\d,]+\.\d{2})`),
			Discriminator: ptr("(?i)\\bcredit\\b"),
		}},
	}
	merged, provErr := svc.AdminApprove(context.Background(), "sub-2", "admin@raydar.io",
		service.AdminApproveInput{
			BankEmail: "alerts@equitybank.co.ke",
			Rules:     creditRules,
		})
	if provErr != nil {
		t.Fatalf("unexpected error on second approve: %+v", provErr)
	}

	if len(merged) != 1 {
		t.Fatalf("expected 1 template returned, got %d", len(merged))
	}
	if merged[0].ID != created[0].ID {
		t.Errorf("expected merged template to have the same ID as the first, got %s vs %s", merged[0].ID, created[0].ID)
	}

	var savedRules domain.ParsingRules
	if err := json.Unmarshal(merged[0].ParsingRules, &savedRules); err != nil {
		t.Fatalf("failed to unmarshal rules: %v", err)
	}
	if len(savedRules.Variants) != 2 {
		t.Fatalf("expected 2 variants after merge, got %d", len(savedRules.Variants))
	}
}

// TestAdminApprove_Merge_PreservesUntouchedOverrides covers resubmitting a
// correction for a type that's already approved: a follow-up submission that
// only fixes AmountPattern must not wipe out the Currency override the first
// approval already set, even though the follow-up's variant leaves Currency nil.
func TestAdminApprove_Merge_PreservesUntouchedOverrides(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-1", "Equity Bank")
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	_, provErr := svc.AdminApprove(context.Background(), "sub-1", "admin@raydar.io",
		service.AdminApproveInput{BankEmail: "alerts@equitybank.co.ke", Rules: simpleRules()})
	if provErr != nil {
		t.Fatalf("unexpected error on first approve: %+v", provErr)
	}

	subRepo.ForAdminResult = pendingSub("sub-2", "Equity Bank")
	correction := domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:          "debit",
			AmountPattern: ptr(`KES\s+([\d,]+\.\d{2})\s+only`),
		}},
	}
	merged, provErr := svc.AdminApprove(context.Background(), "sub-2", "admin@raydar.io",
		service.AdminApproveInput{BankEmail: "alerts@equitybank.co.ke", Rules: correction})
	if provErr != nil {
		t.Fatalf("unexpected error on correction approve: %+v", provErr)
	}

	var savedRules domain.ParsingRules
	if err := json.Unmarshal(merged[0].ParsingRules, &savedRules); err != nil {
		t.Fatalf("failed to unmarshal rules: %v", err)
	}
	if len(savedRules.Variants) != 1 {
		t.Fatalf("expected 1 variant, got %d", len(savedRules.Variants))
	}
	v := savedRules.Variants[0]
	if v.AmountPattern == nil || *v.AmountPattern != `KES\s+([\d,]+\.\d{2})\s+only` {
		t.Errorf("expected corrected AmountPattern to be applied, got %v", v.AmountPattern)
	}
	if v.Currency == nil || *v.Currency != "KES" {
		t.Errorf("expected pre-existing Currency override to survive the correction, got %v", v.Currency)
	}
}

func TestAdminApprove_ConcurrentRaceCleanedUp(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-8", "Equity Bank")
	subRepo.ApproveErr = templatesubmission.ErrWrongState
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	_, provErr := svc.AdminApprove(context.Background(), "sub-8", "admin@raydar.io",
		service.AdminApproveInput{Rules: simpleRules()})
	if provErr == nil || provErr.Kind != domain.ErrConflict || provErr.Code != service.CodeWrongState {
		t.Fatalf("expected wrong-state from race, got %+v", provErr)
	}
	// Template created during the loop must be deleted on race loss.
	if tplRepo.liveCount() != 0 {
		t.Errorf("expected 0 live templates after race cleanup, got %d", tplRepo.liveCount())
	}
}

// TestAdminApprove_UpdatePath_ApproveFailure_RevertsVersion covers a
// non-race repo.Approve failure (e.g. a transient DB error) after the
// template row has already been updated to a new version for a second
// contribution on an already-existing bank template. Update commits
// independently of Approve, so without a compensating revert the bank would
// be left live on unapproved rules while its submission stays stuck pending.
func TestAdminApprove_UpdatePath_ApproveFailure_RevertsVersion(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-1", "Equity Bank")
	tplRepo := newMockTplRepo()
	svc := newAdminSvc(subRepo, tplRepo)

	created, provErr := svc.AdminApprove(context.Background(), "sub-1", "admin@raydar.io",
		service.AdminApproveInput{BankEmail: "alerts@equitybank.co.ke", Rules: simpleRules()})
	if provErr != nil {
		t.Fatalf("unexpected error on first approve: %+v", provErr)
	}

	subRepo.ForAdminResult = pendingSub("sub-2", "Equity Bank")
	subRepo.ApproveErr = errors.New("transient db error")
	creditRules := domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:          "credit",
			AmountPattern: ptr(`KES\s+([\d,]+\.\d{2})`),
			Discriminator: ptr("(?i)\\bcredit\\b"),
		}},
	}
	_, provErr = svc.AdminApprove(context.Background(), "sub-2", "admin@raydar.io",
		service.AdminApproveInput{BankEmail: "alerts@equitybank.co.ke", Rules: creditRules})
	if provErr == nil {
		t.Fatalf("expected an error from the failed approve, got nil")
	}

	if len(tplRepo.revertCalls) != 1 {
		t.Fatalf("expected exactly 1 revert call, got %d", len(tplRepo.revertCalls))
	}
	if tplRepo.revertCalls[0].oldID != created[0].ID {
		t.Errorf("expected revert to restore the pre-existing template %s, got %s", created[0].ID, tplRepo.revertCalls[0].oldID)
	}
}

// failSecondCreateRepo succeeds on the first Create call and fails on all subsequent ones.
type failSecondCreateRepo struct {
	mu     sync.Mutex
	store  map[string]*domain.ParsingTemplate
	calls  int
	nextID int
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
func (r *failSecondCreateRepo) FindCurrentIDsByBankEmails(_ context.Context, _ []string) (map[string]string, error) {
	return nil, nil
}
func (r *failSecondCreateRepo) FindByBankEmail(_ context.Context, _ string) (*domain.ParsingTemplate, error) {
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
func (r *failSecondCreateRepo) RevertVersion(_ context.Context, _, _ string) error {
	return nil
}

// TestAdminApprove_ConcurrentCreateRace covers the window where two admins
// approve different submissions for the same not-yet-onboarded bank at once:
// both see existing == nil (FindByBankEmail hasn't caught up yet) and both
// attempt Create. The DB's unique constraint lets only one through; the loser
// must surface as a conflict, not a duplicate row or a panic.
func TestAdminApprove_ConcurrentCreateRace(t *testing.T) {
	subRepo := tsubrepo.New()
	tplRepo := &failSecondCreateRepo{store: map[string]*domain.ParsingTemplate{}}
	svc := newAdminSvc(subRepo, tplRepo)

	subRepo.ForAdminResult = pendingSub("sub-9", "Equity Bank")
	winner, provErr := svc.AdminApprove(context.Background(), "sub-9", "admin@raydar.io",
		service.AdminApproveInput{Rules: simpleRules()})
	if provErr != nil {
		t.Fatalf("unexpected error on first approve: %+v", provErr)
	}
	if len(winner) != 1 {
		t.Fatalf("expected 1 template from first approve, got %d", len(winner))
	}

	subRepo.ForAdminResult = pendingSub("sub-10", "Equity Bank")
	_, provErr = svc.AdminApprove(context.Background(), "sub-10", "admin@raydar.io",
		service.AdminApproveInput{Rules: simpleRules()})
	if provErr == nil || provErr.Kind != domain.ErrConflict {
		t.Fatalf("expected conflict from losing the create race, got %+v", provErr)
	}
	if tplRepo.liveCount() != 1 {
		t.Errorf("expected exactly 1 live template after the race, got %d", tplRepo.liveCount())
	}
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

func ptr[T any](v T) *T { return &v }

// --- AdminReject notification ---

func newAdminSvcWithNotif(subRepo templatesubmission.Repository, tplRepo trepo.Repository, prov *mockNotificationProvider) *service.TemplateSubmissionService {
	logger := discardLog()
	svc := service.NewTemplateSubmissionService(subRepo, service.NewRegexPIIRedactor(), logger)
	svc.WithAdminDeps(service.NewTemplateService(tplRepo, logger), newNotifSvcWithRenderer(prov, &fakeMailer{}))
	return svc
}

func TestAdminReject_NotifiesContributor(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-9", "Equity Bank")
	prov := &mockNotificationProvider{}
	svc := newAdminSvcWithNotif(subRepo, newMockTplRepo(), prov)

	reason := "Rules do not match sample email"
	if provErr := svc.AdminReject(context.Background(), "sub-9", "admin@raydar.io", reason); provErr != nil {
		t.Fatalf("unexpected error: %+v", provErr)
	}
	if prov.lastInserted == nil {
		t.Fatal("expected a notification dispatch, got none")
	}
	if prov.lastInserted.Category != domain.CategoryTemplateRejected {
		t.Errorf("category = %q, want %q", prov.lastInserted.Category, domain.CategoryTemplateRejected)
	}
	if prov.lastInserted.DedupKey != "submission_rejected_sub-9" {
		t.Errorf("dedup key = %q, want submission_rejected_sub-9", prov.lastInserted.DedupKey)
	}
	if prov.lastInserted.Data["route"] != domain.RouteMySubmissions {
		t.Errorf("route = %q, want %q", prov.lastInserted.Data["route"], domain.RouteMySubmissions)
	}
	if strings.Contains(prov.lastInserted.Body, reason) {
		t.Error("raw rejection reason must not appear in the push body")
	}
}

func TestAdminReject_RejectFails_NoDispatch(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.ForAdminResult = pendingSub("sub-9", "Equity Bank")
	subRepo.RejectErr = errors.New("boom")
	prov := &mockNotificationProvider{}
	svc := newAdminSvcWithNotif(subRepo, newMockTplRepo(), prov)

	if provErr := svc.AdminReject(context.Background(), "sub-9", "admin@raydar.io", "r"); provErr == nil {
		t.Fatal("expected error")
	}
	if prov.lastInserted != nil {
		t.Error("no dispatch expected when the reject fails")
	}
}

// --- Coverage ---

func seedTemplate(m *mockTplRepo, id, name, email string, rules domain.ParsingRules) {
	raw, err := json.Marshal(rules)
	if err != nil {
		panic(err)
	}
	m.store[id] = &domain.ParsingTemplate{
		ID: id, ProviderName: name, BankEmail: email,
		IsCurrent: true, ParsingRules: raw,
	}
}

func findBank(t *testing.T, banks []service.BankCoverage, name string) service.BankCoverage {
	t.Helper()
	for _, b := range banks {
		if b.BankName == name {
			return b
		}
	}
	t.Fatalf("bank %q not in coverage: %+v", name, banks)
	return service.BankCoverage{}
}

func takenMap(b service.BankCoverage) map[string]string {
	out := map[string]string{}
	for _, tt := range b.Taken {
		out[tt.Type] = tt.Status
	}
	return out
}

func TestCoverage_MergesLiveAndInReview(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.InReviewResult = []templatesubmission.InReviewBank{
		{BankName: "equity", BankEmail: ptr("alerts@equitybank.co.ke"), TransactionType: "credit"},
		{BankName: "New Bank", TransactionType: "debit"},
	}
	tplRepo := newMockTplRepo()
	seedTemplate(tplRepo, "t1", "Equity Bank", "alerts@equitybank.co.ke", simpleRules())
	svc := newAdminSvc(subRepo, tplRepo)

	banks, provErr := svc.Coverage(context.Background())
	if provErr != nil {
		t.Fatalf("unexpected error: %+v", provErr)
	}
	if len(banks) != 2 {
		t.Fatalf("expected 2 banks, got %d: %+v", len(banks), banks)
	}
	// Submission with a matching bank_email merges into the published bank
	// and keeps the canonical provider name.
	equity := takenMap(findBank(t, banks, "Equity Bank"))
	if equity["debit"] != service.CoverageStatusLive || equity["credit"] != service.CoverageStatusInReview {
		t.Errorf("equity taken = %v, want debit live + credit in_review", equity)
	}
	newBank := takenMap(findBank(t, banks, "New Bank"))
	if newBank["debit"] != service.CoverageStatusInReview {
		t.Errorf("new bank taken = %v, want debit in_review", newBank)
	}
}

func TestCoverage_LiveWinsOverInReview(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.InReviewResult = []templatesubmission.InReviewBank{
		{BankName: "Equity Bank", BankEmail: ptr("alerts@equitybank.co.ke"), TransactionType: "debit"},
	}
	tplRepo := newMockTplRepo()
	seedTemplate(tplRepo, "t1", "Equity Bank", "alerts@equitybank.co.ke", simpleRules())
	svc := newAdminSvc(subRepo, tplRepo)

	banks, provErr := svc.Coverage(context.Background())
	if provErr != nil {
		t.Fatalf("unexpected error: %+v", provErr)
	}
	equity := takenMap(findBank(t, banks, "Equity Bank"))
	if equity["debit"] != service.CoverageStatusLive {
		t.Errorf("debit = %q, want live to win over in_review", equity["debit"])
	}
}

func TestCoverage_CorruptRulesSkipTemplate(t *testing.T) {
	subRepo := tsubrepo.New()
	tplRepo := newMockTplRepo()
	seedTemplate(tplRepo, "ok", "Good Bank", "a@good", simpleRules())
	tplRepo.store["bad"] = &domain.ParsingTemplate{
		ID: "bad", ProviderName: "Bad Bank", BankEmail: "b@bad",
		IsCurrent: true, ParsingRules: json.RawMessage(`{invalid`),
	}
	svc := newAdminSvc(subRepo, tplRepo)

	banks, provErr := svc.Coverage(context.Background())
	if provErr != nil {
		t.Fatalf("unexpected error: %+v", provErr)
	}
	if len(banks) != 1 || banks[0].BankName != "Good Bank" {
		t.Errorf("expected only Good Bank, got %+v", banks)
	}
}

func TestCoverage_RepoError(t *testing.T) {
	subRepo := tsubrepo.New()
	subRepo.InReviewErr = errors.New("db down")
	svc := newAdminSvc(subRepo, newMockTplRepo())

	if _, provErr := svc.Coverage(context.Background()); provErr == nil {
		t.Fatal("expected error")
	}
}
