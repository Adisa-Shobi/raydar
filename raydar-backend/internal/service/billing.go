package service

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
	mailerPkg "github.com/shobi/raydar-backend/internal/mailer"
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

// TrialEmailDispatcher is satisfied by *NotificationService. Extracted as an
// interface so BillingService does not import the service package (cycle) and
// tests can inject a fake.
type TrialEmailDispatcher interface {
	Dispatch(ctx context.Context, p domain.DispatchParams) error
	CancelCategoryDeliveries(ctx context.Context, userID, category string) (int, error)
}

// BillingService is the Plus subscription spine (#198): it enqueues RevenueCat
// webhooks, processes them by re-syncing entitlement state from RC's REST API
// (the source of truth), and resolves a user's effective Plus state.
type BillingService struct {
	entRepo         plusentitlement.Repository
	eventRepo       billingwebhookevent.Repository
	userRepo        UserFinder
	rcClient        revenuecat.Client
	cfg             config.RevenueCatConfig
	pool            *pgxpool.Pool
	notifDispatcher TrialEmailDispatcher // nil → trial email scheduling is skipped
	logger          *slog.Logger
}

func NewBillingService(
	entRepo plusentitlement.Repository,
	eventRepo billingwebhookevent.Repository,
	userRepo UserFinder,
	rcClient revenuecat.Client,
	cfg config.RevenueCatConfig,
	pool *pgxpool.Pool,
	notifDispatcher TrialEmailDispatcher,
	logger *slog.Logger,
) *BillingService {
	return &BillingService{
		entRepo:         entRepo,
		eventRepo:       eventRepo,
		userRepo:        userRepo,
		rcClient:        rcClient,
		cfg:             cfg,
		pool:            pool,
		notifDispatcher: notifDispatcher,
		logger:          logger,
	}
}

func (s *BillingService) runAsUserIfPool(ctx context.Context, userID string, fn func(context.Context) error) error {
	return rls.RunAsUserIfPool(ctx, s.pool, userID, fn)
}

func (s *BillingService) runAsAdmin(ctx context.Context, fn func(context.Context) error) error {
	return rls.RunAsAdmin(ctx, s.pool, fn)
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
	return s.runAsAdmin(ctx, func(ctx context.Context) error {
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
	err := s.runAsAdmin(ctx, func(ctx context.Context) error {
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
		backoff := workerInitialBackoff << (retry - 1)
		if backoff > workerMaxBackoff || backoff <= 0 { // <= 0 catches shift overflow
			backoff = workerMaxBackoff
		}
		t := time.Now().UTC().Add(backoff)
		next = &t
	} else {
		s.logger.ErrorContext(ctx, "billing: event hit DLQ",
			"rc_event_id", e.RCEventID, "event_type", e.EventType, "retries", retry,
			"retryable", !nonRetryable, "error", cause)
	}
	if err := s.runAsAdmin(ctx, func(ctx context.Context) error {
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
	err := s.runAsAdmin(ctx, func(ctx context.Context) error {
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

	// Before terminating, check if the existing row was in trial so we know
	// whether to dispatch the ended email after the write. Must run as admin:
	// plus_entitlements has FORCE RLS and the billing worker context carries no
	// user-scoped GUC, so a plain GetByUser returns zero rows.
	var prevTrialEndDate string
	var prevTrialEndUnix int64
	if decision.upsert == nil && s.notifDispatcher != nil {
		_ = s.runAsAdmin(ctx, func(ctx context.Context) error {
			rows, err := s.entRepo.GetByUser(ctx, userID)
			if err != nil {
				return nil // best-effort; missed ended email is preferable to a hard error
			}
			for _, r := range rows {
				// IsActive: lapsed trial rows linger, never terminated on expiry.
				if !r.InTrialPeriod() || !r.IsActive(now) {
					continue
				}
				// Paid beats trial, matching ResolveEntitlement.
				if prevTrialEndDate != "" && r.Source != domain.EntitlementSourcePaid {
					continue
				}
				prevTrialEndDate = r.PeriodEnd.Format("January 2")
				prevTrialEndUnix = r.PeriodEnd.Unix()
			}
			return nil
		})
	}

	if err := s.writeAsUser(ctx, userID, func(ctx context.Context) error {
		if decision.upsert != nil {
			decision.upsert.UserID = userID
			_, err := s.entRepo.Upsert(ctx, *decision.upsert)
			return err
		}
		return s.entRepo.Terminate(ctx, userID, eventTSms, decision.termStatus, eventID, decision.refundedAt)
	}); err != nil {
		return err
	}

	// Schedule or cancel trial lifecycle emails after a successful write.
	// Note: scheduling happens outside the write transaction (the advisory lock has
	// already released). A concurrent cancel webhook racing with this insert could
	// leave stale jobs scheduled; full atomicity would require River's InsertTx inside
	// writeAsUser. For RC's sequential-per-user webhook delivery this race is negligible.
	// Cancel first on the trial branch too: if the trial period changed (e.g. RC
	// corrects the expiry), old jobs with stale TrialEndDate are replaced cleanly.
	if decision.upsert != nil && decision.upsert.PeriodType == domain.RCPeriodTypeTrial {
		if err := s.cancelPendingTrialEmails(ctx, userID); err != nil {
			// Cancel failed; skip reschedule to avoid duplicates. Already logged inside.
			return nil
		}
		s.scheduleTrialEmails(ctx, userID, decision.upsert.PeriodStart, decision.upsert.PeriodEnd, false)
	} else {
		// On the terminate path, cancel failures are logged but don't block the
		// ended email — the trial DID end, so the user should still be notified.
		// Zombie lifecycle emails (halfway, threedays) are rare: they require both
		// a DB failure here AND the rows to become due before the next successful sync.
		if err := s.cancelPendingTrialEmails(ctx, userID); err != nil {
			s.logger.WarnContext(ctx, "trial emails: cancel failed on terminate path; ended email still dispatched",
				"user_id", userID, "error", err)
		}
		if prevTrialEndDate != "" {
			s.scheduleTrialEndedEmail(ctx, userID, prevTrialEndDate, prevTrialEndUnix)
		}
	}
	return nil
}

// trialThreeDayWarning is how far before trial end the 3-day email is scheduled.
const trialThreeDayWarning = 72 * time.Hour

// scheduleTrialEmails writes trial lifecycle rows to the notification outbox.
// Callers must cancel pending rows first. serverGranted selects card-less copy
// and pre-schedules ended. Best-effort: dispatch failures are logged only.
func (s *BillingService) scheduleTrialEmails(ctx context.Context, userID string, periodStart, periodEnd *time.Time, serverGranted bool) {
	if s.notifDispatcher == nil {
		return
	}
	if periodStart == nil || periodEnd == nil {
		s.logger.WarnContext(ctx, "trial emails: skipping — period bounds missing", "user_id", userID)
		return
	}

	now := time.Now().UTC()
	start := *periodStart
	end := *periodEnd
	trialEndDate := end.Format("January 2")

	welcomeAt := start
	if welcomeAt.Before(now) {
		welcomeAt = now
	}
	halfwayAt := start.Add(end.Sub(start) / 2)
	threeDaysBeforeAt := end.Add(-trialThreeDayWarning)

	sends := []struct {
		emailType string
		at        time.Time
	}{
		{mailerPkg.TrialTypeWelcome, welcomeAt},
		{mailerPkg.TrialTypeHalfway, halfwayAt},
		{mailerPkg.TrialTypeThreeDays, threeDaysBeforeAt},
	}
	// Store trials dispatch ended off the terminate webhook; card-less has no
	// such event, so pre-schedule it.
	if serverGranted {
		sends = append(sends, struct {
			emailType string
			at        time.Time
		}{mailerPkg.TrialTypeEnded, end})
	}

	var scheduled []string
	for _, j := range sends {
		// Skip if the scheduled time is at or after trial end — the email would
		// arrive after expiry and make no sense. Ended is exempt: it's meant to
		// land exactly at end.
		// Also skip the 3-day email for trials shorter than 3 days: clamping
		// threeDaysBeforeAt to now would send an inaccurate "3 days left" message
		// when less time actually remains.
		if (j.emailType != mailerPkg.TrialTypeEnded && !j.at.Before(end)) ||
			(j.emailType == mailerPkg.TrialTypeThreeDays && threeDaysBeforeAt.Before(start)) {
			s.logger.InfoContext(ctx, "trial emails: skipping email outside trial window",
				"user_id", userID, "email_type", j.emailType)
			continue
		}
		at := j.at
		if at.Before(now) {
			at = now
		}
		// Nil DeliverAt = immediately claimable (triggers NOTIFY wakeup).
		// Non-nil = held until deliver_at passes (ticker picks it up).
		var deliverAt *time.Time
		if at.After(now) {
			deliverAt = &at
		}
		title := trialEmailTitle(j.emailType)
		body := trialNotifBody(j.emailType, trialEndDate, serverGranted)
		// Dedup key scoped to period end so a re-grant after cancellation creates
		// fresh rows rather than silently hitting the already-consumed key.
		dedupKey := fmt.Sprintf("trial:%s:%s:%d", j.emailType, userID, end.Unix())
		// Cancelling a delivery leaves the key consumed; namespace so
		// scheduleTrialEndedEmail still fires after a cancel.
		if serverGranted && j.emailType == mailerPkg.TrialTypeEnded {
			dedupKey += ":sched"
		}
		if err := s.notifDispatcher.Dispatch(ctx, domain.DispatchParams{
			UserID:    userID,
			Category:  domain.CategoryTrial,
			Title:     title,
			Body:      body,
			DeliverAt: deliverAt,
			Data: map[string]string{
				"email_type":     j.emailType,
				"trial_end_date": trialEndDate,
				"annual_price":   s.cfg.PlusAnnualPrice,
				"monthly_price":  s.cfg.PlusMonthlyPrice,
				"server_granted": strconv.FormatBool(serverGranted),
			},
			DedupKey: dedupKey,
		}); err != nil {
			s.logger.WarnContext(ctx, "trial emails: dispatch failed",
				"user_id", userID, "email_type", j.emailType, "error", err)
		} else {
			scheduled = append(scheduled, j.emailType)
		}
	}

	s.logger.InfoContext(ctx, "trial emails scheduled",
		"user_id", userID, "emails", scheduled,
		"welcome_at", welcomeAt,
		"halfway_at", halfwayAt,
		"three_days_before_at", threeDaysBeforeAt,
		"ended_at", end)
}

// cancelPendingTrialEmails cancels future-dated queued trial delivery rows for userID.
// Called when the user leaves trial (converts, expires, cancels, etc.).
// Returns an error so callers on the trial branch can skip reschedule on failure.
func (s *BillingService) cancelPendingTrialEmails(ctx context.Context, userID string) error {
	if s.notifDispatcher == nil {
		return nil
	}
	n, err := s.notifDispatcher.CancelCategoryDeliveries(ctx, userID, domain.CategoryTrial)
	if err != nil {
		s.logger.WarnContext(ctx, "trial emails: cancel failed", "user_id", userID, "error", err)
		return err
	}
	if n > 0 {
		s.logger.InfoContext(ctx, "pending trial emails cancelled", "user_id", userID, "count", n)
	}
	return nil
}

// scheduleTrialEndedEmail dispatches the ended email immediately (deliver_at=nil)
// so the NOTIFY trigger fires and the worker processes it without waiting for the
// next tick. Called when a terminate write lands on a row that was in trial.
func (s *BillingService) scheduleTrialEndedEmail(ctx context.Context, userID, trialEndDate string, periodEndUnix int64) {
	if s.notifDispatcher == nil {
		return
	}
	if err := s.notifDispatcher.Dispatch(ctx, domain.DispatchParams{
		UserID:   userID,
		Category: domain.CategoryTrial,
		Title:    trialEmailTitle(mailerPkg.TrialTypeEnded),
		Body:     trialNotifBody(mailerPkg.TrialTypeEnded, trialEndDate, false),
		Data: map[string]string{
			"email_type":     mailerPkg.TrialTypeEnded,
			"trial_end_date": trialEndDate,
			"annual_price":   s.cfg.PlusAnnualPrice,
			"monthly_price":  s.cfg.PlusMonthlyPrice,
		},
		// Dedup key uses the unix timestamp (not the display date string) so a
		// re-granted trial that ends on the same calendar day in a different year
		// produces a distinct key and the ended email is sent again.
		DedupKey: fmt.Sprintf("trial:%s:%s:%d", mailerPkg.TrialTypeEnded, userID, periodEndUnix),
	}); err != nil {
		s.logger.WarnContext(ctx, "trial emails: ended dispatch failed", "user_id", userID, "error", err)
	}
}

func trialEmailTitle(emailType string) string {
	return mailerPkg.TrialEmailSubject(emailType)
}

func trialNotifBody(emailType, trialEndDate string, serverGranted bool) string {
	switch emailType {
	case mailerPkg.TrialTypeWelcome:
		return fmt.Sprintf("Your Raydar Plus trial is now active. It ends on %s.", trialEndDate)
	case mailerPkg.TrialTypeHalfway:
		return "Plus has been working in the background — sorting transactions, watching for subscriptions, keeping an eye on your budgets."
	case mailerPkg.TrialTypeThreeDays:
		if serverGranted {
			return fmt.Sprintf("Your trial ends on %s. Upgrade before then to keep everything unlocked.", trialEndDate)
		}
		return fmt.Sprintf("Your trial ends on %s. You'll be charged automatically unless you cancel before then in your App Store or Google Play subscription settings.", trialEndDate)
	case mailerPkg.TrialTypeEnded:
		return "Your trial has ended and Raydar is back on Free. Your data is still here whenever you're ready."
	default:
		return ""
	}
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
		PeriodType:              srec.PeriodType,
		IsFamilyShare:           srec.IsFamilyShared(),
		RefundedAt:              srec.RefundedAt,
		LastEventID:             eventID,
		LastEventTimestampMs:    eventTSms,
	}}
}

func (s *BillingService) markProcessed(ctx context.Context, rcEventID string) error {
	return s.runAsAdmin(ctx, func(ctx context.Context) error {
		return s.eventRepo.MarkProcessed(ctx, rcEventID)
	})
}

func (s *BillingService) markStatus(ctx context.Context, rcEventID, status, errMsg string) error {
	var msg *string
	if errMsg != "" {
		msg = &errMsg
	}
	return s.runAsAdmin(ctx, func(ctx context.Context) error {
		return s.eventRepo.MarkStatus(ctx, rcEventID, status, msg)
	})
}

// DefaultTrialDuration is the fallback when PLUS_TRIAL_DURATION is unset or non-positive.
const DefaultTrialDuration = 30 * 24 * time.Hour

func (s *BillingService) trialDuration() time.Duration {
	if s.cfg.PlusTrialDuration <= 0 {
		return DefaultTrialDuration
	}
	return s.cfg.PlusTrialDuration
}

// GrantTrial starts the card-less trial. Insert-once: safe to call on every
// email connect without extending or re-granting the window.
func (s *BillingService) GrantTrial(ctx context.Context, userID string) error {
	now := time.Now().UTC()
	end := now.Add(s.trialDuration())
	var granted bool
	err := s.writeAsUser(ctx, userID, func(ctx context.Context) error {
		var err error
		granted, err = s.entRepo.GrantTrial(ctx, userID, s.cfg.ExpectedEnvironment, now, end)
		return err
	})
	if err != nil {
		return err
	}
	if granted {
		s.scheduleTrialEmails(ctx, userID, &now, &end, true)
	}
	return nil
}

// ResolveEntitlement collapses a user's rows into one state. An active paid
// row beats an active trial row.
func (s *BillingService) ResolveEntitlement(ctx context.Context, userID string) (domain.EntitlementState, error) {
	// Explicit userID, not rls.Do, since callers include the billing worker
	// (no request-scoped principal on ctx) as well as HTTP handlers.
	var rows []domain.PlusEntitlement
	err := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		var err error
		rows, err = s.entRepo.GetByUser(ctx, userID)
		return err
	})
	if err != nil {
		return domain.EntitlementState{}, err
	}
	now := time.Now().UTC()
	prodOnly := s.cfg.ExpectedEnvironment == domain.EnvironmentProduction

	var best *domain.PlusEntitlement
	for i, r := range rows {
		if prodOnly && r.Environment == domain.EnvironmentSandbox {
			continue // sandbox rows never grant in production
		}
		if !r.IsActive(now) {
			continue
		}
		if best == nil || r.Source == domain.EntitlementSourcePaid {
			best = &rows[i]
		}
	}

	if best != nil {
		r := *best
		state := domain.EntitlementState{
			HasPlus:       true,
			Source:        r.Source,
			Status:        r.Status,
			ExpiresAt:     r.PeriodEnd,
			InTrial:       r.InTrialPeriod(),
			WillRenew:     r.WillRenew,
			IsFamilyShare: r.IsFamilyShare,
			Region:        r.PurchaseRegion,
		}
		// Only bound the trial window while actually in trial; the dashboard
		// countdown reads (now-start)/(end-start) from these.
		if state.InTrial {
			state.TrialStartedAt = r.PeriodStart
			state.TrialEndsAt = r.PeriodEnd
		}
		return state, nil
	}
	return domain.FreeEntitlement(), nil
}
