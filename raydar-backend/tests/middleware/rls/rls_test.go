//go:build integration

package rls_test

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/middleware/rls"
)

func dbURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set; skipping rls integration test")
	}
	return url
}

// inTx opens a tx, runs fn, always rolls back so the test is non-destructive.
func inTx(t *testing.T, pool *pgxpool.Pool, fn func(ctx context.Context, tx pgx.Tx)) {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	fn(ctx, tx)
}

func TestSetContext_UserScope(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	const userID = "00000000-0000-0000-0000-000000000001"
	inTx(t, pool, func(ctx context.Context, tx pgx.Tx) {
		if err := rls.SetContext(ctx, tx, userID, false); err != nil {
			t.Fatalf("SetContext: %v", err)
		}
		var gotUser, gotRole string
		var adminIsNull bool
		err := tx.QueryRow(ctx, `
			SELECT current_setting('app.current_user_id', true),
			       current_setting('app.is_admin', true) IS NULL,
			       current_user`).Scan(&gotUser, &adminIsNull, &gotRole)
		if err != nil {
			t.Fatalf("probe: %v", err)
		}
		if gotUser != userID {
			t.Errorf("current_user_id = %q, want %q", gotUser, userID)
		}
		if !adminIsNull {
			t.Errorf("is_admin should be NULL when admin=false")
		}
		if gotRole != rls.AppRole {
			t.Errorf("current_user = %q, want %q", gotRole, rls.AppRole)
		}
	})
}

func TestSetContext_AdminScope(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	const userID = "00000000-0000-0000-0000-000000000002"
	inTx(t, pool, func(ctx context.Context, tx pgx.Tx) {
		if err := rls.SetContext(ctx, tx, userID, true); err != nil {
			t.Fatalf("SetContext: %v", err)
		}
		var gotUser, gotAdmin string
		err := tx.QueryRow(ctx, `
			SELECT current_setting('app.current_user_id', true),
			       current_setting('app.is_admin', true)`).Scan(&gotUser, &gotAdmin)
		if err != nil {
			t.Fatalf("probe: %v", err)
		}
		if gotUser != userID {
			t.Errorf("current_user_id = %q, want %q", gotUser, userID)
		}
		if gotAdmin != "true" {
			t.Errorf("is_admin = %q, want %q", gotAdmin, "true")
		}
	})
}

// Cleanup goroutines call SetContext with userID="" — the GUC must stay unset
// (NULL) so the admin OR clause short-circuits the uuid cast. set_config with
// '' would make current_setting return '' instead, which errors on ::uuid.
func TestSetContext_NoUserIDLeavesGUCUnset(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	inTx(t, pool, func(ctx context.Context, tx pgx.Tx) {
		if err := rls.SetContext(ctx, tx, "", true); err != nil {
			t.Fatalf("SetContext: %v", err)
		}
		var isNull bool
		if err := tx.QueryRow(ctx,
			`SELECT current_setting('app.current_user_id', true) IS NULL`,
		).Scan(&isNull); err != nil {
			t.Fatalf("probe: %v", err)
		}
		if !isNull {
			t.Errorf("app.current_user_id should be NULL when userID is empty")
		}
	})
}
