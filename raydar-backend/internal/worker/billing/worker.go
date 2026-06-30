// Package billing wires the BillingService onto the generic outbox worker: it
// drains the billing_webhook_events outbox, re-syncing each claimed event from
// RevenueCat. Failures retry with backoff; past the cap they land in the DLQ.
package billing

import (
	"context"
	"log/slog"
	"time"

	"github.com/shobi/raydar-backend/internal/repository/billingwebhookevent"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/outbox"
)

// Worker is the billing outbox worker. Aliased so existing callers (server.go)
// keep referring to billing.Worker after the generic extraction.
type Worker = outbox.Worker[billingwebhookevent.Event]

// processor adapts BillingService to outbox.Processor without renaming the
// service's public methods (kept stable for its tests).
type processor struct{ svc *service.BillingService }

func (p processor) ClaimDue(ctx context.Context, limit int, lease time.Duration) ([]billingwebhookevent.Event, error) {
	return p.svc.ClaimDueEvents(ctx, limit, lease)
}

func (p processor) Process(ctx context.Context, e billingwebhookevent.Event) error {
	return p.svc.ProcessEvent(ctx, e)
}

func (p processor) Fail(ctx context.Context, e billingwebhookevent.Event, cause error) {
	p.svc.FailEvent(ctx, e, cause)
}

// NewWorker builds the billing webhook worker.
func NewWorker(svc *service.BillingService, interval time.Duration, batchSize int, logger *slog.Logger) *Worker {
	return outbox.NewWorker[billingwebhookevent.Event]("billing webhook", processor{svc: svc}, interval, batchSize, logger)
}
