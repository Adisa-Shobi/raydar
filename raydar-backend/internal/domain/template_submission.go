package domain

import "time"

// TemplateSubmission moves through awaiting_forward → redacted_preview →
// pending → approved | rejected.
type TemplateSubmission struct {
	ID             string
	UserID         string
	BankName       string
	Country        string // ISO 3166-1 alpha-2
	Status         string
	Token          string
	TokenExpiresAt time.Time
	SubmittedAt    time.Time
	ReviewedBy     *string // admin_users.id; FK added in #206.
	ReviewedAt     *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Emails         []TemplateSubmissionEmail
}

type TemplateSubmissionEmail struct {
	ID                string
	SubmissionID      string
	Subject           string
	Body              string // redacted
	SenderEmail       string
	ReceivedAt        *time.Time
	RedactionMetadata RedactionMetadata
	CreatedAt         time.Time
}

// RedactionMetadata records which rules fired during redaction.
type RedactionMetadata struct {
	Counts map[string]int `json:"counts"`
	Rules  []string       `json:"rules"`
}

type CreateIntentParams struct {
	BankName string
	Country  string
}

// Must stay aligned with the CHECK constraint in migration 000003.
const (
	SubmissionStatusAwaitingForward = "awaiting_forward"
	SubmissionStatusRedactedPreview = "redacted_preview"
	SubmissionStatusPending         = "pending"
	SubmissionStatusApproved        = "approved"
	SubmissionStatusRejected        = "rejected"
)
