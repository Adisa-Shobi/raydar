package service

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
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
	plusCfg   config.PlusConfig
	pool      *pgxpool.Pool
	logger    *slog.Logger
}

func NewBillingService(
	entRepo plusentitlement.Repository,
	eventRepo billingwebhookevent.Repository,
	userRepo UserFinder,
	rcClient revenuecat.Client,
	cfg config.RevenueCatConfig,
	plusCfg config.PlusConfig,
	pool *pgxpool.Pool,
	logger *slog.Logger,
) *BillingService {
	return &BillingService{
		entRepo:   entRepo,
		eventRepo: eventRepo,
		userRepo:  userRepo,
		rcClient:  rcClient,
		cfg:       cfg,
		plusCfg:   plusCfg,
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
	// A non-retryable provider error fails identically every attempt; DLQ it now
	// rather than burning the backoff budget.
	var provErr *domain.ProviderError
	nonRetryable := errors.As(cause, &provErr) && !provErr.Retryable

	var next *time.Time
	if !nonRetryable && retry <= s.cfg.WorkerMaxRetries {
		backoff := billingInitialBackoff << (retry - 1)
		if backoff > billingMaxBackoff || backoff <= 0 { // <= 0 catches shift overflow
			backoff = billingMaxBackoff
		}
		t := time.Now().UTC().Add(backoff)
		next = &t
	} else {
		s.logger.ErrorContext(ctx, "billing: event hit DLQ",
			"rc_event_id", e.RCEventID, "event_type", e.EventType, "retries", retry,
			"retryable", !nonRetryable, "error", cause)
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

	matched, err := s.routeEvent(ctx, evt)
	if err != nil {
		return err // retryable (RC REST / DB) — worker backs off
	}
	if !matched {
		// Expected for anonymous / non-UUID app_user_ids; recorded as unmatched.
		s.logger.WarnContext(ctx, "billing: webhook matched no Raydar user (check RC appUserID == raydar UUID)",
			"rc_event_id", e.RCEventID, "event_type", evt.Type, "app_user_id", evt.AppUserID)
		return s.markStatus(ctx, e.RCEventID, billingwebhookevent.StatusUnmatched, "no matching raydar user")
	}
	return s.markProcessed(ctx, e.RCEventID)
}

// routeEvent applies an event to the affected users and reports whether any
// matched a Raydar user. A transfer moves the entitlement between accounts: RC
// names who lost it (transferred_from) and who gained it (transferred_to), and
// sends no further event to the loser — so we downgrade the from-party straight
// from the event and re-sync the to-party from REST. Every other event re-syncs
// each affected user from REST.
func (s *BillingService) routeEvent(ctx context.Context, evt domain.RevenueCatEvent) (bool, error) {
	resync := func(ctx context.Context, userID string) error {
		return s.syncUser(ctx, userID, evt.CountryCode, evt.ID, evt.EventTimestampMs)
	}

	if evt.Type == domain.RCEventTransfer || evt.Type == domain.RCEventPurchaseRedeem {
		if len(evt.TransferredFrom) > 0 || len(evt.TransferredTo) > 0 {
			matchedFrom, err := s.forEachAffected(ctx, evt.TransferredFrom,
				func(ctx context.Context, userID string) error {
					return s.downgradeUser(ctx, userID, evt.ID, evt.EventTimestampMs)
				})
			if err != nil {
				return false, err
			}
			matchedTo, err := s.forEachAffected(ctx, evt.TransferredTo, resync)
			if err != nil {
				return false, err
			}
			return matchedFrom || matchedTo, nil
		}
		// A redemption without transfer routing: re-sync the candidate users.
	}
	return s.forEachAffected(ctx, evt.AffectedAppUserIDs(), resync)
}

// forEachAffected resolves each app_user_id to a Raydar user and runs action on
// the matches, returning whether any matched. Resolve/action errors propagate so
// the worker backs off and retries.
func (s *BillingService) forEachAffected(ctx context.Context, appUserIDs []string, action func(context.Context, string) error) (bool, error) {
	matched := false
	for _, appUserID := range appUserIDs {
		userID, err := s.resolveUser(ctx, appUserID)
		if err != nil {
			return matched, err
		}
		if userID == "" {
			continue
		}
		matched = true
		if err := action(ctx, userID); err != nil {
			return matched, err
		}
	}
	return matched, nil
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
	// Treat a fully-empty subscriber body as a transient RC read, not a real
	// downgrade: refuse to write so it can't revoke a paying user.
	if len(sub.Entitlements) == 0 && len(sub.Subscriptions) == 0 {
		return domain.NewUnavailableError("revenuecat", "GetSubscriber",
			fmt.Errorf("empty subscriber body for user %s; refusing to write", userID))
	}
	now := time.Now().UTC()
	decision := s.computeSync(sub, regionFromBody, eventID, eventTSms, now)

	return s.writeAsUser(ctx, userID, func(ctx context.Context) error {
		if decision.upsert != nil {
			decision.upsert.UserID = userID
			ent, err := s.entRepo.Upsert(ctx, *decision.upsert)
			if err != nil {
				return err
			}
			// A non-nil ent means the upsert actually wrote (not a stale-event
			// no-op). The user now has paid Plus, so consume any active trial in
			// the same tx — otherwise a later refund could fall back to the
			// lingering trial and silently re-grant Plus (#201).
			if ent != nil {
				return s.entRepo.ExpireTrialForUser(ctx, userID)
			}
			return nil
		}
		return s.entRepo.Terminate(ctx, userID, eventTSms, decision.termStatus, eventID, decision.refundedAt)
	})
}

// downgradeUser terminates a user's paid entitlement straight from the event,
// used for the transferred_from party of a transfer: RC has moved the
// subscription away and sends no further event for this user. Terminate's
// monotonic guard leaves the row untouched if a newer event already advanced it.
func (s *BillingService) downgradeUser(ctx context.Context, userID, eventID string, eventTSms int64) error {
	return s.writeAsUser(ctx, userID, func(ctx context.Context) error {
		return s.entRepo.Terminate(ctx, userID, eventTSms, domain.EntitlementStatusExpired, eventID, nil)
	})
}

// writeAsUser runs fn under the user's RLS context and, inside a real tx,
// serializes concurrent entitlement writes for that user with a per-user
// advisory lock. The lock is skipped when there's no pool (unit tests).
func (s *BillingService) writeAsUser(ctx context.Context, userID string, fn func(context.Context) error) error {
	return s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		if database.HasTx(ctx) {
			if _, err := database.From(ctx, s.pool).Exec(ctx,
				"SELECT pg_advisory_xact_lock(hashtext($1)::bigint)", userID); err != nil {
				return fmt.Errorf("acquiring per-user lock: %w", err)
			}
		}
		return fn(ctx)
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

	// Index active rows by source; capture the trial's scheduled end (active or
	// not) so the client can render the post-trial CTA and "never trialed" states.
	bySource := map[string]domain.PlusEntitlement{}
	var trialEndsAt *time.Time
	for _, r := range rows {
		if prodOnly && r.Environment == domain.EnvironmentSandbox {
			continue // sandbox rows never grant in production
		}
		if r.Source == domain.EntitlementSourceTrial {
			trialEndsAt = r.PeriodEnd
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
				TrialEndsAt:   trialEndsAt,
			}, nil
		}
	}
	free := domain.FreeEntitlement()
	free.TrialEndsAt = trialEndsAt
	return free, nil
}
