//go:build integration

// Verifies SenderService.Create is idempotent when concurrent requests for
// the same user+email race the unique constraint: every racer must end up
// with the same row, and exactly one row must exist. Skipped unless
// DATABASE_URL is set. Run via: go test -tags integration ./tests/integration/...
package integration_test

import (
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/repository/senderconfig"
	"github.com/shobi/raydar-backend/internal/service"
)

func TestSenderCreateIdempotentUnderDuplicateKeyRace(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	// rls.Do needs the package pool wired up (rather than the RunInTx-wraps-
	// the-call trick the cap test uses) so each racer's Create opens its own
	// real transaction — that's the only way to exercise the abort-and-retry
	// path this test is checking.
	rls.Init(pool, 5*time.Second)

	idA, _ := setupTwoUsers(t, pool)
	userID := idA.String()
	ctx := rls.WithPrincipal(context.Background(), userID, false)

	repo := senderconfig.NewPgRepository(pool)
	svc := service.NewSenderService(repo, slog.Default(), 100)

	const racers = 10
	const email = "dup-race@testbank.example"

	var wg sync.WaitGroup
	ids := make([]string, racers)
	errs := make([]error, racers)
	start := make(chan struct{})
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			sc, provErr := svc.Create(ctx, userID, "Test Bank", "gmail", email)
			if provErr != nil {
				errs[i] = provErr
				return
			}
			ids[i] = sc.ID
		}(i)
	}
	close(start)
	wg.Wait()

	var wantID string
	for i, id := range ids {
		if errs[i] != nil {
			t.Fatalf("racer %d: unexpected error: %v", i, errs[i])
		}
		if wantID == "" {
			wantID = id
		} else if id != wantID {
			t.Fatalf("racer %d returned id %s, want %s (every racer must converge on the same row)", i, id, wantID)
		}
	}

	var count int
	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		return database.From(ctx, pool).QueryRow(ctx,
			`SELECT count(*) FROM sender_configurations WHERE user_id = $1 AND email_pattern = $2`,
			userID, email,
		).Scan(&count)
	}); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if count != 1 {
		t.Fatalf("rows for (user, email) = %d, want exactly 1", count)
	}
}
