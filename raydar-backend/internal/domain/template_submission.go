package domain

import "time"

// TemplateSubmission moves through awaiting_forward → redacted_preview →
// pending → approved | rejected.
type TemplateSubmission struct {
	ID              string
	UserID          string
	BankName        string
	Country         string  // ISO 3166-1 alpha-2 (legacy; kept for existing rows)
	BankEmail       *string // populated when the forwarded email is attached
	TransactionType string  // "debit" | "credit" | "reversal" — declared at intent time
	Status          string
	Token           string
	TokenExpiresAt  time.Time
	SubmittedAt     time.Time
	ReviewedBy      *string // admin_users.id
	ReviewedAt      *time.Time
	RejectionReason *string
	ReviewedByEmail *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Emails          []TemplateSubmissionEmail
}

type TemplateSubmissionEmail struct {
	ID                string
	SubmissionID      string
	Subject           string
	Body              string // redacted
	BankEmail         string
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
	BankName        string
	Country         string
	TransactionType string // "debit" | "credit" | "reversal"
}

// Must stay aligned with the CHECK constraint in migration 000003.
const (
	SubmissionStatusAwaitingForward = "awaiting_forward"
	SubmissionStatusRedactedPreview = "redacted_preview"
	SubmissionStatusPending         = "pending"
	SubmissionStatusApproved        = "approved"
	SubmissionStatusRejected        = "rejected"
)

// RouteMySubmissions is the mobile deep-link route for the My Submissions
// screen, embedded in approval/rejection notification payloads.
const RouteMySubmissions = "/settings/submissions"
