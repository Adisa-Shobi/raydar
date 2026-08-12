package domain

import "time"

type NotificationType string

const (
	NotificationPush  NotificationType = "push"
	NotificationSMS   NotificationType = "sms"
	NotificationEmail NotificationType = "email"
)

type Notification struct {
	Type      NotificationType
	Recipient string
	Topic     string
	Title     string
	Body      string
	Data      map[string]string
}

type DeliveryReceipt struct {
	ReceiptID string
	Provider  string
	SentAt    time.Time
}

type DeliveryStatus struct {
	ReceiptID  string
	Status     string
	FailReason string
	UpdatedAt  time.Time
}

// Notification categories (mirror docs/notification-categories.yaml and the
// mobile NotificationCategory enum; the drift test asserts they agree).
const (
	CategoryLargeTransaction = "large_transaction"
	CategoryMonthlySpending  = "monthly_spending"
	CategoryTrial            = "trial"
	CategoryWeeklyBrief      = "weekly_brief"
	CategoryReviewNeeded     = "review_needed"
	CategoryNewTransactions  = "new_transactions"

	// Transactional categories bypass user preferences (no toggle, always send).
	CategoryTemplateLive     = "template_live"
	CategoryTemplateRejected = "template_rejected"
	CategoryUpdates          = "updates"

	// Critical categories bypass user preferences and always send.
	CategorySecurity = "security"
	CategoryAccount  = "account"
)

// Delivery channels.
const (
	ChannelPush  = "push"
	ChannelEmail = "email"
	ChannelInApp = "in_app"
)

// AllNotificationCategories is the matrix-managed category set; security/account
// and template_live bypass prefs and are intentionally excluded.
var AllNotificationCategories = []string{
	CategoryLargeTransaction,
	CategoryMonthlySpending,
	CategoryTrial,
	CategoryWeeklyBrief,
	CategoryReviewNeeded,
	CategoryNewTransactions,
}

// CategoryChannelDefaults maps categories to a fallback channel set for users
// who have no stored preference for them (instead of the standard in_app-only
// fallback). Add new "we really want you to see this" categories here.
//
// new_transactions has no mobile toggle yet, so this is its only route to users
// (see the drift test exemption). Email is off: it's a capped, event-driven
// nudge, not digest content, and there's no per-channel opt-out for it yet.
var CategoryChannelDefaults = map[string]ChannelPrefs{
	CategoryNewTransactions: {Push: true, InApp: true},
}

// CategoryBypassesPrefs reports whether a category ignores the preference matrix
// (critical and transactional categories always send on all channels).
func CategoryBypassesPrefs(category string) bool {
	return category == CategorySecurity || category == CategoryAccount || category == CategoryTemplateLive || category == CategoryTemplateRejected || category == CategoryUpdates
}

// DispatchParams is the semantic notification event a caller emits; the
// dispatcher chooses channels from the user's preferences.
type DispatchParams struct {
	UserID    string
	Category  string
	Title     string
	Body      string
	Data      map[string]string
	DedupKey  string     // empty = always distinct
	DeliverAt *time.Time // nil = send immediately; future time = hold until due
}
