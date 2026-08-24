//go:build integration

// Verifies the transaction pg repository's BaselineSpendByDay and
// CurrentMonthSpendByDay queries (the pace baseline the Budget tab's "spending
// faster than usual" signal is built on) against a real DB. Skipped unless
// DATABASE_URL is set. Run via:
//
//	go test -tags integration ./tests/integration/...
package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/repository/transaction"
)

// TODO: Add an integration test case verifying that `List()` correctly applies
// base-currency rate conversions (via the `rates` map) to amount filters when
// querying rows with mixed `original_currency` values.

func TestSpendByDayOfMonth(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	idA, idB := setupTwoUsers(t, pool)
	repo := transaction.NewPgRepository(pool)

	loc, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}
	asOf := time.Date(2026, 7, 15, 10, 0, 0, 0, loc)
	senderA := seedSenderConfig(t, pool, idA.String())

	// Zero transactions → both empty, no error.
	if base := baselineAs(t, pool, repo, idA.String(), 3, asOf); len(base) != 0 {
		t.Fatalf("baseline (zero txns) = %+v, want empty", base)
	}
	if cur := currentMonthAs(t, pool, repo, idA.String(), asOf); len(cur) != 0 {
		t.Fatalf("current month (zero txns) = %+v, want empty", cur)
	}

	// <2 months of history: one prior month only.
	seedTxn(t, pool, idA.String(), senderA, time.Date(2026, 6, 5, 12, 0, 0, 0, loc), "100.00", "debit")
	base := baselineAs(t, pool, repo, idA.String(), 3, asOf)
	if len(base) != 1 || base[0].Day != 5 || !base[0].Total.Equal(decimal.RequireFromString("100.00")) {
		t.Fatalf("baseline (<2 months) = %+v, want [{Day:5 NGN 100.00}]", base)
	}

	// 3+ months of history, plus a reversal reducing a day's total.
	seedTxn(t, pool, idA.String(), senderA, time.Date(2026, 5, 5, 12, 0, 0, 0, loc), "50.00", "debit")
	seedTxn(t, pool, idA.String(), senderA, time.Date(2026, 4, 5, 12, 0, 0, 0, loc), "50.00", "debit")
	seedTxn(t, pool, idA.String(), senderA, time.Date(2026, 6, 5, 12, 0, 0, 0, loc), "30.00", "reversal")

	base = baselineAs(t, pool, repo, idA.String(), 3, asOf)
	// day 5, trailing Apr-Jun: 100 (Jun debit) - 30 (Jun reversal) + 50 (May) + 50 (Apr) = 170.
	if len(base) != 1 || base[0].Day != 5 || !base[0].Total.Equal(decimal.RequireFromString("170.00")) {
		t.Fatalf("baseline (3 months) = %+v, want [{Day:5 NGN 170.00}]", base)
	}

	// Current month: only the in-progress July transaction counts.
	seedTxn(t, pool, idA.String(), senderA, asOf, "20.00", "debit")
	cur := currentMonthAs(t, pool, repo, idA.String(), asOf)
	if len(cur) != 1 || cur[0].Day != 15 || !cur[0].Total.Equal(decimal.RequireFromString("20.00")) {
		t.Fatalf("current month = %+v, want [{Day:15 NGN 20.00}]", cur)
	}

	// idB has no transactions of its own → RLS-scoped, no cross-user leak.
	if base := baselineAs(t, pool, repo, idB.String(), 3, asOf); len(base) != 0 {
		t.Fatalf("baseline (other user) = %+v, want empty (leaked idA's transactions)", base)
	}
}

func baselineAs(t *testing.T, pool *pgxpool.Pool, repo transaction.Repository, userID string, months int, asOf time.Time) []domain.DayCurrencySum {
	t.Helper()
	var out []domain.DayCurrencySum
	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		var e error
		out, e = repo.BaselineSpendByDay(ctx, userID, months, asOf)
		return e
	}); err != nil {
		t.Fatalf("BaselineSpendByDay: %v", err)
	}
	return out
}

func currentMonthAs(t *testing.T, pool *pgxpool.Pool, repo transaction.Repository, userID string, asOf time.Time) []domain.DayCurrencySum {
	t.Helper()
	var out []domain.DayCurrencySum
	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		var e error
		out, e = repo.CurrentMonthSpendByDay(ctx, userID, asOf)
		return e
	}); err != nil {
		t.Fatalf("CurrentMonthSpendByDay: %v", err)
	}
	return out
}

// seedSenderConfig inserts a minimal sender_configuration row for userID and
// returns its id, needed to satisfy transactions' NOT NULL FK.
func seedSenderConfig(t *testing.T, pool *pgxpool.Pool, userID string) string {
	t.Helper()
	var id string
	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		return database.From(ctx, pool).QueryRow(ctx, `
			INSERT INTO sender_configurations (user_id, provider_name, email_provider, email_pattern)
			VALUES ($1, 'Test Bank', 'gmail', 'alerts@testbank.example')
			RETURNING id`, userID).Scan(&id)
	}); err != nil {
		t.Fatalf("seed sender config: %v", err)
	}
	return id
}

// seedTxn inserts a NGN transaction for userID on the given date.
func seedTxn(t *testing.T, pool *pgxpool.Pool, userID, senderConfigID string, date time.Time, amount, txnType string) {
	t.Helper()
	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		_, err := database.From(ctx, pool).Exec(ctx, `
			INSERT INTO transactions (
				user_id, sender_configuration_id, email_message_id,
				amount, original_currency, transaction_date,
				confidence_score, parsing_method, transaction_type
			) VALUES ($1, $2, $3, $4, 'NGN', $5, 1.0, 'template', $6)`,
			userID, senderConfigID, uuid.New().String(), decimal.RequireFromString(amount), date, txnType)
		return err
	}); err != nil {
		t.Fatalf("seed transaction: %v", err)
	}
}
