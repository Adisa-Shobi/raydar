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
	Body       string
	ReceivedAt time.Time
	InternalID string
}

type PushNotification struct {
	EmailAddress string
	HistoryID    uint64
}
