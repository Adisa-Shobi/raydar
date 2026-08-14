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
	PeriodType              string // RC period_type: normal | trial | intro | prepaid
	IsFamilyShare           bool
	RefundedAt              *time.Time
	LastEventID             string
	LastEventTimestampMs    int64
}

type Repository interface {
	// Upsert writes the entitlement, guarded by a monotonic last_event_timestamp_ms
	// check: a stale event updates 0 rows and returns (nil, nil). purchase_region
	// is COALESCEd so the first-purchase snapshot is immutable.
	Upsert(ctx context.Context, p SyncParams) (*domain.PlusEntitlement, error)
	// GetByUser returns all entitlement rows for a user.
	GetByUser(ctx context.Context, userID string) ([]domain.PlusEntitlement, error)
	// Terminate marks the user's non-terminal rows expired/refunded. It never
	// inserts. Monotonic-guarded. Covers trial rows too, so a refund can't
	// re-grant Plus for the rest of the trial window.
	Terminate(ctx context.Context, userID string, eventTSms int64, status, lastEventID string, refundedAt *time.Time) error
	// Insert-once (ON CONFLICT DO NOTHING) so reconnects don't re-grant.
	// Reports whether a row was inserted.
	GrantTrial(ctx context.Context, userID, environment string, start, end time.Time) (bool, error)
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
	COALESCE(rc_period_type, '') AS rc_period_type,
	is_family_share, refunded_at,
	COALESCE(last_event_id, '') AS last_event_id, last_event_timestamp_ms,
	created_at, updated_at`

type scanner interface{ Scan(dest ...any) error }

func scanEntitlement(s scanner) (*domain.PlusEntitlement, error) {
	var e domain.PlusEntitlement
	err := s.Scan(
		&e.ID, &e.UserID, &e.Source, &e.Status, &e.PeriodStart, &e.PeriodEnd, &e.WillRenew,
		&e.PurchaseRegion, &e.Store, &e.Environment, &e.RCProductID,
		&e.RCEntitlementIdentifier, &e.RCOriginalTransactionID, &e.RCPeriodType,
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
			 refunded_at, last_event_id, last_event_timestamp_ms, rc_period_type)
		VALUES ($1, $2, $3, $4, $5, $6,
		        NULLIF($7, ''), NULLIF($8, ''), NULLIF($9, ''), NULLIF($10, ''),
		        NULLIF($11, ''), NULLIF($12, ''), $13,
		        $14, NULLIF($15, ''), $16, NULLIF($17, ''))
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
			rc_period_type             = EXCLUDED.rc_period_type,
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
		p.RefundedAt, p.LastEventID, p.LastEventTimestampMs, p.PeriodType,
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
		  AND source != 'trial'
		  AND status NOT IN ('expired', 'refunded')
		  AND (last_event_timestamp_ms < $2
		       OR (last_event_timestamp_ms = $2 AND last_event_id IS DISTINCT FROM NULLIF($5, '')))`,
		userID, eventTSms, status, refundedAt, lastEventID)
	if err != nil {
		return fmt.Errorf("terminating entitlements: %w", err)
	}
	return nil
}

func (r *pgRepository) GrantTrial(ctx context.Context, userID, environment string, start, end time.Time) (bool, error) {
	tag, err := database.From(ctx, r.db).Exec(ctx, `
		INSERT INTO plus_entitlements
			(user_id, source, status, period_start, period_end, will_renew, environment)
		VALUES ($1, 'trial', 'active', $2, $3, false, NULLIF($4, ''))
		ON CONFLICT (user_id, source) DO NOTHING`,
		userID, start, end, environment)
	if err != nil {
		return false, fmt.Errorf("granting trial: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}
