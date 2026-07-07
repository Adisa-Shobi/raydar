package ingestion_test

import (
	"context"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/ingestion"
	"github.com/shobi/raydar-backend/tests/testhelpers/emailprov"
)

// TestRunScan_ProgressReflectsCreatedNotAttempted guards against the
// "processed" progress metadata (and RunScan's returned count) drifting from
// "transactions actually created" to "messages merely attempted": one
// message here has no matching sender config (skipped, not created), the
// other parses successfully. Progress must still tick once per attempted
// message (for smooth percentage granularity), but the reported/returned
// count must reflect only the one actual creation.
func TestRunScan_ProgressReflectsCreatedNotAttempted(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{
		providers: []oauthrepo.ConnectedEmail{{Provider: "google", Email: "user@test.com"}},
	}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	tplID := "tpl-mpesa-001"
	tplRepo := &mockTemplateRepo{
		templates: map[string]*domain.ParsingTemplate{
			tplID: {ID: tplID, ParsingRules: mpesaParsingRules(t)},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, discardLogger())

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{
			{MessageID: "msg-nomatch"},
			{MessageID: "msg-good"},
		},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			if id == "msg-nomatch" {
				return &domain.EmailMessage{
					MessageID: id, From: "someone-else@example.com",
					Subject: "unrelated", Body: "hello",
					ReceivedAt: time.Now(),
				}, nil
			}
			return &domain.EmailMessage{
				MessageID: id, From: "mpesa@safaricom.co.ke",
				Subject: "receipt", Body: "Ksh500.00 sent to JANE DOE on 5/3/26",
				ReceivedAt: time.Now(),
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID: "sc-1", EmailPattern: "mpesa@safaricom.co.ke", TemplateID: &tplID,
		}},
	}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, &mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, nil, discardLogger(),
	)

	var progressCalls int
	var lastProcessed int
	progress := func(_ int, metadata map[string]any) {
		progressCalls++
		lastProcessed = metadata["processed"].(int)
	}

	total, err := svc.RunScan(context.Background(), "user-1", 0, progress)
	if err != nil {
		t.Fatalf("RunScan: %v", err)
	}
	if progressCalls != 2 {
		t.Fatalf("expected progress to fire once per attempted message (2), got %d", progressCalls)
	}
	if lastProcessed != 1 {
		t.Fatalf(`expected the final "processed" metadata to reflect transactions created (1), got %d`, lastProcessed)
	}
	if total != 1 {
		t.Fatalf("expected RunScan to return the created-transaction count (1), got %d", total)
	}
}
