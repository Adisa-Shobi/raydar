//go:build integration

package ingestion_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/access"
	"github.com/shobi/raydar-backend/internal/core/crypto"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/provider/oauth"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/ingestion"
	"github.com/shobi/raydar-backend/tests/testhelpers/emailprov"
	"github.com/shobi/raydar-backend/tests/testhelpers/extractorprov"
)

// scanIntegrationPool connects to a real Postgres instance so this test can
// exercise the actual RLS transaction RunScan opens (rls.RunInTx), not a
// no-op stand-in. Skipped unless DATABASE_URL is set. Run via:
// DATABASE_URL=... go test -tags integration ./tests/worker/ingestion/...
func scanIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set; skipping integration test")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	// rls.Init is a package global; unset it after so it doesn't leak into
	// this binary's other (mock-pool) tests.
	rls.Init(pool, 5*time.Second)
	t.Cleanup(func() { rls.Init(nil, 0) })
	return pool
}

// seedScanUser inserts one user under its own RLS context (WITH CHECK
// requires id == app.current_user_id even for admin). Deletion cascades to
// user_oauth_connections.
func seedScanUser(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	id := uuid.New()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "SET LOCAL ROLE raydar_app"); err != nil {
		t.Fatalf("set role: %v", err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.current_user_id', $1, true)", id.String()); err != nil {
		t.Fatalf("set config: %v", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, email, auth_provider, auth_provider_id, email_verified)
		VALUES ($1, $2, 'password', $3, true)`,
		id, fmt.Sprintf("scan-int-%s@example.com", id), id.String())
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", id)
	})
	return id
}

// TestRunScan_OneAccountFailingTransientlyDoesNotRollBackAnother is an
// integration-level regression test (real Postgres, not the pool==nil stand-in
// every other ingestion test uses) for a bug where RunScan wraps the whole
// multi-account batch in one ambient RLS transaction (rls.RunInTx via
// runAsUserIfPool) and returns processWork's retryable error from inside that
// transaction's callback. Returning a non-nil error there aborts the
// transaction (rls.RunInTx's deferred Rollback fires instead of Commit),
// discarding every account's UpdateLastSyncTo write in the same batch — not
// just the failing account's, which is the only one that's actually supposed
// to be skipped.
func TestRunScan_OneAccountFailingTransientlyDoesNotRollBackAnother(t *testing.T) {
	pool := scanIntegrationPool(t)
	userID := seedScanUser(t, pool)

	enc, err := crypto.NewAESEncryptor(testKeyHex)
	if err != nil {
		t.Fatalf("encryptor: %v", err)
	}
	accessEnc, err := enc.Encrypt([]byte("access-token"))
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	future := time.Now().Add(time.Hour)

	realOauthRepo := oauthrepo.NewPgRepository(pool)
	googleEmail := "google-account@example.com"
	microsoftEmail := "microsoft-account@example.com"
	// Upsert is a bare repo method — production callers wrap it in an RLS tx
	// via the service layer; this test must do the same instead of calling
	// it on a bare ctx.
	err = rls.RunInTx(context.Background(), pool, userID.String(), func(ctx context.Context) error {
		if err := realOauthRepo.Upsert(ctx, userID.String(), "google", accessEnc, accessEnc, &future, &googleEmail); err != nil {
			return fmt.Errorf("seed google connection: %w", err)
		}
		return realOauthRepo.Upsert(ctx, userID.String(), "microsoft", accessEnc, accessEnc, &future, &microsoftEmail)
	})
	if err != nil {
		t.Fatalf("seed oauth connections: %v", err)
	}

	oauthReg := provider.NewRegistry[oauth.OAuthProvider]()
	_ = oauthReg.Register("google", &mockOAuthProvider{})
	_ = oauthReg.Register("microsoft", &mockOAuthProvider{})
	oauthSvc := service.NewOAuthService(oauthReg, realOauthRepo, enc, discardLogger())

	// Account A (google/gmail): a template match that parses successfully —
	// this account must succeed and its last_sync must advance.
	tplID := "tpl-mpesa-scan-int"
	tplRepo := &mockTemplateRepo{
		templates: map[string]*domain.ParsingTemplate{
			tplID: {ID: tplID, ParsingRules: mpesaParsingRules(t)},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, discardLogger())

	gmailFake := &emailprov.Fake{
		OAuthProviderValue: "google",
		Messages:           []domain.EmailMessage{{MessageID: "msg-good"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID: id, From: "mpesa@safaricom.co.ke",
				Subject: "receipt", Body: "Ksh500.00 sent to JANE DOE on 5/3/26",
				ReceivedAt: time.Now(),
			}, nil
		},
	}

	// Account B (microsoft/outlook): AI fallback that always fails with a
	// retryable ml-worker error — this account must NOT advance its own
	// last_sync, but must not roll back account A's either.
	outlookFake := &emailprov.Fake{
		OAuthProviderValue: "microsoft",
		Messages:           []domain.EmailMessage{{MessageID: "msg-poison"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID: id, From: "biller@example.com",
				Subject: "receipt", Body: "some receipt body 50",
				ReceivedAt: time.Now(),
			}, nil
		},
	}

	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", gmailFake)
	_ = emailReg.Register("outlook", outlookFake)

	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{
			{ID: "sc-google", EmailPattern: "mpesa@safaricom.co.ke", TemplateID: &tplID},
			{ID: "sc-microsoft", EmailPattern: "biller@example.com", TemplateID: nil},
		},
	}

	extProv := &extractorprov.Fake{
		ExtractStructuredFn: func(_ context.Context, _ string, _ map[string]interface{}, _ map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			return nil, domain.NewUnavailableError("mlworker", "extract_structured", fmt.Errorf("timeout"))
		},
	}
	txnParser := service.NewTransactionParser(extProv, nil, nil, discardLogger(), nil)
	gate := access.NewAccessGate(nil, "", nil, discardLogger())

	svc := ingestion.NewService(
		pool, // real pool: RunScan opens a real RLS transaction
		emailReg, oauthSvc, realOauthRepo, senderRepo, &mockTransactionRepo{},
		&fakeFailureRepo{}, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, nil, discardLogger(),
	).WithAI(gate, txnParser)

	_, err = svc.RunScan(context.Background(), userID.String(), 0, nil, nil)
	if err == nil {
		t.Fatalf("expected RunScan to surface the microsoft account's retryable failure")
	}

	var googleLastSync, microsoftLastSync *time.Time
	err = rls.RunInTx(context.Background(), pool, userID.String(), func(ctx context.Context) error {
		var err error
		googleLastSync, err = realOauthRepo.GetLastSync(ctx, userID.String(), "google")
		if err != nil {
			return fmt.Errorf("get google last sync: %w", err)
		}
		microsoftLastSync, err = realOauthRepo.GetLastSync(ctx, userID.String(), "microsoft")
		if err != nil {
			return fmt.Errorf("get microsoft last sync: %w", err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("%v", err)
	}
	if googleLastSync == nil {
		t.Fatalf("google account's last_sync was rolled back by the microsoft account's transient failure — " +
			"RunScan must not let one account's retryable error abort the whole batch's transaction")
	}
	if microsoftLastSync != nil {
		t.Fatalf("microsoft account's last_sync should not have advanced (it failed transiently)")
	}
}
