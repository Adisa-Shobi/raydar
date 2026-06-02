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
// userID="" means "leave app.current_user_id unset" — used by RunAsAdmin where
// no user is in scope. An unset GUC makes current_setting() return NULL, which
// lets `user_id = ...::uuid` evaluate to NULL/unknown so the admin OR clause
// short-circuits without trying to cast an empty string to uuid.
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

// RunAsAdmin opens an admin-scoped tx for cross-user maintenance work
// (cleanup goroutines, worker email→user lookups). app.is_admin='true'
// bypasses USING policies; WITH CHECK still enforces user_id on writes.
func RunAsAdmin(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context) error) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// userID is unused under admin context — set_config accepts empty.
	if err := SetContext(ctx, tx, "", true); err != nil {
		return err
	}
	if err := fn(database.WithTx(ctx, tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
