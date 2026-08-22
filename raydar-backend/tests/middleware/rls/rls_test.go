//go:build integration

package rls_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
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
		err := tx.QueryRow(ctx, `
			SELECT current_setting('app.current_user_id', true),
			       current_user`).Scan(&gotUser, &gotRole)
		if err != nil {
			t.Fatalf("probe: %v", err)
		}
		if gotUser != userID {
			t.Errorf("current_user_id = %q, want %q", gotUser, userID)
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
		var gotUser, gotRole string
		err := tx.QueryRow(ctx, `
			SELECT current_setting('app.current_user_id', true),
			       current_user`).Scan(&gotUser, &gotRole)
		if err != nil {
			t.Fatalf("probe: %v", err)
		}
		if gotUser != userID {
			t.Errorf("current_user_id = %q, want %q", gotUser, userID)
		}
		if gotRole != rls.AdminRole {
			t.Errorf("current_user = %q, want %q", gotRole, rls.AdminRole)
		}
	})
}

// RunAsAdmin calls SetContext with userID="" — the GUC must stay unset (NULL), not ''.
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

// With a real pool and no rls.WithPrincipal on ctx, Do must error instead of
// running fn under nobody's identity.
func TestDo_MissingPrincipal(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	rls.Init(pool, 5*time.Second)
	t.Cleanup(func() { rls.Init(nil, 0) })

	called := false
	err = rls.Do(context.Background(), func(ctx context.Context) error {
		called = true
		return nil
	})
	if err == nil {
		t.Fatal("Do with no principal on ctx: want error, got nil")
	}
	if called {
		t.Error("Do with no principal on ctx: fn must not run")
	}
}

// When ctx already carries a tx, Do must run fn directly on it (no principal
// required) instead of opening a nested transaction.
func TestDo_Reentrant(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	rls.Init(pool, 5*time.Second)
	t.Cleanup(func() { rls.Init(nil, 0) })

	inTx(t, pool, func(ctx context.Context, tx pgx.Tx) {
		ctx = database.WithTx(ctx, tx)
		ran := false
		err := rls.Do(ctx, func(fnCtx context.Context) error {
			ran = true
			if !database.HasTx(fnCtx) {
				t.Error("Do (reentrant): fn's ctx lost the caller's tx")
			}
			return nil
		})
		if err != nil {
			t.Fatalf("Do (reentrant, no principal on ctx): want nil, got %v", err)
		}
		if !ran {
			t.Error("Do (reentrant): fn never ran")
		}
	})
}

// On a pool saturated past acquireTimeout, Do must return ErrAcquireTimeout.
func TestDo_AcquireTimeout(t *testing.T) {
	cfg, err := pgxpool.ParseConfig(dbURL(t))
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	rls.Init(pool, 200*time.Millisecond)
	t.Cleanup(func() { rls.Init(nil, 0) })

	// Hold the pool's only connection so Do's own acquire has nothing to get.
	held, err := pool.Acquire(context.Background())
	if err != nil {
		t.Fatalf("acquire holder conn: %v", err)
	}
	defer held.Release()

	ctx := rls.WithPrincipal(context.Background(), "00000000-0000-0000-0000-000000000003", false)
	err = rls.Do(ctx, func(context.Context) error { return nil })
	if !errors.Is(err, rls.ErrAcquireTimeout) {
		t.Fatalf("Do on saturated pool: got %v, want ErrAcquireTimeout", err)
	}
}

// A parent ctx cancelled before Do runs must not be reported as pool
// saturation, even though the derived acquire ctx also ends up Done.
func TestDo_CancelledParentCtxNotAcquireTimeout(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	rls.Init(pool, 5*time.Second)
	t.Cleanup(func() { rls.Init(nil, 0) })

	ctx, cancel := context.WithCancel(context.Background())
	ctx = rls.WithPrincipal(ctx, "00000000-0000-0000-0000-000000000004", false)
	cancel()

	err = rls.Do(ctx, func(context.Context) error { return nil })
	if err == nil {
		t.Fatal("Do with an already-cancelled parent ctx: want error, got nil")
	}
	if errors.Is(err, rls.ErrAcquireTimeout) {
		t.Fatal("Do with an already-cancelled parent ctx: got ErrAcquireTimeout, want the cancellation to propagate untouched")
	}
}

// CREATE TEMP TABLE is transactional DDL but session-scoped, so it's a
// commit/rollback probe with no app-table setup; MaxConns=1 pins Do's
// connection and the follow-up check to the same session.
func TestDo_CommitOnSuccess(t *testing.T) {
	cfg, err := pgxpool.ParseConfig(dbURL(t))
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	rls.Init(pool, 5*time.Second)
	t.Cleanup(func() { rls.Init(nil, 0) })

	ctx := rls.WithPrincipal(context.Background(), "00000000-0000-0000-0000-000000000005", false)
	err = rls.Do(ctx, func(ctx context.Context) error {
		_, err := database.From(ctx, pool).Exec(ctx, "CREATE TEMP TABLE rls_do_commit_probe (id int)")
		return err
	})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}

	var exists bool
	if err := pool.QueryRow(context.Background(),
		"SELECT EXISTS (SELECT 1 FROM pg_tables WHERE tablename = 'rls_do_commit_probe')",
	).Scan(&exists); err != nil {
		t.Fatalf("probe: %v", err)
	}
	if !exists {
		t.Error("Do returned nil but the tx's write was not committed")
	}
}

func TestDo_RollbackOnError(t *testing.T) {
	cfg, err := pgxpool.ParseConfig(dbURL(t))
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	rls.Init(pool, 5*time.Second)
	t.Cleanup(func() { rls.Init(nil, 0) })

	wantErr := errors.New("business rule failed")
	ctx := rls.WithPrincipal(context.Background(), "00000000-0000-0000-0000-000000000006", false)
	err = rls.Do(ctx, func(ctx context.Context) error {
		if _, err := database.From(ctx, pool).Exec(ctx, "CREATE TEMP TABLE rls_do_rollback_probe (id int)"); err != nil {
			return err
		}
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Do: got %v, want %v", err, wantErr)
	}

	var exists bool
	if err := pool.QueryRow(context.Background(),
		"SELECT EXISTS (SELECT 1 FROM pg_tables WHERE tablename = 'rls_do_rollback_probe')",
	).Scan(&exists); err != nil {
		t.Fatalf("probe: %v", err)
	}
	if exists {
		t.Error("Do returned an error but the tx's write was still committed")
	}
}

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	rls.Init(pool, 5*time.Second)
	t.Cleanup(func() { rls.Init(nil, 0) })
	return pool
}

// Do nested inside a different user's tx must not silently inherit that scope.
func TestDo_ScopeMismatchDifferentUser(t *testing.T) {
	newTestPool(t)
	userA := rls.WithPrincipal(context.Background(), "00000000-0000-0000-0000-000000000010", false)
	userB := "00000000-0000-0000-0000-000000000011"

	err := rls.Do(userA, func(ctx context.Context) error {
		return rls.Do(rls.WithPrincipal(ctx, userB, false), func(context.Context) error {
			t.Error("Do: fn ran under user B's scope inside user A's tx")
			return nil
		})
	})
	if !errors.Is(err, rls.ErrScopeMismatch) {
		t.Fatalf("Do (nested, different user): got %v, want ErrScopeMismatch", err)
	}
}

// Do nested inside an admin tx must not silently inherit admin scope (H8).
func TestDo_ScopeMismatchInsideAdmin(t *testing.T) {
	pool := newTestPool(t)

	err := rls.RunAsAdmin(context.Background(), pool, func(ctx context.Context) error {
		return rls.Do(rls.WithPrincipal(ctx, "00000000-0000-0000-0000-000000000012", false), func(context.Context) error {
			t.Error("Do: fn ran under admin's tx as a plain user")
			return nil
		})
	})
	if !errors.Is(err, rls.ErrScopeMismatch) {
		t.Fatalf("Do (nested inside admin): got %v, want ErrScopeMismatch", err)
	}
}

// RunAsAdmin nested inside a user tx must not stack a second connection (H2).
func TestRunAsAdmin_ScopeMismatchInsideUser(t *testing.T) {
	pool := newTestPool(t)
	ctx := rls.WithPrincipal(context.Background(), "00000000-0000-0000-0000-000000000013", false)

	err := rls.Do(ctx, func(ctx context.Context) error {
		return rls.RunAsAdmin(ctx, pool, func(context.Context) error {
			t.Error("RunAsAdmin: fn ran on top of a user-scoped tx")
			return nil
		})
	})
	if !errors.Is(err, rls.ErrScopeMismatch) {
		t.Fatalf("RunAsAdmin (nested inside user Do): got %v, want ErrScopeMismatch", err)
	}
}
