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

// ScanResult holds the outcome of ProcessUserScan.
type ScanResult struct {
	Found int  // total message stubs found across all accounts
	Async bool // true if processing was sent to background
}
