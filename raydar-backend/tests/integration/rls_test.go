//go:build integration

// Package integration verifies that the RLS migration policies actually
// enforce row isolation at the database level. Skipped unless DATABASE_URL
// is set. Run via: go test -tags integration ./tests/integration/...
//
// DATABASE_URL must point at raydar_api, not the owner role — the owner is
// BYPASSRLS and makes every RLS assertion here vacuously pass. Local dev:
// after migrating up, run scripts/dev-db-role.sh once to give raydar_api a
// working password, then point DATABASE_URL at
// postgres://raydar_api:raydar_api_local_only@localhost:5432/raydar?sslmode=disable.
package integration_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	appRole   = "raydar_app"
	adminRole = "raydar_admin"
)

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
		// raydar_admin's unconditional-read/delete policy (USING true) permits
		// this; its owner-mirrored WITH CHECK doesn't apply to DELETE.
		ctx := context.Background()
		c, err := pool.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return
		}
		defer func() { _ = c.Rollback(ctx) }()
		_, _ = c.Exec(ctx, "SET LOCAL ROLE "+adminRole)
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

// countUsersAsAdmin runs as raydar_admin with no current_user_id set — the
// pure cross-tenant-worker shape (RunAsAdmin never sets a user id). Its
// unconditional SELECT policy (USING true) must see every user regardless.
func countUsersAsAdmin(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+adminRole); err != nil {
		t.Fatalf("set role: %v", err)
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

// TestRLS_AdminLookupSurvivesConnectionReuse checks the migration 000024
// fix for the same connection-reuse hazard the old NULLIF guard (000010)
// worked around: a pooled connection that served a user tx resets
// app.current_user_id to '' at commit. Because raydar_admin's cross-tenant
// policy is an unconditional USING (true) rather than an OR'd equality
// check against that GUC, a later admin tx on the SAME connection never
// evaluates the stale '' at all and can't hit the 22P02 cast error.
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

	// 2) Admin-scoped tx on the SAME connection: raydar_admin, no
	//    current_user_id. Must NOT throw 22P02.
	atx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatalf("admin begin: %v", err)
	}
	defer func() { _ = atx.Rollback(ctx) }()
	if _, err := atx.Exec(ctx, "SET LOCAL ROLE "+adminRole); err != nil {
		t.Fatalf("set role: %v", err)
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

// TestRLS_AdminCanUpdateAnotherUsersTemplateSubmission covers R4: before the
// tsub_admin_update policy, tsub_admin_owner was the only admin policy
// touching UPDATE and it required user_id == app.current_user_id, so
// AdminApprove/AdminReject failed against every submission not owned by the
// admin itself. raydar_admin here has no current_user_id set at all — the
// exact shape AdminApprove/AdminReject run under (see auth/middleware.go's
// setPrincipal(c, user.ID, true) on admin routes, where user.ID is the
// admin's own id, never threaded into app.current_user_id for this call).
func TestRLS_AdminCanUpdateAnotherUsersTemplateSubmission(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	idA, _ := setupTwoUsers(t, pool)

	// Seed a submission owned by user A, as user A.
	subID := uuid.New()
	seedCtx := context.Background()
	seedTx, err := pool.BeginTx(seedCtx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin seed: %v", err)
	}
	if _, err := seedTx.Exec(seedCtx, "SET LOCAL ROLE "+appRole); err != nil {
		t.Fatalf("set role: %v", err)
	}
	if _, err := seedTx.Exec(seedCtx,
		"SELECT set_config('app.current_user_id', $1, true)", idA.String(),
	); err != nil {
		t.Fatalf("set ctx: %v", err)
	}
	if _, err := seedTx.Exec(seedCtx, `
		INSERT INTO template_submissions
			(id, user_id, bank_name, country, status, submission_token, token_expires_at)
		VALUES ($1, $2, 'Test Bank', 'US', 'pending', $3, now() + interval '1 day')`,
		subID, idA, subID.String(),
	); err != nil {
		t.Fatalf("insert submission: %v", err)
	}
	if err := seedTx.Commit(seedCtx); err != nil {
		t.Fatalf("commit seed: %v", err)
	}

	// As raydar_admin, with no current_user_id set (AdminApprove/AdminReject's
	// actual shape), update user A's submission — this is the update
	// AdminApprove/AdminReject perform.
	ctx := context.Background()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+adminRole); err != nil {
		t.Fatalf("set role: %v", err)
	}
	tag, err := tx.Exec(ctx,
		"UPDATE template_submissions SET status = 'approved' WHERE id = $1", subID,
	)
	if err != nil {
		t.Fatalf("admin update: %v", err)
	}
	if tag.RowsAffected() != 1 {
		t.Fatalf("admin update of another user's submission affected %d rows, want 1", tag.RowsAffected())
	}
}
