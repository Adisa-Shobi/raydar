package social

import "context"

// Identity holds the claims extracted from a verified OIDC ID token.
type Identity struct {
	Subject       string
	Email         string
	EmailVerified bool
}

// Verifier exchanges an authorization code for a verified OIDC identity.
type Verifier interface {
	Verify(ctx context.Context, code string) (*Identity, error)
}

// IDTokenVerifier verifies a raw OIDC ID token without a code exchange.
// Used for Google Identity Services (web sign-in) flows.
type IDTokenVerifier interface {
	VerifyIDToken(ctx context.Context, rawIDToken string) (*Identity, error)
}
