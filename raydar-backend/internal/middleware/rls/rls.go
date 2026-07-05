// Package rls is the single source of truth for wiring Postgres Row-Level
// Security context onto a transaction.
//
// SetContext runs SET LOCAL ROLE raydar_app and set_config('app.current_user_id', ...)
// (and optionally 'app.is_admin') on the given tx. SET LOCAL is transaction-
// scoped so the underlying connection returns to the pool clean. Callers own
// the tx lifecycle.
//
// RunInTx / RunAsAdmin are convenience wrappers for background work (workers,
// cleanup goroutines) that need a self-contained tx around a function. The
// HTTP path uses SetContext directly via the auth middleware so the tx can
// span downstream handler logic.
package rls

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
)

// AppRole is the unprivileged Postgres role queries run under once per-request
// SET LOCAL ROLE is applied. RLS policies grant FOR ALL TO this role.
const AppRole = "raydar_app"

// SetContext applies SET LOCAL ROLE + the GUCs RLS policies read. The tx must
// already be open; SET LOCAL ties the settings to its lifetime.
//
// userID="" leaves app.current_user_id unset (RunAsAdmin). A pooled connection
// can reset that GUC to '' (not NULL) at tx end, so policies cast via
// NULLIF(current_setting(...), '')::uuid to avoid a 22P02 on ''::uuid. See migration 000010.
func SetContext(ctx context.Context, tx pgx.Tx, userID string, admin bool) error {
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+AppRole); err != nil {
		return err
	}
	if userID != "" {
		if _, err := tx.Exec(ctx,
			"SELECT set_config('app.current_user_id', $1, true)", userID,
		); err != nil {
			return err
		}
	}
	if admin {
		if _, err := tx.Exec(ctx,
			"SELECT set_config('app.is_admin', 'true', true)",
		); err != nil {
			return err
		}
	}
	return nil
}

// RunInTx opens a user-scoped tx, runs fn, commits. Used by workers whose
// units of work are self-contained (no HTTP handler waiting downstream).
func RunInTx(ctx context.Context, pool *pgxpool.Pool, userID string, fn func(ctx context.Context) error) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := SetContext(ctx, tx, userID, false); err != nil {
		return err
	}
	if err := fn(database.WithTx(ctx, tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RunEachInTx runs fn once per item, each inside its own fresh user-scoped RLS
// transaction, instead of one transaction for the whole batch. A failure in
// one item's transaction is reported via onErr; it cannot abort or roll back
// any other item's transaction, unlike wrapping the whole batch in a single
// RunInTx call, where one bad item poisons every item after it and the final
// Commit silently discards every item committed before it. When pool is nil
// (tests), fn runs directly on ctx with no transaction.
//
// Items are processed sequentially on the calling goroutine, never
// concurrently, so fn and onErr may freely close over and mutate shared
// state (running counters, caches) without synchronization. onErr may be nil.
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

// RunAsAdmin opens an admin-scoped tx for cross-user maintenance work
// (cleanup goroutines, worker email→user lookups). app.is_admin='true'
// bypasses USING policies; WITH CHECK still enforces user_id on writes.
func RunAsAdmin(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context) error) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Admin context: app.current_user_id left unset (see SetContext).
	if err := SetContext(ctx, tx, "", true); err != nil {
		return err
	}
	if err := fn(database.WithTx(ctx, tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RunAsUserIfPool runs fn in a user-scoped RLS tx when pool is non-nil and ctx
// doesn't already carry one. When pool is nil (tests) or ctx already holds a tx
// (an HTTP handler opened one), fn runs directly on the inherited context and
// the existing GUCs are trusted. Background goroutines whose parent tx has
// already committed pass a non-nil pool to reopen a fresh user-scoped tx.
func RunAsUserIfPool(ctx context.Context, pool *pgxpool.Pool, userID string, fn func(context.Context) error) error {
	if pool == nil || database.HasTx(ctx) {
		return fn(ctx)
	}
	return RunInTx(ctx, pool, userID, fn)
}

// RunAsAdminIfPool runs fn in an admin-scoped RLS tx when pool is non-nil and
// ctx doesn't already carry one; otherwise runs fn directly on ctx.
func RunAsAdminIfPool(ctx context.Context, pool *pgxpool.Pool, fn func(context.Context) error) error {
	if pool == nil || database.HasTx(ctx) {
		return fn(ctx)
	}
	return RunAsAdmin(ctx, pool, fn)
}
