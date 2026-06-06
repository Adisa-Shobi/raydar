package domain

import "time"

// Plus entitlements (#198). Rows are derived from RevenueCat's REST subscriber
// response (the source of truth), never the webhook body.

// Entitlement sources. Every RC-backed entitlement is 'paid'; a free-trial
// period is a phase of that paid subscription, surfaced via rc_period_type.
const (
	EntitlementSourcePaid = "paid"
)

// Entitlement statuses. See IsActive for which ones still grant Plus.
const (
	EntitlementStatusActive        = "active"
	EntitlementStatusCancelled     = "cancelled"
	EntitlementStatusInGracePeriod = "in_grace_period"
	EntitlementStatusBillingIssue  = "billing_issue"
	EntitlementStatusExpired       = "expired"
	EntitlementStatusRefunded      = "refunded"
)

// RevenueCat period_type values (RCSubscription.PeriodType). Only 'trial' is a
// free trial; 'intro' is paid introductory pricing, 'normal' is the full price.
const RCPeriodTypeTrial = "trial"

// Environments as reported by RevenueCat.
const (
	EnvironmentProduction = "PRODUCTION"
	EnvironmentSandbox    = "SANDBOX"
)

// PlusEntitlement is one materialized entitlement row.
type PlusEntitlement struct {
	ID                      string
	UserID                  string
	Source                  string
	Status                  string
	PeriodStart             *time.Time
	PeriodEnd               *time.Time // subscription expiry
	WillRenew               bool
	PurchaseRegion          string // snapshot from event country_code, immutable
	Store                   string
	Environment             string
	RCProductID             string
	RCEntitlementIdentifier string
	RCOriginalTransactionID string
	RCPeriodType            string // RC period_type: normal | trial | intro | prepaid
	IsFamilyShare           bool
	RefundedAt              *time.Time // durable credit-restore signal for #207
	LastEventID             string
	LastEventTimestampMs    int64
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

// IsActive reports whether this row currently grants Plus. Cancelled and dunning
// rows still grant until period_end; a nil period_end never grants.
func (e PlusEntitlement) IsActive(now time.Time) bool {
	switch e.Status {
	case EntitlementStatusExpired, EntitlementStatusRefunded:
		return false
	}
	return e.PeriodEnd != nil && e.PeriodEnd.After(now)
}

// InTrialPeriod reports whether this row is currently in its store free-trial
// phase (RC period_type 'trial'), which drives the dashboard countdown banner.
func (e PlusEntitlement) InTrialPeriod() bool {
	return e.RCPeriodType == RCPeriodTypeTrial
}

// EntitlementState is the resolver output for GET /billing/entitlements — the
// only Plus signal the app reads (never the local RC SDK).
type EntitlementState struct {
	HasPlus       bool       `json:"has_plus"`
	Source        string     `json:"source,omitempty"` // paid | credit | "" (free)
	Status        string     `json:"status,omitempty"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	InTrial       bool       `json:"in_trial"`
	WillRenew     bool       `json:"will_renew"`
	IsFamilyShare bool       `json:"is_family_share"`
	Region        string     `json:"region,omitempty"`
	// TrialStartedAt / TrialEndsAt bound the store free-trial window, set only
	// while in_trial. The client renders "X days left" from the span and the
	// depleting ring from (now-start)/(end-start) (#202).
	TrialStartedAt *time.Time `json:"trial_started_at,omitempty"`
	TrialEndsAt    *time.Time `json:"trial_ends_at,omitempty"`
}

func FreeEntitlement() EntitlementState {
	return EntitlementState{HasPlus: false}
}

// RevenueCat webhook envelope. The body is used only for idempotency, audit,
// user resolution, the sandbox gate, region snapshot, and TRANSFER routing —
// never the grant value, which is always re-fetched from the REST API.

// RevenueCat webhook event types we branch on.
const (
	RCEventTransfer           = "TRANSFER"          // fan out to transferred_from + transferred_to
	RCEventPurchaseRedeem     = "PURCHASE_REDEEMED" // treat like TRANSFER
	RCEventProductChange      = "PRODUCT_CHANGE"    // audit only, no mutation
	RCEventTest               = "TEST"              // audit only, no mutation
	RCEventSubscriptionPaused = "SUBSCRIPTION_PAUSED"
)

type RevenueCatWebhook struct {
	APIVersion string          `json:"api_version"`
	Event      RevenueCatEvent `json:"event"`
}

type RevenueCatEvent struct {
	ID                string   `json:"id"`
	Type              string   `json:"type"`
	AppUserID         string   `json:"app_user_id"`
	OriginalAppUserID string   `json:"original_app_user_id"`
	Aliases           []string `json:"aliases"`
	Environment       string   `json:"environment"`
	EventTimestampMs  int64    `json:"event_timestamp_ms"`
	CountryCode       string   `json:"country_code"`
	// TRANSFER only.
	TransferredFrom []string `json:"transferred_from"`
	TransferredTo   []string `json:"transferred_to"`
}

// CandidateAppUserIDs returns the app_user_ids to resolve, de-duplicated in
// priority order: current, original, then aliases.
func (e RevenueCatEvent) CandidateAppUserIDs() []string {
	return dedupeNonEmpty(append([]string{e.AppUserID, e.OriginalAppUserID}, e.Aliases...))
}

// AffectedAppUserIDs returns every app_user_id this event may change. TRANSFER
// and redemption move entitlement between users, so both parties are returned.
func (e RevenueCatEvent) AffectedAppUserIDs() []string {
	switch e.Type {
	case RCEventTransfer, RCEventPurchaseRedeem:
		if ids := dedupeNonEmpty(append(append([]string{}, e.TransferredFrom...), e.TransferredTo...)); len(ids) > 0 {
			return ids
		}
		return e.CandidateAppUserIDs()
	default:
		return e.CandidateAppUserIDs()
	}
}

// dedupeNonEmpty drops empty strings and duplicates, preserving first-seen order.
func dedupeNonEmpty(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	var out []string
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// RevenueCat REST API v1 subscriber response — the source of truth:
// GET {base}/subscribers/{app_user_id}.

type RCCustomerResponse struct {
	Subscriber RCSubscriber `json:"subscriber"`
}

type RCSubscriber struct {
	// identifier -> entitlement (grants only while expires_date is set and future)
	Entitlements map[string]RCEntitlement `json:"entitlements"`
	// product_id -> most-recent purchase state
	Subscriptions map[string]RCSubscription `json:"subscriptions"`
}

type RCEntitlement struct {
	ExpiresDate       *time.Time `json:"expires_date"` // nil never grants Plus
	GracePeriodExpiry *time.Time `json:"grace_period_expires_date"`
	ProductIdentifier string     `json:"product_identifier"`
	PurchaseDate      *time.Time `json:"purchase_date"`
}

type RCSubscription struct {
	ExpiresDate             *time.Time `json:"expires_date"`
	PurchaseDate            *time.Time `json:"purchase_date"`
	OriginalPurchaseDate    *time.Time `json:"original_purchase_date"`
	Store                   string     `json:"store"`
	IsSandbox               bool       `json:"is_sandbox"`
	PeriodType              string     `json:"period_type"` // normal | trial | intro | prepaid
	UnsubscribeDetectedAt   *time.Time `json:"unsubscribe_detected_at"`
	BillingIssuesDetectedAt *time.Time `json:"billing_issues_detected_at"`
	GracePeriodExpiry       *time.Time `json:"grace_period_expires_date"`
	RefundedAt              *time.Time `json:"refunded_at"` // authoritative refund signal
	StoreTransactionID      string     `json:"store_transaction_id"`
	OwnershipType           string     `json:"ownership_type"` // PURCHASED | FAMILY_SHARED
}

func (s RCSubscription) IsFamilyShared() bool {
	return s.OwnershipType == "FAMILY_SHARED"
}
