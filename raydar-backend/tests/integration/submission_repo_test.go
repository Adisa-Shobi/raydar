//go:build integration

// Verifies the templatesubmission pg repository's HasActiveAwaitingForward
// query (the gate for the worker's submission scan) against a real DB.
// Skipped unless DATABASE_URL is set. Run via:
//
//	go test -tags integration ./tests/integration/...
package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/repository/templatesubmission"
	"github.com/shobi/raydar-backend/internal/service"
)

func TestHasActiveAwaitingForward(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	idA, idB := setupTwoUsers(t, pool)
	repo := templatesubmission.NewPgRepository(pool)
	t.Cleanup(func() { cleanupSubmissions(pool, idA) })
	t.Cleanup(func() { cleanupSubmissions(pool, idB) })

	// No intent → false.
	if hasActive(t, pool, repo, idA.String()) {
		t.Fatal("user with no intent: HasActiveAwaitingForward = true, want false")
	}

	// Live awaiting_forward intent for idA → true.
	seedIntent(t, pool, repo, idA.String(), time.Now().Add(time.Hour))
	if !hasActive(t, pool, repo, idA.String()) {
		t.Fatal("user with live intent: HasActiveAwaitingForward = false, want true")
	}
	// idB has no intent of its own → false (RLS-scoped, no cross-user leak).
	if hasActive(t, pool, repo, idB.String()) {
		t.Fatal("other user: HasActiveAwaitingForward = true, want false")
	}

	// Expired token → false.
	seedIntent(t, pool, repo, idB.String(), time.Now().Add(-time.Hour))
	if hasActive(t, pool, repo, idB.String()) {
		t.Fatal("expired token: HasActiveAwaitingForward = true, want false")
	}
}

func seedIntent(t *testing.T, pool *pgxpool.Pool, repo templatesubmission.Repository, userID string, expiry time.Time) {
	t.Helper()
	token, err := service.GenerateSubmissionToken()
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		_, e := repo.CreateIntent(ctx, templatesubmission.CreateIntentParams{
			UserID: userID, BankName: "Bank-" + token, Country: "US",
			TransactionType: "debit",
			Token: token, TokenExpiresAt: expiry,
		})
		return e
	}); err != nil {
		t.Fatalf("create intent: %v", err)
	}
}

func hasActive(t *testing.T, pool *pgxpool.Pool, repo templatesubmission.Repository, userID string) bool {
	t.Helper()
	var out bool
	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		var e error
		out, e = repo.HasActiveAwaitingForward(ctx, userID)
		return e
	}); err != nil {
		t.Fatalf("HasActiveAwaitingForward: %v", err)
	}
	return out
}

func cleanupSubmissions(pool *pgxpool.Pool, userID uuid.UUID) {
	ctx := context.Background()
	c, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return
	}
	defer func() { _ = c.Rollback(ctx) }()
	_, _ = c.Exec(ctx, "SET LOCAL ROLE "+appRole)
	_, _ = c.Exec(ctx, "SELECT set_config('app.is_admin', 'true', true)")
	_, _ = c.Exec(ctx, "DELETE FROM template_submissions WHERE user_id = $1", userID)
	_ = c.Commit(ctx)
}
