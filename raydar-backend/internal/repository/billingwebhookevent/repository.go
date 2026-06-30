// Package billingwebhookevent persists RevenueCat webhook events: an audit log,
// the idempotency store (rc_event_id UNIQUE), and the outbox queue the worker
// drains. Admin-only access (see the bwe_admin RLS policy in migration 000011).
package billingwebhookevent

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
)

// Processing statuses (mirror the CHECK constraint in migration 000011).
const (
	StatusReceived       = "received"
	StatusProcessing     = "processing"
	StatusProcessed      = "processed"
	StatusUnmatched      = "unmatched"
	StatusSandboxIgnored = "sandbox_ignored"
	StatusStaleIgnored   = "stale_ignored"
	StatusFailed         = "failed"
)

// Event is a claimed webhook row handed to the worker for processing.
type Event struct {
	RCEventID        string
	EventType        string
	AppUserID        string
	RaydarUserID     *string
	Environment      string
	EventTimestampMs int64
	Payload          []byte // raw RevenueCat event body
	RetryCount       int
}

// LogContext lets the outbox worker tag log lines with this event's identifiers.
func (e Event) LogContext() []any {
	return []any{"rc_event_id", e.RCEventID, "event_type", e.EventType}
}

// InsertParams is the enqueue payload written by the webhook handler.
type InsertParams struct {
	RCEventID        string
	EventType        string
	AppUserID        string
	RaydarUserID     *string // nil for unmatched / TRANSFER (two users)
	Environment      string
	EventTimestampMs int64
	Payload          []byte
	AuthVerified     bool
}

type Repository interface {
	// InsertIfNew enqueues a new event; on rc_event_id conflict it returns
	// inserted=false with the existing row's processing_status.
	InsertIfNew(ctx context.Context, p InsertParams) (inserted bool, existingStatus string, err error)
	// ClaimBatch leases up to limit due rows (FOR UPDATE SKIP LOCKED) by flipping
	// them to 'processing' with a now()+lease deadline.
	ClaimBatch(ctx context.Context, limit int, lease time.Duration) ([]Event, error)
	MarkProcessed(ctx context.Context, rcEventID string) error
	// MarkFailed schedules the next attempt; nextRetryAt=nil means terminal (DLQ).
	// Only affects a row still 'processing', so a straggler whose lease expired
	// can't resurrect one another worker already finished.
	MarkFailed(ctx context.Context, rcEventID string, retryCount int, nextRetryAt *time.Time, errMsg string) error
	// MarkStatus sets a terminal non-failure status and clears the lease.
	MarkStatus(ctx context.Context, rcEventID, status string, errMsg *string) error
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) InsertIfNew(ctx context.Context, p InsertParams) (bool, string, error) {
	// The no-op DO UPDATE makes RETURNING fire on conflict too, so one statement
	// both attempts the insert and reads the status. (xmax = 0) is true only for
	// a freshly inserted row.
	var inserted bool
	var status string
	err := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO billing_webhook_events
			(rc_event_id, event_type, app_user_id, raydar_user_id, environment,
			 event_timestamp_ms, payload, auth_verified, processing_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'received')
		ON CONFLICT (rc_event_id) DO UPDATE SET rc_event_id = billing_webhook_events.rc_event_id
		RETURNING (xmax = 0), processing_status`,
		p.RCEventID, p.EventType, p.AppUserID, p.RaydarUserID, p.Environment,
		p.EventTimestampMs, p.Payload, p.AuthVerified,
	).Scan(&inserted, &status)
	if err != nil {
		return false, "", fmt.Errorf("inserting webhook event: %w", err)
	}
	return inserted, status, nil
}

func (r *pgRepository) ClaimBatch(ctx context.Context, limit int, lease time.Duration) ([]Event, error) {
	leaseSeconds := int(lease.Seconds())
	rows, err := database.From(ctx, r.db).Query(ctx, `
		UPDATE billing_webhook_events
		SET processing_status = 'processing',
		    next_retry_at = now() + make_interval(secs => $2)
		WHERE id IN (
			SELECT id FROM billing_webhook_events
			WHERE processing_status = 'received'
			   OR (processing_status IN ('failed', 'processing')
			       AND next_retry_at IS NOT NULL AND next_retry_at <= now())
			ORDER BY received_at
			FOR UPDATE SKIP LOCKED
			LIMIT $1
		)
		RETURNING rc_event_id, event_type, app_user_id, raydar_user_id,
		          environment, event_timestamp_ms, payload, retry_count`,
		limit, leaseSeconds,
	)
	if err != nil {
		return nil, fmt.Errorf("claiming webhook events: %w", err)
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(
			&e.RCEventID, &e.EventType, &e.AppUserID, &e.RaydarUserID,
			&e.Environment, &e.EventTimestampMs, &e.Payload, &e.RetryCount,
		); err != nil {
			return nil, fmt.Errorf("scanning claimed event: %w", err)
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *pgRepository) MarkProcessed(ctx context.Context, rcEventID string) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE billing_webhook_events
		SET processing_status = 'processed', processed_at = now(),
		    next_retry_at = NULL, error = NULL
		WHERE rc_event_id = $1`, rcEventID)
	if err != nil {
		return fmt.Errorf("marking event processed: %w", err)
	}
	return nil
}

func (r *pgRepository) MarkFailed(ctx context.Context, rcEventID string, retryCount int, nextRetryAt *time.Time, errMsg string) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE billing_webhook_events
		SET processing_status = 'failed', retry_count = $2,
		    next_retry_at = $3, error = $4
		WHERE rc_event_id = $1 AND processing_status = 'processing'`,
		rcEventID, retryCount, nextRetryAt, errMsg)
	if err != nil {
		return fmt.Errorf("marking event failed: %w", err)
	}
	return nil
}

func (r *pgRepository) MarkStatus(ctx context.Context, rcEventID, status string, errMsg *string) error {
	var processedAt any
	if status == StatusProcessed {
		processedAt = time.Now().UTC()
	}
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE billing_webhook_events
		SET processing_status = $2, error = $3, next_retry_at = NULL,
		    processed_at = COALESCE($4, processed_at)
		WHERE rc_event_id = $1`, rcEventID, status, errMsg, processedAt)
	if err != nil {
		return fmt.Errorf("marking event status %s: %w", status, err)
	}
	return nil
}
