package domain

import "time"

type SenderConfiguration struct {
	ID              string
	UserID          string
	ProviderName    string
	EmailProvider   string
	EmailPattern    string
	IsActive        bool
	TemplateID      *string
	TemplateVersion *int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
