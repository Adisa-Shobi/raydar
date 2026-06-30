// Package notification wires the NotificationService onto the generic outbox
// worker: it drains queued push/email delivery rows and sends them. Failures
// retry with backoff; past the cap they stay terminally failed.
package notification

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	notifrepo "github.com/shobi/raydar-backend/internal/repository/notification"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/outbox"
)

// Worker is the notification delivery worker.
type Worker = outbox.Worker[notifrepo.DueDelivery]

// processor adapts NotificationService to outbox.Processor.
type processor struct{ svc *service.NotificationService }

func (p processor) ClaimDue(ctx context.Context, limit int, lease time.Duration) ([]notifrepo.DueDelivery, error) {
	return p.svc.ClaimDueDeliveries(ctx, limit, lease)
}

func (p processor) Process(ctx context.Context, d notifrepo.DueDelivery) error {
	return p.svc.SendDelivery(ctx, d)
}

func (p processor) Fail(ctx context.Context, d notifrepo.DueDelivery, cause error) {
	p.svc.FailDelivery(ctx, d, cause)
}

// NewWorker builds the notification delivery worker. When pool is non-nil,
// Postgres LISTEN/NOTIFY is enabled for sub-second wakeup on immediate inserts;
// the 15s ticker remains as fallback for future-dated rows.
func NewWorker(svc *service.NotificationService, interval time.Duration, batchSize int, logger *slog.Logger, pool *pgxpool.Pool) *Worker {
	w := outbox.NewWorker[notifrepo.DueDelivery]("notification", processor{svc: svc}, interval, batchSize, logger)
	if pool != nil {
		w.WithListenNotify(pool, "notification_deliveries")
	}
	return w
}
