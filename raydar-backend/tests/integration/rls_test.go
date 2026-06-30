//go:build integration

// Package integration verifies that the RLS migration policies actually
// enforce row isolation at the database level. Skipped unless DATABASE_URL
// is set. Run via: go test -tags integration ./tests/integration/...
package integration_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const appRole = "raydar_app"

func dbURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set; skipping integration test")
	}
	return url
}

// seedUser inserts one user under its own RLS context (since policies'
// WITH CHECK requires id == app.current_user_id even for admin). Returns
// the generated UUID.
func seedUser(t *testing.T, pool *pgxpool.Pool, email string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	ctx := context.Background()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+appRole); err != nil {
		t.Fatalf("set role: %v", err)
	}
	if _, err := tx.Exec(ctx,
		"SELECT set_config('app.current_user_id', $1, true)", id.String(),
	); err != nil {
		t.Fatalf("set ctx: %v", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, email, auth_provider, auth_provider_id, email_verified)
		VALUES ($1, $2, 'password', $3, true)`, id, email, id.String())
	if err != nil {
		t.Fatalf("insert %s: %v", email, err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	return id
}

// setupTwoUsers seeds two test users and returns their IDs. Cleans up after.
// Emails are namespaced by test name so parallel/sequential runs don't clash.
func setupTwoUsers(t *testing.T, pool *pgxpool.Pool) (uuid.UUID, uuid.UUID) {
	t.Helper()
	prefix := uuid.New().String()[:8]
	idA := seedUser(t, pool, "rls-a-"+prefix+"@test.local")
	idB := seedUser(t, pool, "rls-b-"+prefix+"@test.local")
	t.Cleanup(func() {
		// Admin context can DELETE (USING permits, WITH CHECK doesn't apply to delete).
		ctx := context.Background()
		c, err := pool.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return
		}
		defer func() { _ = c.Rollback(ctx) }()
		_, _ = c.Exec(ctx, "SET LOCAL ROLE "+appRole)
		_, _ = c.Exec(ctx, "SELECT set_config('app.is_admin', 'true', true)")
		_, _ = c.Exec(ctx, "DELETE FROM users WHERE id IN ($1, $2)", idA, idB)
		_ = c.Commit(ctx)
	})
	return idA, idB
}

// countUsersAs runs the count under app.current_user_id = ownerID.
func countUsersAs(t *testing.T, pool *pgxpool.Pool, asUserID uuid.UUID) int {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+appRole); err != nil {
		t.Fatalf("set role: %v", err)
	}
	if _, err := tx.Exec(ctx,
		"SELECT set_config('app.current_user_id', $1, true)", asUserID.String(),
	); err != nil {
		t.Fatalf("set ctx: %v", err)
	}
	var n int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

// countUsersAsAdmin sets app.is_admin='true'. The policy ORs with a uuid
// cast of app.current_user_id, so we also set that to a placeholder (a real
// admin request always carries both GUCs — see openRLSContext in middleware).
func countUsersAsAdmin(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+appRole); err != nil {
		t.Fatalf("set role: %v", err)
	}
	if _, err := tx.Exec(ctx,
		"SELECT set_config('app.current_user_id', $1, true)", uuid.New().String(),
	); err != nil {
		t.Fatalf("set ctx: %v", err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.is_admin', 'true', true)"); err != nil {
		t.Fatalf("set admin: %v", err)
	}
	var n int
	if err := tx.QueryRow(ctx,
		"SELECT count(*) FROM users WHERE email LIKE 'rls-%@test.local'",
	).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func TestRLS_UserCanOnlySeeOwnRow(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	idA, idB := setupTwoUsers(t, pool)

	if n := countUsersAs(t, pool, idA); n != 1 {
		t.Fatalf("user A: count = %d, want 1", n)
	}
	if n := countUsersAs(t, pool, idB); n != 1 {
		t.Fatalf("user B: count = %d, want 1", n)
	}
}

func TestRLS_AdminSeesAllUsers(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	setupTwoUsers(t, pool)

	if n := countUsersAsAdmin(t, pool); n < 2 {
		t.Fatalf("admin: count = %d, want >= 2", n)
	}
}

// TestRLS_AdminLookupSurvivesConnectionReuse reproduces the 22P02 bug fixed by
// the NULLIF guard in migration 000010: a pooled connection that served a user
// tx resets app.current_user_id to '' at commit, and a later admin tx on the
// SAME connection then casts ''::uuid. With NULLIF it succeeds.
func TestRLS_AdminLookupSurvivesConnectionReuse(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	idA, _ := setupTwoUsers(t, pool)

	ctx := context.Background()
	// Pin ONE connection so the user tx and the later admin tx share it.
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	defer conn.Release()

	// 1) User-scoped tx: set + commit app.current_user_id, which "poisons" the
	//    placeholder GUC's reset value to '' on this connection.
	utx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatalf("user begin: %v", err)
	}
	if _, err := utx.Exec(ctx, "SET LOCAL ROLE "+appRole); err != nil {
		t.Fatalf("set role: %v", err)
	}
	if _, err := utx.Exec(ctx,
		"SELECT set_config('app.current_user_id', $1, true)", idA.String(),
	); err != nil {
		t.Fatalf("set ctx: %v", err)
	}
	if _, err := utx.Exec(ctx, "SELECT count(*) FROM user_oauth_connections"); err != nil {
		t.Fatalf("user select: %v", err)
	}
	if err := utx.Commit(ctx); err != nil {
		t.Fatalf("user commit: %v", err)
	}

	// 2) Admin-scoped tx on the SAME connection: ROLE + is_admin, no
	//    current_user_id. Must NOT throw 22P02.
	atx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatalf("admin begin: %v", err)
	}
	defer func() { _ = atx.Rollback(ctx) }()
	if _, err := atx.Exec(ctx, "SET LOCAL ROLE "+appRole); err != nil {
		t.Fatalf("set role: %v", err)
	}
	if _, err := atx.Exec(ctx, "SELECT set_config('app.is_admin', 'true', true)"); err != nil {
		t.Fatalf("set admin: %v", err)
	}
	var n int
	if err := atx.QueryRow(ctx, "SELECT count(*) FROM user_oauth_connections").Scan(&n); err != nil {
		t.Fatalf("admin lookup after connection reuse failed (the 22P02 bug): %v", err)
	}
}

func TestRLS_CrossUserUpdateAffectsZeroRows(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	idA, idB := setupTwoUsers(t, pool)

	ctx := context.Background()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+appRole); err != nil {
		t.Fatalf("set role: %v", err)
	}
	if _, err := tx.Exec(ctx,
		"SELECT set_config('app.current_user_id', $1, true)", idA.String(),
	); err != nil {
		t.Fatalf("set ctx: %v", err)
	}
	// As user A, try to update user B's row.
	tag, err := tx.Exec(ctx,
		"UPDATE users SET email = 'pwned' WHERE id = $1", idB,
	)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if tag.RowsAffected() != 0 {
		t.Fatalf("RLS allowed cross-user update; rows affected = %d", tag.RowsAffected())
	}
}
