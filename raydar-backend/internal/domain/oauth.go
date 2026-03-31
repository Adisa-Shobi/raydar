package domain

import "time"

type OAuthToken struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	Scopes       []string
	Email        string // populated from id_token during code exchange
}
