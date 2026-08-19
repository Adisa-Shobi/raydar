package ingestion_test

import (
	"context"
	"strings"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/ingestion"
	"github.com/shobi/raydar-backend/tests/testhelpers/emailprov"
)

// discoverTemplateRepo lets a test seed which bank emails resolve to a known
// template, without teaching the shared mockTemplateRepo about email lookups.
type discoverTemplateRepo struct {
	*mockTemplateRepo
	byEmail map[string]*domain.ParsingTemplate
}

func (r *discoverTemplateRepo) FindByBankEmail(_ context.Context, email string) (*domain.ParsingTemplate, error) {
	if t, ok := r.byEmail[email]; ok {
		return t, nil
	}
	return nil, nil
}

func (r *discoverTemplateRepo) FindCurrentIDsByBankEmails(_ context.Context, emails []string) (map[string]string, error) {
	ids := make(map[string]string)
	for _, e := range emails {
		if t, ok := r.byEmail[e]; ok {
			ids[e] = t.ID
		}
	}
	return ids, nil
}

// TestDiscoverSenders_TalliesByFrequencyAndFlagsCovered guards the two
// things the onboarding checklist depends on: candidates ranked by how often
// an address emailed (not alphabetically, not first-seen), and a template
// match flagged so the client can offer a template-backed import.
func TestDiscoverSenders_TalliesByFrequencyAndFlagsCovered(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{
		providers: []oauthrepo.ConnectedEmail{{Provider: "google", Email: "user@test.com"}},
	}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	tplID := "tpl-uba-001"
	tplRepo := &discoverTemplateRepo{
		mockTemplateRepo: &mockTemplateRepo{},
		byEmail: map[string]*domain.ParsingTemplate{
			"uba.alert@ubagroup.com": {ID: tplID, BankEmail: "uba.alert@ubagroup.com"},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, discardLogger())

	metaByID := map[string]*domain.EmailMessage{
		"m1": {MessageID: "m1", From: `"UBA" <UBA.Alert@ubagroup.com>`},
		"m2": {MessageID: "m2", From: `"UBA" <UBA.Alert@ubagroup.com>`},
		"m3": {MessageID: "m3", From: `Jumia <order@jumia.com>`},
	}
	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "m1"}, {MessageID: "m2"}, {MessageID: "m3"}},
		GetMetadataFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return metaByID[id], nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, &mockSenderRepo{}, &mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, nil, discardLogger(),
	)

	var progressCalls int
	candidates, err := svc.DiscoverSenders(context.Background(), "user-1", 0, func(_ int, _ map[string]any) {
		progressCalls++
	})
	if err != nil {
		t.Fatalf("DiscoverSenders: %v", err)
	}
	if progressCalls != 3 {
		t.Fatalf("expected progress once per message (3), got %d", progressCalls)
	}
	if len(candidates) != 2 {
		t.Fatalf("expected 2 distinct senders, got %d: %+v", len(candidates), candidates)
	}

	top := candidates[0]
	if top.Email != "uba.alert@ubagroup.com" || top.Count != 2 {
		t.Fatalf("expected the more frequent sender ranked first, got %+v", top)
	}
	if top.TemplateID == nil || *top.TemplateID != tplID {
		t.Fatalf("expected the UBA candidate flagged covered by %s, got %+v", tplID, top.TemplateID)
	}

	second := candidates[1]
	if second.Email != "order@jumia.com" || second.Count != 1 {
		t.Fatalf("expected the less frequent sender ranked second, got %+v", second)
	}
	if second.TemplateID != nil {
		t.Fatalf("expected no template match for jumia, got %+v", second.TemplateID)
	}

	q := emailProv.CapturedQuery()
	if !strings.Contains(q, "-in:sent") || !strings.Contains(q, "-in:draft") {
		t.Fatalf("expected discovery query to exclude sent mail and drafts, got %q", q)
	}
}

// TestDiscoverSenders_NoConnectedAccounts guards the SkipRetry path: asynq
// must not keep retrying a discovery job for a user with no connected inbox.
func TestDiscoverSenders_NoConnectedAccounts(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{}
	oauthSvc := newOAuthSvc(t, oauthRepo)
	tplSvc := service.NewTemplateService(&mockTemplateRepo{}, discardLogger())

	emailReg := provider.NewRegistry[email.EmailProvider]()

	svc := ingestion.NewService(
		nil,
		emailReg, oauthSvc, oauthRepo, &mockSenderRepo{}, &mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, nil, discardLogger(),
	)

	candidates, err := svc.DiscoverSenders(context.Background(), "user-1", 0, nil)
	if err == nil {
		t.Fatal("expected an error when no accounts are connected")
	}
	if candidates != nil {
		t.Fatalf("expected no candidates on error, got %+v", candidates)
	}
}
