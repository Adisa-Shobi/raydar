//go:build integration

// Verifies SenderService.Create enforces the active-sender cap under
// concurrency: two requests for the same user racing to fill the last cap
// slot must not both succeed. Skipped unless DATABASE_URL is set. Run via:
//
//	go test -tags integration ./tests/integration/...
package integration_test

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/repository/senderconfig"
	"github.com/shobi/raydar-backend/internal/service"
)

func TestCreateSenderConfigEnforcesCapUnderConcurrency(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	idA, _ := setupTwoUsers(t, pool)
	userID := idA.String()

	const maxActive = 3
	repo := senderconfig.NewPgRepository(pool)
	svc := service.NewSenderService(repo, slog.Default(), maxActive)

	// Seed maxActive-1 active senders, leaving exactly one free slot.
	for i := 0; i < maxActive-1; i++ {
		if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
			_, err := repo.Create(ctx, userID, "Test Bank", "gmail", fmt.Sprintf("seed-%d@testbank.example", i))
			return err
		}); err != nil {
			t.Fatalf("seed sender %d: %v", i, err)
		}
	}

	const racers = 10
	var wg sync.WaitGroup
	successes := make([]bool, racers)
	start := make(chan struct{})
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_ = rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
				_, provErr := svc.Create(ctx, userID, "Test Bank", "gmail",
					fmt.Sprintf("racer-%d@testbank.example", i))
				successes[i] = provErr == nil
				return nil
			})
		}(i)
	}
	close(start)
	wg.Wait()

	won := 0
	for _, ok := range successes {
		if ok {
			won++
		}
	}
	t.Logf("successful creates = %d/%d", won, racers)
	if won != 1 {
		t.Fatalf("successful creates = %d, want exactly 1 (one free cap slot)", won)
	}

	var active int
	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		var err error
		active, err = repo.CountActive(ctx, userID)
		return err
	}); err != nil {
		t.Fatalf("CountActive: %v", err)
	}
	if active != maxActive {
		t.Fatalf("active senders = %d, want %d", active, maxActive)
	}
}
