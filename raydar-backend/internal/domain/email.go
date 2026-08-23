package domain

import "time"

type EmailSubscription struct {
	SubscriptionID string
	ExpiresAt      time.Time
}

type EmailMessage struct {
	MessageID  string
	From       string
	Subject    string
	Body       string // text/plain (back-filled with html when only html is present)
	BodyHTML   string // text/html; empty when the email had no HTML part
	ReceivedAt time.Time
	InternalID string
	// BulkReason names the header/label that marked this message as bulk mail
	// ("list-id", "category:promotions"); empty when none did. The reason,
	// not a bool, so a sender that goes dark is diagnosable.
	BulkReason string
}

// MaxEmailPayloadBytes defines the maximum allowed size for an incoming email payload (1MB).
// Emails exceeding this size are dropped to prevent memory exhaustion and HTML parser abuse.
const MaxEmailPayloadBytes = 1 * 1024 * 1024

type PushNotification struct {
	EmailAddress string
	HistoryID    uint64
}

// ProcessOptions allows callers to override default processing behaviour.
type ProcessOptions struct {
	AfterEpoch  int64 // override the lookback; 0 = use default (lastSync / start-of-day)
	MaxMessages int   // override maxMessagesPerFetch; 0 = use default (20)
}

// SenderCandidate is one address surfaced by sender discovery: who emails
// this user, ranked by frequency. Not a claim about what the email is about —
// discovery reads only From headers, never content.
type SenderCandidate struct {
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Count       int    `json:"count"`
	// TemplateID is set when Email matches a known parsing template, so the
	// picker can flag it "covered" and import it template-backed.
	TemplateID *string `json:"template_id,omitempty"`
}
