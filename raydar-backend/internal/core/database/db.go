package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Querier is the intersection of *pgxpool.Pool and pgx.Tx — the methods every
// repository uses. Repos call database.From(ctx, r.db).QueryRow(...) so they
// pick up a request-scoped transaction (set by the RLS middleware) when one
// is present, and fall back to the pool otherwise.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	// Begin: when called on a pool, opens a new transaction; when called on
	// a tx (RLS middleware), creates a savepoint that inherits the outer
	// session's SET LOCAL context.
	Begin(ctx context.Context) (pgx.Tx, error)
}

type txKey struct{}

// WithTx returns a context carrying tx for repositories to pick up via From().
func WithTx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// From returns the tx attached to ctx, or fallback if none is present. The
// fallback is typically the *pgxpool.Pool stored on the repository.
func From(ctx context.Context, fallback Querier) Querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return fallback
}

// HasTx reports whether ctx already carries a tx (e.g. mounted by middleware).
// Workers use this to avoid opening a nested transaction over an existing one.
func HasTx(ctx context.Context) bool {
	_, ok := ctx.Value(txKey{}).(pgx.Tx)
	return ok
}

// WithoutTx returns ctx with any tx stripped. Use when forking work to a
// goroutine that outlives the request — the parent's tx will commit before
// the goroutine finishes its queries.
func WithoutTx(ctx context.Context) context.Context {
	return context.WithValue(ctx, txKey{}, nil)
}
