package ingestion

// Job represents a unit of work for the email ingestion worker.
// The webhook enqueues jobs with just the email address and provider.
// The worker resolves the user and fetches messages.
type Job struct {
	ProviderName string `json:"provider_name"`
	EmailAddress string `json:"email_address"`
}
