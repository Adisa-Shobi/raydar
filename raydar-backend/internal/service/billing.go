package service

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/provider/revenuecat"
	"github.com/shobi/raydar-backend/internal/repository/billingwebhookevent"
	"github.com/shobi/raydar-backend/internal/repository/plusentitlement"
	"github.com/shobi/raydar-backend/internal/repository/user"
)

// UserFinder resolves an RC app_user_id (a Raydar UUID) to a user.
type UserFinder interface {
	FindByID(ctx context.Context, id string) (*user.User, error)
}

// Retry backoff bounds; the delay doubles each attempt up to the cap.
const (
	billingInitialBackoff = 30 * time.Second
	billingMaxBackoff     = time.Hour
)

// BillingService is the Plus subscription spine (#198): it enqueues RevenueCat
// webhooks, processes them by re-syncing entitlement state from RC's REST API
// (the source of truth), and resolves a user's effective Plus state.
type BillingService struct {
	entRepo   plusentitlement.Repository
	eventRepo billingwebhookevent.Repository
	userRepo  UserFinder
	rcClient  revenuecat.Client
	cfg       config.RevenueCatConfig
	pool      *pgxpool.Pool
	logger    *slog.Logger
}

func NewBillingService(
	entRepo plusentitlement.Repository,
	eventRepo billingwebhookevent.Repository,
	userRepo UserFinder,
	rcClient revenuecat.Client,
	cfg config.RevenueCatConfig,
	pool *pgxpool.Pool,
	logger *slog.Logger,
) *BillingService {
	return &BillingService{
		entRepo:   entRepo,
		eventRepo: eventRepo,
		userRepo:  userRepo,
		rcClient:  rcClient,
		cfg:       cfg,
		pool:      pool,
		logger:    logger,
	}
}

func (s *BillingService) runAsUserIfPool(ctx context.Context, userID string, fn func(context.Context) error) error {
	return rls.RunAsUserIfPool(ctx, s.pool, userID, fn)
}

func (s *BillingService) runAsAdminIfPool(ctx context.Context, fn func(context.Context) error) error {
	return rls.RunAsAdminIfPool(ctx, s.pool, fn)
}

// VerifyWebhookAuth constant-time compares the Authorization header against the
// configured secret (RC's only webhook auth). Fails closed when unset.
func (s *BillingService) VerifyWebhookAuth(header string) bool {
	if s.cfg.WebhookAuthHeader == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(header), []byte(s.cfg.WebhookAuthHeader)) == 1
}

// EnqueueWebhook durably records the raw event for the worker. Idempotent on
// rc_event_id; returns nil for duplicates and malformed bodies (handler 200s both).
func (s *BillingService) EnqueueWebhook(ctx context.Context, raw []byte) error {
	var wh domain.RevenueCatWebhook
	if err := json.Unmarshal(raw, &wh); err != nil || wh.Event.ID == "" {
		s.logger.WarnContext(ctx, "billing: dropping unparseable webhook body", "error", err)
		return nil
	}
	evt := wh.Event
	return s.runAsAdminIfPool(ctx, func(ctx context.Context) error {
		inserted, _, err := s.eventRepo.InsertIfNew(ctx, billingwebhookevent.InsertParams{
			RCEventID:        evt.ID,
			EventType:        evt.Type,
			AppUserID:        evt.AppUserID,
			Environment:      evt.Environment,
			EventTimestampMs: evt.EventTimestampMs,
			Payload:          raw,
			AuthVerified:     true,
		})
		if err != nil {
			return err
		}
		if !inserted {
			s.logger.InfoContext(ctx, "billing: duplicate webhook ignored", "rc_event_id", evt.ID)
		}
		return nil
	})
}

// ClaimDueEvents leases up to limit due webhook rows for the worker to process.
func (s *BillingService) ClaimDueEvents(ctx context.Context, limit int, lease time.Duration) ([]billingwebhookevent.Event, error) {
	var out []billingwebhookevent.Event
	err := s.runAsAdminIfPool(ctx, func(ctx context.Context) error {
		ev, err := s.eventRepo.ClaimBatch(ctx, limit, lease)
		out = ev
		return err
	})
	return out, err
}

// FailEvent schedules an exponential-backoff retry until the cap, after which
// the row stays terminally failed (DLQ). Best-effort: persist errors are logged.
func (s *BillingService) FailEvent(ctx context.Context, e billingwebhookevent.Event, cause error) {
	retry := e.RetryCount + 1
	var next *time.Time
	if retry <= s.cfg.WorkerMaxRetries {
		backoff := billingInitialBackoff << (retry - 1)
		if backoff > billingMaxBackoff || backoff <= 0 { // <= 0 catches shift overflow
			backoff = billingMaxBackoff
		}
		t := time.Now().UTC().Add(backoff)
		next = &t
	} else {
		s.logger.ErrorContext(ctx, "billing: event hit DLQ (max retries exhausted)",
			"rc_event_id", e.RCEventID, "event_type", e.EventType, "retries", retry, "error", cause)
	}
	if err := s.runAsAdminIfPool(ctx, func(ctx context.Context) error {
		return s.eventRepo.MarkFailed(ctx, e.RCEventID, retry, next, cause.Error())
	}); err != nil {
		s.logger.ErrorContext(ctx, "billing: could not persist failed status",
			"rc_event_id", e.RCEventID, "error", err)
	}
}

// ProcessEvent handles one claimed row. It owns the terminal status transitions
// and returns a non-nil error only for retryable failures (the worker backs off).
func (s *BillingService) ProcessEvent(ctx context.Context, e billingwebhookevent.Event) error {
	var wh domain.RevenueCatWebhook
	if err := json.Unmarshal(e.Payload, &wh); err != nil {
		// Already-stored payload that won't parse: terminal, not retryable.
		s.logger.ErrorContext(ctx, "billing: claimed event payload unparseable",
			"rc_event_id", e.RCEventID, "error", err)
		return s.markStatus(ctx, e.RCEventID, billingwebhookevent.StatusStaleIgnored, err.Error())
	}
	evt := wh.Event

	// Sandbox gate: a non-matching environment must never affect entitlements.
	if evt.Environment != s.cfg.ExpectedEnvironment {
		s.logger.InfoContext(ctx, "billing: ignoring non-matching environment",
			"rc_event_id", e.RCEventID, "event_env", evt.Environment, "expected", s.cfg.ExpectedEnvironment)
		return s.markStatus(ctx, e.RCEventID, billingwebhookevent.StatusSandboxIgnored, "")
	}

	// Informational / no-op events: audit only.
	switch evt.Type {
	case domain.RCEventProductChange, domain.RCEventTest, domain.RCEventSubscriptionPaused:
		return s.markProcessed(ctx, e.RCEventID)
	}

	matchedAny := false
	for _, appUserID := range evt.AffectedAppUserIDs() {
		userID, err := s.resolveUser(ctx, appUserID)
		if err != nil {
			return err // retryable DB error
		}
		if userID == "" {
			continue
		}
		matchedAny = true
		if err := s.syncUser(ctx, userID, evt.CountryCode, evt.ID, evt.EventTimestampMs); err != nil {
			return err // retryable (RC REST / DB) — worker backs off
		}
	}

	if !matchedAny {
		// Expected for anonymous / non-UUID app_user_ids; recorded as unmatched.
		s.logger.WarnContext(ctx, "billing: webhook matched no Raydar user (check RC appUserID == raydar UUID)",
			"rc_event_id", e.RCEventID, "event_type", evt.Type, "app_user_id", evt.AppUserID)
		return s.markStatus(ctx, e.RCEventID, billingwebhookevent.StatusUnmatched, "no matching raydar user")
	}
	return s.markProcessed(ctx, e.RCEventID)
}

// resolveUser maps an RC app_user_id to a Raydar user UUID, or "" if it isn't a
// UUID or no user exists (unmatched, not an error).
func (s *BillingService) resolveUser(ctx context.Context, appUserID string) (string, error) {
	if _, err := uuid.Parse(appUserID); err != nil {
		return "", nil // anonymous / non-uuid app_user_id
	}
	var found string
	err := s.runAsAdminIfPool(ctx, func(ctx context.Context) error {
		u, err := s.userRepo.FindByID(ctx, appUserID)
		if err != nil {
			return err
		}
		if u != nil {
			found = u.ID
		}
		return nil
	})
	return found, err
}

// syncUser re-fetches state from RevenueCat and writes the entitlement. The REST
// call is outside the write tx so a connection isn't held across the round-trip.
func (s *BillingService) syncUser(ctx context.Context, userID, regionFromBody, eventID string, eventTSms int64) error {
	sub, provErr := s.rcClient.GetSubscriber(ctx, userID)
	if provErr != nil {
		return provErr
	}
	now := time.Now().UTC()
	decision := s.computeSync(sub, regionFromBody, eventID, eventTSms, now)

	return s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		// Serialize concurrent re-syncs for the same user. Only meaningful inside
		// a real tx; skipped when there's no pool (unit tests).
		if database.HasTx(ctx) {
			if _, err := database.From(ctx, s.pool).Exec(ctx,
				"SELECT pg_advisory_xact_lock(hashtext($1)::bigint)", userID); err != nil {
				return fmt.Errorf("acquiring per-user lock: %w", err)
			}
		}
		if decision.upsert != nil {
			decision.upsert.UserID = userID
			_, err := s.entRepo.Upsert(ctx, *decision.upsert)
			return err
		}
		return s.entRepo.Terminate(ctx, userID, eventTSms, decision.termStatus, eventID, decision.refundedAt)
	})
}

// syncDecision: upsert an active entitlement, or terminate existing rows.
type syncDecision struct {
	upsert     *plusentitlement.SyncParams
	termStatus string
	refundedAt *time.Time
}

// computeSync maps the RC subscriber response to a write decision. Grant state
// comes from RC; only purchase_region comes from the event body.
func (s *BillingService) computeSync(sub *domain.RCSubscriber, regionFromBody, eventID string, eventTSms int64, now time.Time) syncDecision {
	ent, hasEnt := sub.Entitlements[s.cfg.PlusEntitlementID]
	// A grant requires a real, future expiry; a null expires_date never grants.
	entActive := hasEnt && ent.ExpiresDate != nil && ent.ExpiresDate.After(now)

	if !entActive {
		// No active entitlement: record a refund signal if present, else expired.
		status := domain.EntitlementStatusExpired
		var refundedAt *time.Time
		for _, srec := range sub.Subscriptions {
			if srec.RefundedAt != nil {
				status = domain.EntitlementStatusRefunded
				refundedAt = srec.RefundedAt
				break
			}
		}
		return syncDecision{termStatus: status, refundedAt: refundedAt}
	}

	// Active entitlement → upsert; the backing subscription supplies store/txn metadata.
	srec := sub.Subscriptions[ent.ProductIdentifier]

	status := domain.EntitlementStatusActive
	willRenew := true
	switch {
	case srec.RefundedAt != nil:
		status = domain.EntitlementStatusRefunded
		willRenew = false
	case srec.BillingIssuesDetectedAt != nil:
		status = domain.EntitlementStatusBillingIssue
	case srec.UnsubscribeDetectedAt != nil:
		status = domain.EntitlementStatusCancelled
		willRenew = false
	}

	periodStart := ent.PurchaseDate
	if periodStart == nil {
		periodStart = srec.PurchaseDate
	}

	return syncDecision{upsert: &plusentitlement.SyncParams{
		Source:                  domain.EntitlementSourcePaid,
		Status:                  status,
		PeriodStart:             periodStart,
		PeriodEnd:               ent.ExpiresDate,
		WillRenew:               willRenew,
		PurchaseRegion:          regionFromBody,
		Store:                   srec.Store,
		Environment:             s.cfg.ExpectedEnvironment,
		RCProductID:             ent.ProductIdentifier,
		RCEntitlementIdentifier: s.cfg.PlusEntitlementID,
		RCOriginalTransactionID: srec.StoreTransactionID,
		IsFamilyShare:           srec.IsFamilyShared(),
		RefundedAt:              srec.RefundedAt,
		LastEventID:             eventID,
		LastEventTimestampMs:    eventTSms,
	}}
}

func (s *BillingService) markProcessed(ctx context.Context, rcEventID string) error {
	return s.runAsAdminIfPool(ctx, func(ctx context.Context) error {
		return s.eventRepo.MarkProcessed(ctx, rcEventID)
	})
}

func (s *BillingService) markStatus(ctx context.Context, rcEventID, status, errMsg string) error {
	var msg *string
	if errMsg != "" {
		msg = &errMsg
	}
	return s.runAsAdminIfPool(ctx, func(ctx context.Context) error {
		return s.eventRepo.MarkStatus(ctx, rcEventID, status, msg)
	})
}

// ResolveEntitlement collapses a user's rows into one effective state by
// priority: paid > trial > credit (stub) > free.
func (s *BillingService) ResolveEntitlement(ctx context.Context, userID string) (domain.EntitlementState, error) {
	rows, err := s.entRepo.GetByUser(ctx, userID)
	if err != nil {
		return domain.EntitlementState{}, err
	}
	now := time.Now().UTC()
	prodOnly := s.cfg.ExpectedEnvironment == domain.EnvironmentProduction

	// Index active rows by source.
	bySource := map[string]domain.PlusEntitlement{}
	for _, r := range rows {
		if prodOnly && r.Environment == domain.EnvironmentSandbox {
			continue // sandbox rows never grant in production
		}
		if r.IsActive(now) {
			bySource[r.Source] = r
		}
	}

	for _, src := range []string{
		domain.EntitlementSourcePaid,
		domain.EntitlementSourceTrial,
		// credit: stub until #207
	} {
		if r, ok := bySource[src]; ok {
			return domain.EntitlementState{
				HasPlus:       true,
				Source:        r.Source,
				Status:        r.Status,
				ExpiresAt:     r.PeriodEnd,
				InTrial:       r.Source == domain.EntitlementSourceTrial,
				WillRenew:     r.WillRenew,
				IsFamilyShare: r.IsFamilyShare,
				Region:        r.PurchaseRegion,
			}, nil
		}
	}
	return domain.FreeEntitlement(), nil
}
