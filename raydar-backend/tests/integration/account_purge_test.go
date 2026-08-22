//go:build integration

package integration_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
)

// TestAccountPurge_HardDeleteAndCascade proves AccountService.PurgeExpired's
// delete path (RunAsAdmin + DELETE FROM users) actually succeeds under
// raydar_api, and that the FK cascade to refresh_tokens fires.
func TestAccountPurge_HardDeleteAndCascade(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	id := seedUser(t, pool, "purge-"+uuid.New().String()[:8]+"@test.local")

	ctx := context.Background()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+appRole); err != nil {
		t.Fatalf("set role: %v", err)
	}
	if _, err := tx.Exec(ctx,
		"SELECT set_config('app.current_user_id', $1, true)", id.String(),
	); err != nil {
		t.Fatalf("set ctx: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, family_id, token_hash, expires_at)
		VALUES ($1, gen_random_uuid(), 'x', now() + interval '1 day')`, id,
	); err != nil {
		t.Fatalf("insert refresh_token: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}

	err = rls.RunAsAdmin(ctx, pool, func(ctx context.Context) error {
		_, err := database.From(ctx, pool).Exec(ctx, "DELETE FROM users WHERE id = $1", id)
		return err
	})
	if err != nil {
		t.Fatalf("purge delete: %v (permission denied means raydar_api still lacks the raydar_admin grant)", err)
	}

	adminTx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin admin: %v", err)
	}
	defer func() { _ = adminTx.Rollback(ctx) }()
	if _, err := adminTx.Exec(ctx, "SET LOCAL ROLE "+adminRole); err != nil {
		t.Fatalf("set role: %v", err)
	}
	var userCount int
	if err := adminTx.QueryRow(ctx, "SELECT count(*) FROM users WHERE id = $1", id).Scan(&userCount); err != nil {
		t.Fatalf("count users: %v", err)
	}

	// refresh_tokens isn't RLS-forced (000010) and raydar_admin holds no grant
	// on it (000024 only covers RLS-forced tables) — check via raydar_app.
	appTx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin app: %v", err)
	}
	defer func() { _ = appTx.Rollback(ctx) }()
	if _, err := appTx.Exec(ctx, "SET LOCAL ROLE "+appRole); err != nil {
		t.Fatalf("set role: %v", err)
	}
	var tokenCount int
	if err := appTx.QueryRow(ctx, "SELECT count(*) FROM refresh_tokens WHERE user_id = $1", id).Scan(&tokenCount); err != nil {
		t.Fatalf("count refresh_tokens: %v", err)
	}
	if userCount != 0 {
		t.Errorf("user row still present after purge")
	}
	if tokenCount != 0 {
		t.Errorf("refresh_tokens row survived purge; FK cascade did not fire")
	}
}
