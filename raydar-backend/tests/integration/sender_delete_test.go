//go:build integration

// Verifies that deleting a sender configuration with existing transactions
// succeeds and detaches (rather than blocks or cascades) those transactions,
// per the ON DELETE SET NULL FK on transactions.sender_configuration_id.
// Skipped unless DATABASE_URL is set. Run via:
//
//	go test -tags integration ./tests/integration/...
package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/repository/senderconfig"
	"github.com/shobi/raydar-backend/internal/repository/transaction"
)

func TestDeleteSenderConfigDetachesTransactions(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	idA, _ := setupTwoUsers(t, pool)
	userID := idA.String()

	senderRepo := senderconfig.NewPgRepository(pool)
	txnRepo := transaction.NewPgRepository(pool)

	senderID := seedSenderConfig(t, pool, userID)
	seedTxn(t, pool, userID, senderID, time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC), "10.00", "debit")

	var txnID string
	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		return database.From(ctx, pool).QueryRow(ctx,
			`SELECT id FROM transactions WHERE sender_configuration_id = $1`, senderID).Scan(&txnID)
	}); err != nil {
		t.Fatalf("find seeded transaction: %v", err)
	}

	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		return senderRepo.Delete(ctx, senderID)
	}); err != nil {
		t.Fatalf("Delete sender with existing transactions should succeed, got: %v", err)
	}

	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		res, e := txnRepo.FindByID(ctx, txnID)
		if e != nil {
			return e
		}
		if res.SenderConfigurationID != "" {
			t.Fatalf("SenderConfigurationID = %q, want empty after sender deletion", res.SenderConfigurationID)
		}
		if !res.Amount.Equal(decimal.RequireFromString("10.00")) {
			t.Fatalf("transaction amount = %s, want 10.00 (should survive sender deletion)", res.Amount)
		}
		return nil
	}); err != nil {
		t.Fatalf("FindByID after sender deletion: %v", err)
	}
}
