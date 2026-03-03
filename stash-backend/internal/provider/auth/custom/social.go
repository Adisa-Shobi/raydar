package custom

import "context"

// SocialIdentity holds the claims extracted from a verified OIDC ID token.
type SocialIdentity struct {
	Subject       string
	Email         string
	EmailVerified bool
}

// socialVerifier exchanges an authorization code for a verified OIDC identity.
type socialVerifier interface {
	Verify(ctx context.Context, code string) (*SocialIdentity, error)
}
