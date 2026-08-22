// Package rls wires Postgres Row-Level Security context onto a transaction:
// SetContext runs SET LOCAL ROLE + set_config('app.current_user_id', ...).
// Cross-tenant access is a role (raydar_admin), not a GUC OR'd into every
// policy — see migration 000024.
//
// Do is the HTTP-handler path: the auth middleware stashes the caller's
// identity on ctx (WithPrincipal), and each service method opens its own
// short-lived tx via Do. RunAsUserIfPool / RunAsAdmin are for workers,
// webhooks, and other unauthenticated entry points, where identity is an
// explicit argument instead.
package rls

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
)

// AppRole is the unprivileged role RLS policies grant FOR ALL TO.
const AppRole = "raydar_app"

// AdminRole is assumed for cross-tenant work (worker claims, admin console).
const AdminRole = "raydar_admin"

// SetContext applies SET LOCAL ROLE + the GUC RLS policies read. The tx must
// already be open; SET LOCAL ties the settings to its lifetime.
func SetContext(ctx context.Context, tx pgx.Tx, userID string, admin bool) error {
	role := AppRole
	if admin {
		role = AdminRole
	}
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+role); err != nil {
		return err
	}
	if userID != "" {
		// Left unset for RunAsAdmin's userID="" — raydar_admin's own
		// policies tolerate a NULL here; raydar_app's never call this path.
		if _, err := tx.Exec(ctx,
			"SELECT set_config('app.current_user_id', $1, true)", userID,
		); err != nil {
			return err
		}
	}
	return nil
}

// RunInTx opens a user-scoped tx, runs fn, commits. Used by workers whose
// units of work are self-contained (no HTTP handler waiting downstream).
func RunInTx(ctx context.Context, pool *pgxpool.Pool, userID string, fn func(ctx context.Context) error) error {
	return runInScopedTx(ctx, pool, userID, false, fn)
}

// RunEachInTx runs fn once per item, each in its own fresh tx, so one item's
// failure (reported via onErr, may be nil) can't abort or roll back another's.
// Items run sequentially on the calling goroutine, so fn/onErr need no
// synchronization over shared state.
//
// Caller must ensure ctx carries no ambient tx: unlike Do/RunAsUserIfPool it
// only checks pool == nil, so under an ambient tx it opens a second
// connection per item on top of the one already held.
func RunEachInTx[T any](ctx context.Context, pool *pgxpool.Pool, userID string, items []T, fn func(ctx context.Context, item T) error, onErr func(item T, err error)) {
	if onErr == nil {
		onErr = func(T, error) {}
	}
	for _, item := range items {
		var err error
		if pool == nil {
			err = fn(ctx, item)
		} else {
			err = RunInTx(ctx, pool, userID, func(ctx context.Context) error {
				return fn(ctx, item)
			})
		}
		if err != nil {
			onErr(item, err)
		}
	}
}

// RunAsAdmin opens an admin-scoped tx (SET LOCAL ROLE raydar_admin — see
// migration 000024) for cross-user work: cleanup goroutines, worker
// email→user lookups.
func RunAsAdmin(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context) error) error {
	return joinOrOpen(ctx, pool, "", true, fn)
}

// RunAsUserIfPool runs fn in a user-scoped RLS tx when pool is non-nil and ctx
// doesn't already carry one for this same user.
func RunAsUserIfPool(ctx context.Context, pool *pgxpool.Pool, userID string, fn func(context.Context) error) error {
	return joinOrOpen(ctx, pool, userID, false, fn)
}

// ErrScopeMismatch means ctx's ambient tx was opened for a different user/role.
var ErrScopeMismatch = errors.New("rls: ambient tx was opened for a different scope")

// joinOrOpen joins ctx's ambient tx if its scope matches, opens a fresh one
// if there's none, else errors instead of silently mis-scoping fn.
func joinOrOpen(ctx context.Context, pool *pgxpool.Pool, userID string, admin bool, fn func(context.Context) error) error {
	if pool == nil {
		return fn(ctx)
	}
	if database.HasTx(ctx) {
		if scopeConflicts(ctx, userID, admin) {
			return ErrScopeMismatch
		}
		return fn(ctx)
	}
	return runInScopedTx(ctx, pool, userID, admin, fn)
}

// principalKey stashes the caller's identity (WithPrincipal) for Do to read
// back at the data-access boundary, instead of the middleware holding a
// request-long transaction open.
type principalKey struct{}

// Principal is the caller identity carried on ctx between the auth
// middleware and the service methods that call Do.
type Principal struct {
	UserID string
	Admin  bool
}

func WithPrincipal(ctx context.Context, userID string, admin bool) context.Context {
	return context.WithValue(ctx, principalKey{}, Principal{UserID: userID, Admin: admin})
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// pool and acquireTimeout back Do; set once at startup via Init. pool stays
// nil in unit tests, where Do falls back to running fn directly on ctx.
var (
	pool           *pgxpool.Pool
	acquireTimeout = 5 * time.Second
)

// Init wires the pool and acquire timeout Do needs. Call once before serving
// traffic.
func Init(p *pgxpool.Pool, timeout time.Duration) {
	pool = p
	if timeout > 0 {
		acquireTimeout = timeout
	}
}

// ErrAcquireTimeout is returned by Do when it can't get a pool connection
// within acquireTimeout — the pool is saturated. Callers map this to 503
// rather than 500 so load sheds instead of piling up retries.
var ErrAcquireTimeout = errors.New("rls: timed out acquiring database connection")

// ErrNoPrincipal is returned by Do when ctx carries no identity stashed by
// WithPrincipal — an unauthenticated call reached a Do-wrapped service
// method. Callers map this to 500 like any other rls sentinel.
var ErrNoPrincipal = errors.New("rls.Do: no principal on context")

// Do runs fn inside a user-scoped RLS transaction for the caller identity
// WithPrincipal stashed on ctx. This is the data-access-boundary wrapper HTTP
// handlers used to get for free from a request-long middleware transaction —
// service methods now call it around the cluster of repo calls that need to
// be atomic, leaving any outbound network call (email, ML worker, OAuth
// provider) outside it.
//
// Reentrant: joins ctx's ambient tx when its scope matches this principal;
// errors with ErrScopeMismatch when it doesn't (e.g. nested inside RunAsAdmin).
func Do(ctx context.Context, fn func(context.Context) error) error {
	// ponytail: fails open (no RLS) if Init was never called; a drift test
	// covers the one caller that matters (cmd/*/main.go), not this fallback.
	if pool == nil {
		return fn(ctx)
	}
	if database.HasTx(ctx) {
		if p, ok := PrincipalFromContext(ctx); ok && scopeConflicts(ctx, p.UserID, p.Admin) {
			return ErrScopeMismatch
		}
		return fn(ctx)
	}
	p, ok := PrincipalFromContext(ctx)
	if !ok {
		return ErrNoPrincipal
	}
	return runInScopedTx(ctx, pool, p.UserID, p.Admin, fn)
}

// runInScopedTx is the shared body behind Do, RunInTx, and RunAsAdmin: acquire
// a connection, open a tx, apply SetContext, run fn, commit. Runs fn directly
// on ctx when pool is nil (unit tests).
func runInScopedTx(ctx context.Context, pool *pgxpool.Pool, userID string, admin bool, fn func(context.Context) error) error {
	if pool == nil {
		return fn(ctx)
	}
	// Acquire and BeginTx use separate contexts: a deadline-bound ctx passed
	// to BeginTx risks pgx opening a fresh pooled connection and stranding it
	// once the deadline fires (https://github.com/jackc/pgx/issues/1021).
	acquireCtx, cancel := context.WithTimeout(ctx, acquireTimeout)
	conn, err := pool.Acquire(acquireCtx)
	cancel()
	if err != nil {
		// Only report load-shedding when ctx itself is still live — otherwise
		// this is the caller's own cancellation, not pool saturation.
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return ErrAcquireTimeout
		}
		return err
	}
	defer conn.Release()

	tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	// On a cancelled ctx, Rollback(ctx) would never put ROLLBACK on the wire
	// (pgx just destroys the connection) — roll back on a ctx that outlives
	// the cancellation instead, or cancellation bursts become connection churn.
	rbCtx, rbCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer rbCancel()
	defer func() { _ = tx.Rollback(rbCtx) }()

	if err := SetContext(ctx, tx, userID, admin); err != nil {
		return err
	}
	txCtx := context.WithValue(database.WithTx(ctx, tx), scopeKey{}, txScope{userID: userID, admin: admin})
	if err := fn(txCtx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// scopeKey/txScope record which identity a tx was opened for.
type scopeKey struct{}

type txScope struct {
	userID string
	admin  bool
}

func scopeConflicts(ctx context.Context, userID string, admin bool) bool {
	got, ok := ctx.Value(scopeKey{}).(txScope)
	if !ok {
		return false
	}
	return got.userID != userID || got.admin != admin
}
