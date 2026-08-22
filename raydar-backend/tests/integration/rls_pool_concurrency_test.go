//go:build integration

// Regression test for the nested-checkout deadlock (tests/drift/tx_boundary_test.go):
// a goroutine holding one pool connection while trying to acquire a second
// from the same pool. MaxConns is pinned well below the concurrency fired at
// it, so a reintroduced nested checkout deadlocks every racer.
package integration_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
)

func TestRLSDoUnderPoolPressure(t *testing.T) {
	cfg, err := pgxpool.ParseConfig(dbURL(t))
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	cfg.MaxConns = 2
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	rls.Init(pool, 5*time.Second)

	idA, _ := setupTwoUsers(t, pool)
	userID := idA.String()

	const racers = 8 // > MaxConns
	var wg sync.WaitGroup
	errs := make([]error, racers)
	start := make(chan struct{})
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			ctx := rls.WithPrincipal(context.Background(), userID, false)
			errs[i] = rls.Do(ctx, func(ctx context.Context) error {
				var one int
				if err := database.From(ctx, pool).QueryRow(ctx, "SELECT 1").Scan(&one); err != nil {
					return err
				}
				// Reentrant nested call: must join the outer tx rather than
				// acquire a second connection, or this deadlocks every
				// racer at MaxConns=2.
				return rls.Do(ctx, func(ctx context.Context) error {
					var two int
					return database.From(ctx, pool).QueryRow(ctx, "SELECT 2").Scan(&two)
				})
			})
		}(i)
	}
	close(start)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("timed out waiting for racers — likely a reintroduced nested pool checkout " +
			"deadlocking under MaxConns=2")
	}

	for i, err := range errs {
		if err != nil {
			t.Errorf("racer %d: %v", i, err)
		}
	}
}
