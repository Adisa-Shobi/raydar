//go:build integration

// Notifications integration tests: the dedup gate (replay sends nothing),
// RLS owner isolation, and the table-as-queue claim → mark-sent lifecycle.
// Skipped unless DATABASE_URL is set; run via:
//
//	go test -tags integration ./tests/integration/...
package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	notifrepo "github.com/shobi/raydar-backend/internal/repository/notification"
)

func uniqueSuffix() string { return time.Now().Format("150405.000000000") }

// --- Dedup gate: a replayed (user_id, dedup_key) inserts nothing the 2nd time ---

func TestNotifications_DedupGate(t *testing.T) {
	pool := billingPool(t)
	repo := notifrepo.NewPgRepository(pool)
	ctx := context.Background()
	uid := seedUser(t, pool, "notif-dedup-"+uniqueSuffix()+"@example.com").String()

	p := notifrepo.InsertParams{
		UserID: uid, Category: domain.CategoryLargeTransaction,
		Title: "T", Body: "B", Data: map[string]string{"route": "/transactions"},
		DedupKey: "dk-" + uniqueSuffix(),
	}

	var first, second bool
	if err := rls.RunInTx(ctx, pool, uid, func(ctx context.Context) error {
		ins, _, err := repo.InsertNotification(ctx, p)
		first = ins
		return err
	}); err != nil {
		t.Fatalf("first insert: %v", err)
	}
	if err := rls.RunInTx(ctx, pool, uid, func(ctx context.Context) error {
		ins, _, err := repo.InsertNotification(ctx, p)
		second = ins
		return err
	}); err != nil {
		t.Fatalf("second insert: %v", err)
	}
	if !first || second {
		t.Fatalf("expected first=inserted, second=duplicate; got first=%v second=%v", first, second)
	}
}

// --- RLS owner isolation: user B cannot see user A's notifications ---

func TestNotifications_RLSIsolation(t *testing.T) {
	pool := billingPool(t)
	repo := notifrepo.NewPgRepository(pool)
	ctx := context.Background()
	a := seedUser(t, pool, "notif-a-"+uniqueSuffix()+"@example.com").String()
	b := seedUser(t, pool, "notif-b-"+uniqueSuffix()+"@example.com").String()

	if err := rls.RunInTx(ctx, pool, a, func(ctx context.Context) error {
		_, _, err := repo.InsertNotification(ctx, notifrepo.InsertParams{
			UserID: a, Category: domain.CategoryLargeTransaction, Title: "A's", Body: "secret",
		})
		return err
	}); err != nil {
		t.Fatalf("seed A notification: %v", err)
	}

	var bItems []notifrepo.Item
	var bUnread int
	if err := rls.RunInTx(ctx, pool, b, func(ctx context.Context) error {
		items, err := repo.List(ctx, b, "", 20)
		if err != nil {
			return err
		}
		bItems = items
		bUnread, err = repo.UnreadCount(ctx, b)
		return err
	}); err != nil {
		t.Fatalf("B reads: %v", err)
	}
	if len(bItems) != 0 || bUnread != 0 {
		t.Fatalf("B saw A's data: items=%d unread=%d", len(bItems), bUnread)
	}

	var aItems []notifrepo.Item
	if err := rls.RunInTx(ctx, pool, a, func(ctx context.Context) error {
		items, err := repo.List(ctx, a, "", 20)
		aItems = items
		return err
	}); err != nil {
		t.Fatalf("A reads: %v", err)
	}
	if len(aItems) == 0 {
		t.Fatal("A should see its own notification")
	}
}

// --- Table-as-queue: claim a queued push, mark sent, confirm it isn't reclaimed ---

func TestNotifications_ClaimAndMarkSent(t *testing.T) {
	pool := billingPool(t)
	repo := notifrepo.NewPgRepository(pool)
	ctx := context.Background()
	uid := seedUser(t, pool, "notif-claim-"+uniqueSuffix()+"@example.com").String()

	var notifID string
	if err := rls.RunInTx(ctx, pool, uid, func(ctx context.Context) error {
		_, id, err := repo.InsertNotification(ctx, notifrepo.InsertParams{
			UserID: uid, Category: domain.CategoryLargeTransaction,
			Title: "Large Transaction Alert", Body: "spent a lot",
			DedupKey: "claim-" + uniqueSuffix(),
		})
		if err != nil {
			return err
		}
		notifID = id
		return repo.InsertDelivery(ctx, id, domain.ChannelPush, notifrepo.StatusQueued, nil)
	}); err != nil {
		t.Fatalf("seed delivery: %v", err)
	}

	find := func() *notifrepo.DueDelivery {
		var claimed []notifrepo.DueDelivery
		if err := rls.RunAsAdmin(ctx, pool, func(ctx context.Context) error {
			ds, err := repo.ClaimDueDeliveries(ctx, 50, time.Minute)
			claimed = ds
			return err
		}); err != nil {
			t.Fatalf("claim: %v", err)
		}
		for i := range claimed {
			if claimed[i].NotificationID == notifID {
				return &claimed[i]
			}
		}
		return nil
	}

	got := find()
	if got == nil {
		t.Fatal("expected to claim the queued push delivery")
	}
	if got.Channel != domain.ChannelPush || got.UserID != uid ||
		got.Title != "Large Transaction Alert" || got.Email == "" {
		t.Fatalf("claimed row missing joined fields: %+v", got)
	}

	if err := rls.RunAsAdmin(ctx, pool, func(ctx context.Context) error {
		return repo.MarkSent(ctx, got.ID, "fcm", "receipt-1")
	}); err != nil {
		t.Fatalf("mark sent: %v", err)
	}

	// A sent row has no lease and isn't queued, so it must not be reclaimed.
	if again := find(); again != nil {
		t.Fatal("sent delivery should not be reclaimed")
	}
}
