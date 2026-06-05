// Package plusentitlement persists the materialized Plus entitlement rows (one
// per user per source) under a user-scoped RLS tx. Grant state is derived from
// RevenueCat upstream — this layer only persists it.
package plusentitlement

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
)

// SyncParams is the entitlement state to write, applied under a monotonic guard.
type SyncParams struct {
	UserID                  string
	Source                  string // paid
	Status                  string
	PeriodStart             *time.Time
	PeriodEnd               *time.Time
	WillRenew               bool
	PurchaseRegion          string
	Store                   string
	Environment             string
	RCProductID             string
	RCEntitlementIdentifier string
	RCOriginalTransactionID string
	IsFamilyShare           bool
	RefundedAt              *time.Time
	LastEventID             string
	LastEventTimestampMs    int64
}

// TrialParams is an app-managed trial grant (#201). period_end is computed by the
// service from the server UTC clock; this layer only persists it.
type TrialParams struct {
	UserID      string
	PeriodStart time.Time
	PeriodEnd   time.Time
	Environment string // = cfg.ExpectedEnvironment so the resolver grants it in prod
}

type Repository interface {
	// Upsert writes the entitlement, guarded by a monotonic last_event_timestamp_ms
	// check: a stale event updates 0 rows and returns (nil, nil). purchase_region
	// is COALESCEd so the first-purchase snapshot is immutable.
	Upsert(ctx context.Context, p SyncParams) (*domain.PlusEntitlement, error)
	// GetByUser returns all entitlement rows for a user.
	GetByUser(ctx context.Context, userID string) ([]domain.PlusEntitlement, error)
	// Terminate marks the user's non-terminal paid rows expired/refunded. It never
	// inserts. Monotonic-guarded.
	Terminate(ctx context.Context, userID string, eventTSms int64, status, lastEventID string, refundedAt *time.Time) error
	// CreateTrial inserts a lifetime-once active trial row. Idempotent via
	// UNIQUE(user_id, source): on a pre-existing trial it inserts nothing and
	// reports inserted=false.
	CreateTrial(ctx context.Context, p TrialParams) (inserted bool, err error)
	// ExpireTrials flips active trial rows whose period_end has passed to
	// 'expired_trial' and returns how many were swept. now is the server UTC clock,
	// passed in so the boundary is testable.
	ExpireTrials(ctx context.Context, now time.Time) (int64, error)
	// ExpireTrialForUser flips a single user's active trial to 'expired_trial' (used
	// when a paid entitlement is granted, #201). Idempotent; no-op if none active.
	ExpireTrialForUser(ctx context.Context, userID string) error
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

// entColumns lists plus_entitlements columns in scan order. Nullable text
// columns are COALESCEd to ” so they scan into string fields.
const entColumns = `
	id, user_id, source, status, period_start, period_end, will_renew,
	COALESCE(purchase_region, '') AS purchase_region,
	COALESCE(store, '') AS store,
	COALESCE(environment, '') AS environment,
	COALESCE(rc_product_id, '') AS rc_product_id,
	COALESCE(rc_entitlement_identifier, '') AS rc_entitlement_identifier,
	COALESCE(rc_original_transaction_id, '') AS rc_original_transaction_id,
	is_family_share, refunded_at,
	COALESCE(last_event_id, '') AS last_event_id, last_event_timestamp_ms,
	created_at, updated_at`

type scanner interface{ Scan(dest ...any) error }

func scanEntitlement(s scanner) (*domain.PlusEntitlement, error) {
	var e domain.PlusEntitlement
	err := s.Scan(
		&e.ID, &e.UserID, &e.Source, &e.Status, &e.PeriodStart, &e.PeriodEnd, &e.WillRenew,
		&e.PurchaseRegion, &e.Store, &e.Environment, &e.RCProductID,
		&e.RCEntitlementIdentifier, &e.RCOriginalTransactionID,
		&e.IsFamilyShare, &e.RefundedAt, &e.LastEventID, &e.LastEventTimestampMs,
		&e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *pgRepository) Upsert(ctx context.Context, p SyncParams) (*domain.PlusEntitlement, error) {
	row := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO plus_entitlements
			(user_id, source, status, period_start, period_end, will_renew,
			 purchase_region, store, environment, rc_product_id,
			 rc_entitlement_identifier, rc_original_transaction_id, is_family_share,
			 refunded_at, last_event_id, last_event_timestamp_ms)
		VALUES ($1, $2, $3, $4, $5, $6,
		        NULLIF($7, ''), NULLIF($8, ''), NULLIF($9, ''), NULLIF($10, ''),
		        NULLIF($11, ''), NULLIF($12, ''), $13,
		        $14, NULLIF($15, ''), $16)
		ON CONFLICT (user_id, source) DO UPDATE SET
			status                     = EXCLUDED.status,
			period_start               = EXCLUDED.period_start,
			period_end                 = EXCLUDED.period_end,
			will_renew                 = EXCLUDED.will_renew,
			-- immutable first-purchase snapshot
			purchase_region            = COALESCE(plus_entitlements.purchase_region, EXCLUDED.purchase_region),
			store                      = EXCLUDED.store,
			environment                = EXCLUDED.environment,
			rc_product_id              = EXCLUDED.rc_product_id,
			rc_entitlement_identifier  = EXCLUDED.rc_entitlement_identifier,
			rc_original_transaction_id = COALESCE(EXCLUDED.rc_original_transaction_id, plus_entitlements.rc_original_transaction_id),
			is_family_share            = EXCLUDED.is_family_share,
			refunded_at                = COALESCE(EXCLUDED.refunded_at, plus_entitlements.refunded_at),
			last_event_id              = EXCLUDED.last_event_id,
			last_event_timestamp_ms    = EXCLUDED.last_event_timestamp_ms
		-- Monotonic guard, tiebroken on event id: a newer event (or a same-ms
		-- event with a different id) applies; a re-delivered event is a no-op.
		WHERE plus_entitlements.last_event_timestamp_ms < EXCLUDED.last_event_timestamp_ms
		   OR (plus_entitlements.last_event_timestamp_ms = EXCLUDED.last_event_timestamp_ms
		       AND plus_entitlements.last_event_id IS DISTINCT FROM EXCLUDED.last_event_id)
		RETURNING `+entColumns,
		p.UserID, p.Source, p.Status, p.PeriodStart, p.PeriodEnd, p.WillRenew,
		p.PurchaseRegion, p.Store, p.Environment, p.RCProductID,
		p.RCEntitlementIdentifier, p.RCOriginalTransactionID, p.IsFamilyShare,
		p.RefundedAt, p.LastEventID, p.LastEventTimestampMs,
	)
	ent, err := scanEntitlement(row)
	if errors.Is(err, pgx.ErrNoRows) {
		// Conflict whose monotonic guard failed: a stale event. No-op.
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("upserting entitlement: %w", err)
	}
	return ent, nil
}

func (r *pgRepository) GetByUser(ctx context.Context, userID string) ([]domain.PlusEntitlement, error) {
	rows, err := database.From(ctx, r.db).Query(ctx,
		`SELECT `+entColumns+` FROM plus_entitlements WHERE user_id = $1`, userID)
	if err != nil {
		return nil, fmt.Errorf("listing entitlements: %w", err)
	}
	defer rows.Close()

	var out []domain.PlusEntitlement
	for rows.Next() {
		ent, err := scanEntitlement(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning entitlement: %w", err)
		}
		out = append(out, *ent)
	}
	return out, rows.Err()
}

func (r *pgRepository) Terminate(ctx context.Context, userID string, eventTSms int64, status, lastEventID string, refundedAt *time.Time) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE plus_entitlements
		SET status                  = $3,
		    will_renew              = false,
		    refunded_at             = COALESCE($4, refunded_at),
		    last_event_id           = NULLIF($5, ''),
		    last_event_timestamp_ms = $2
		WHERE user_id = $1
		  AND source = 'paid'
		  AND status NOT IN ('expired', 'refunded')
		  AND (last_event_timestamp_ms < $2
		       OR (last_event_timestamp_ms = $2 AND last_event_id IS DISTINCT FROM NULLIF($5, '')))`,
		userID, eventTSms, status, refundedAt, lastEventID)
	if err != nil {
		return fmt.Errorf("terminating entitlements: %w", err)
	}
	return nil
}

// CreateTrial inserts an active trial row. ON CONFLICT DO NOTHING RETURNING yields
// the id only on a real insert and nothing on conflict, so pgx.ErrNoRows cleanly
// means "trial already existed" (lifetime-once). rc_* columns stay NULL — this is
// an app-managed grant with no RevenueCat transaction.
func (r *pgRepository) CreateTrial(ctx context.Context, p TrialParams) (bool, error) {
	var id string
	err := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO plus_entitlements
			(user_id, source, status, period_start, period_end, will_renew,
			 environment, last_event_timestamp_ms)
		VALUES ($1, 'trial', 'active', $2, $3, false, NULLIF($4, ''), 0)
		ON CONFLICT (user_id, source) DO NOTHING
		RETURNING id`,
		p.UserID, p.PeriodStart, p.PeriodEnd, p.Environment,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil // trial already exists — idempotent no-op
	}
	if err != nil {
		return false, fmt.Errorf("creating trial: %w", err)
	}
	return true, nil
}

// ExpireTrials downgrades every active trial whose period_end has passed. The <=
// boundary matches PlusEntitlement.IsActive (which grants only while period_end is
// strictly in the future), so the sweep and the live grant check agree at the edge.
func (r *pgRepository) ExpireTrials(ctx context.Context, now time.Time) (int64, error) {
	tag, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE plus_entitlements
		SET status = 'expired_trial', will_renew = false
		WHERE source = 'trial'
		  AND status = 'active'
		  AND period_end IS NOT NULL
		  AND period_end <= $1`, now)
	if err != nil {
		return 0, fmt.Errorf("expiring trials: %w", err)
	}
	return tag.RowsAffected(), nil
}

// ExpireTrialForUser consumes a single user's active trial regardless of period_end,
// used when that user gains a paid entitlement so a later refund can't fall back to
// the lingering trial. Idempotent.
func (r *pgRepository) ExpireTrialForUser(ctx context.Context, userID string) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE plus_entitlements
		SET status = 'expired_trial', will_renew = false
		WHERE user_id = $1 AND source = 'trial' AND status = 'active'`, userID)
	if err != nil {
		return fmt.Errorf("expiring trial for user: %w", err)
	}
	return nil
}
