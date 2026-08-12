// Package notification persists the in-app inbox (notifications) and the
// per-channel delivery trail / outbox queue (notification_deliveries). The
// notifications row IS the in-app delivery; only push/email get delivery rows.
// See migration 000012.
package notification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/httputil"
)

// Delivery statuses (mirror the CHECK constraint in migration 000012).
const (
	StatusQueued        = "queued"
	StatusProcessing    = "processing"
	StatusSent          = "sent"
	StatusFailed        = "failed"
	StatusSkippedByPref = "skipped_by_pref"
	StatusCancelled     = "cancelled"
)

// Item is an inbox row returned to the user-facing API.
type Item struct {
	ID         string
	Category   string
	Title      string
	Body       string
	Data       map[string]string
	ReadAt     *time.Time
	ArchivedAt *time.Time
	CreatedAt  time.Time
}

// DueDelivery is a claimed delivery row joined with everything the worker needs
// to send it (user topic is derived from UserID; email comes from the user row).
type DueDelivery struct {
	ID             string
	NotificationID string
	Channel        string
	Category       string
	UserID         string
	Email          string
	Title          string
	Body           string
	Data           map[string]string
	RetryCount     int
}

// LogContext lets the outbox worker tag log lines with this delivery's identifiers.
func (d DueDelivery) LogContext() []any {
	return []any{"delivery_id", d.ID, "channel", d.Channel}
}

type Repository interface {
	// InsertNotification writes the canonical row idempotently. inserted=false on
	// a (user_id, dedup_key) conflict so Dispatch can skip creating delivery rows.
	InsertNotification(ctx context.Context, p InsertParams) (inserted bool, id string, err error)
	InsertDelivery(ctx context.Context, notificationID, channel, status string, deliverAt *time.Time) error
	ClaimDueDeliveries(ctx context.Context, limit int, lease time.Duration) ([]DueDelivery, error)
	// CancelDeliveries cancels future-dated queued deliveries for a user+category.
	// Returns the number of rows cancelled.
	CancelDeliveries(ctx context.Context, userID, category string) (int, error)
	MarkSent(ctx context.Context, deliveryID, provider, receiptID string) error
	MarkFailed(ctx context.Context, deliveryID string, retryCount int, nextRetryAt *time.Time, errMsg string) error

	// Inbox reads (user-scoped via RLS). cursor is an opaque httputil cursor;
	// List returns up to limit+1 rows so the caller can detect a next page.
	List(ctx context.Context, userID, cursor string, limit int) ([]Item, error)
	// LastNotifiedAt returns created_at of the user's most recent notification in category, or nil.
	LastNotifiedAt(ctx context.Context, userID, category string) (*time.Time, error)
	UnreadCount(ctx context.Context, userID string) (int, error)
	MarkRead(ctx context.Context, userID, id string) error
	MarkAllRead(ctx context.Context, userID string) error
	Archive(ctx context.Context, userID, id string) error
}

// InsertParams is the canonical-row payload written by Dispatch.
type InsertParams struct {
	UserID   string
	Category string
	Title    string
	Body     string
	Data     map[string]string
	DedupKey string // "" => stored NULL (no dedup)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) InsertNotification(ctx context.Context, p InsertParams) (bool, string, error) {
	data, err := json.Marshal(p.Data)
	if err != nil {
		return false, "", fmt.Errorf("marshaling notification data: %w", err)
	}
	if p.Data == nil {
		data = []byte("{}") // store {} (column default), not jsonb null
	}
	// The no-op DO UPDATE makes RETURNING fire on conflict too. (xmax = 0) is true
	// only for a freshly inserted row. NULLIF turns "" into NULL (no dedup).
	// xmax=0 works on PG <=17 (CI runs postgres:16); on PG18+ use RETURNING (OLD IS NULL).
	var inserted bool
	var id string
	err = database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO notifications (user_id, category, title, body, data, dedup_key)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))
		ON CONFLICT (user_id, dedup_key) WHERE dedup_key IS NOT NULL
		DO UPDATE SET dedup_key = notifications.dedup_key
		RETURNING id, (xmax = 0)`,
		p.UserID, p.Category, p.Title, p.Body, data, p.DedupKey,
	).Scan(&id, &inserted)
	if err != nil {
		return false, "", fmt.Errorf("inserting notification: %w", err)
	}
	return inserted, id, nil
}

func (r *pgRepository) InsertDelivery(ctx context.Context, notificationID, channel, status string, deliverAt *time.Time) error {
	// UNIQUE (notification_id, channel) makes a duplicate channel row a no-op,
	// backing the app-level fresh-insert gate.
	_, err := database.From(ctx, r.db).Exec(ctx, `
		INSERT INTO notification_deliveries (notification_id, channel, status, deliver_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (notification_id, channel) DO NOTHING`,
		notificationID, channel, status, deliverAt)
	if err != nil {
		return fmt.Errorf("inserting delivery: %w", err)
	}
	return nil
}

// ClaimDueDeliveries leases a batch of due rows. idx_nd_claim (status, next_retry_at)
// serves the WHERE; the ORDER BY created_at is a cheap sort at expected queue sizes.
func (r *pgRepository) ClaimDueDeliveries(ctx context.Context, limit int, lease time.Duration) ([]DueDelivery, error) {
	leaseSeconds := int(lease.Seconds())
	rows, err := database.From(ctx, r.db).Query(ctx, `
		UPDATE notification_deliveries d
		SET status = 'processing',
		    next_retry_at = now() + make_interval(secs => $2)
		FROM notifications n, users u
		WHERE d.notification_id = n.id AND n.user_id = u.id
		  AND d.id IN (
			SELECT id FROM notification_deliveries
			WHERE (status = 'queued'
			         AND (deliver_at IS NULL OR deliver_at <= now()))
			   OR (status IN ('failed', 'processing')
			       AND next_retry_at IS NOT NULL AND next_retry_at <= now())
			ORDER BY created_at
			FOR UPDATE SKIP LOCKED
			LIMIT $1
		  )
		RETURNING d.id, d.notification_id, d.channel, d.retry_count,
		          n.user_id, n.category, u.email, n.title, n.body, n.data`,
		limit, leaseSeconds,
	)
	if err != nil {
		return nil, fmt.Errorf("claiming deliveries: %w", err)
	}
	defer rows.Close()

	var out []DueDelivery
	for rows.Next() {
		var d DueDelivery
		var data []byte
		if err := rows.Scan(
			&d.ID, &d.NotificationID, &d.Channel, &d.RetryCount,
			&d.UserID, &d.Category, &d.Email, &d.Title, &d.Body, &data,
		); err != nil {
			return nil, fmt.Errorf("scanning claimed delivery: %w", err)
		}
		if len(data) > 0 {
			if err := json.Unmarshal(data, &d.Data); err != nil {
				slog.Warn("notification: malformed delivery data", "delivery_id", d.ID, "error", err)
			}
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *pgRepository) CancelDeliveries(ctx context.Context, userID, category string) (int, error) {
	// Only cancel future-dated rows. Immediately-queued rows (deliver_at IS NULL,
	// e.g. the welcome email) are claimed by the worker within milliseconds of
	// insert via LISTEN/NOTIFY, so a cancel would be a no-op in practice.
	// Same-period re-syncs are already idempotent via the notifications dedup key:
	// InsertNotification returns inserted=false on conflict, so no new delivery rows
	// are created — cancelling the original would silently drop the welcome email.
	tag, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE notification_deliveries d
		SET status = 'cancelled'
		FROM notifications n
		WHERE d.notification_id = n.id
		  AND n.user_id = $1
		  AND n.category = $2
		  AND d.status = 'queued'
		  AND d.deliver_at > now()`,
		userID, category)
	if err != nil {
		return 0, fmt.Errorf("cancelling deliveries: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

func (r *pgRepository) MarkSent(ctx context.Context, deliveryID, provider, receiptID string) error {
	// Guard on status = 'processing' (like MarkFailed) so a straggler whose lease
	// expired can't overwrite a row another worker has already reclaimed/finished.
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE notification_deliveries
		SET status = 'sent', provider = $2, receipt_id = $3,
		    sent_at = now(), next_retry_at = NULL, error = NULL
		WHERE id = $1 AND status = 'processing'`, deliveryID, provider, receiptID)
	if err != nil {
		return fmt.Errorf("marking delivery sent: %w", err)
	}
	return nil
}

func (r *pgRepository) MarkFailed(ctx context.Context, deliveryID string, retryCount int, nextRetryAt *time.Time, errMsg string) error {
	// Only affects a row still 'processing', so a straggler whose lease expired
	// can't resurrect one another worker already finished.
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE notification_deliveries
		SET status = 'failed', retry_count = $2, next_retry_at = $3, error = $4
		WHERE id = $1 AND status = 'processing'`,
		deliveryID, retryCount, nextRetryAt, errMsg)
	if err != nil {
		return fmt.Errorf("marking delivery failed: %w", err)
	}
	return nil
}

func (r *pgRepository) List(ctx context.Context, userID, cursor string, limit int) ([]Item, error) {
	var cursorTime, cursorID any
	if cursor != "" {
		t, id, err := httputil.DecodeCursorFields(cursor)
		if err != nil {
			return nil, err
		}
		cursorTime, cursorID = t, id
	}
	// limit+1: the extra row lets the service detect whether a next page exists.
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT id, category, title, body, data, read_at, archived_at, created_at
		FROM notifications
		WHERE user_id = $1 AND archived_at IS NULL
		  AND ($2::timestamptz IS NULL OR (created_at, id) < ($2, $3::uuid))
		ORDER BY created_at DESC, id DESC
		LIMIT $4`,
		userID, cursorTime, cursorID, limit+1)
	if err != nil {
		return nil, fmt.Errorf("listing notifications: %w", err)
	}
	defer rows.Close()

	var out []Item
	for rows.Next() {
		var it Item
		var data []byte
		if err := rows.Scan(&it.ID, &it.Category, &it.Title, &it.Body, &data,
			&it.ReadAt, &it.ArchivedAt, &it.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning notification: %w", err)
		}
		if len(data) > 0 {
			_ = json.Unmarshal(data, &it.Data)
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// LastNotifiedAt is served by idx_notifications_user_category_recent
// (migration 000017): (user_id, category, created_at DESC).
func (r *pgRepository) LastNotifiedAt(ctx context.Context, userID, category string) (*time.Time, error) {
	var t time.Time
	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT created_at FROM notifications
		WHERE user_id = $1 AND category = $2
		ORDER BY created_at DESC
		LIMIT 1`,
		userID, category).Scan(&t)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("looking up last notified: %w", err)
	}
	return &t, nil
}

func (r *pgRepository) UnreadCount(ctx context.Context, userID string) (int, error) {
	var n int
	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT count(*) FROM notifications
		WHERE user_id = $1 AND read_at IS NULL AND archived_at IS NULL`,
		userID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("counting unread: %w", err)
	}
	return n, nil
}

func (r *pgRepository) MarkRead(ctx context.Context, userID, id string) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE notifications SET read_at = now()
		WHERE id = $1 AND user_id = $2 AND read_at IS NULL`, id, userID)
	if err != nil {
		return fmt.Errorf("marking read: %w", err)
	}
	return nil
}

func (r *pgRepository) MarkAllRead(ctx context.Context, userID string) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE notifications SET read_at = now()
		WHERE user_id = $1 AND read_at IS NULL`, userID)
	if err != nil {
		return fmt.Errorf("marking all read: %w", err)
	}
	return nil
}

func (r *pgRepository) Archive(ctx context.Context, userID, id string) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE notifications SET archived_at = now()
		WHERE id = $1 AND user_id = $2 AND archived_at IS NULL`, id, userID)
	if err != nil {
		return fmt.Errorf("archiving notification: %w", err)
	}
	return nil
}
