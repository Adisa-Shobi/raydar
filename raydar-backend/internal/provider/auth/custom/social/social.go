package social

import "context"

// Identity holds the claims extracted from a verified OIDC ID token.
type Identity struct {
	Subject       string
	Name          string
	Email         string
	EmailVerified bool
	// RefreshToken is set only by Apple's auth-code exchange; nil for all other
	// providers. Used to revoke Apple access at account purge (App Store 5.1.1(v)).
	RefreshToken *string
}

// Verifier exchanges an authorization code for a verified OIDC identity.
type Verifier interface {
	Verify(ctx context.Context, code, idToken string) (*Identity, error)
}

// IDTokenVerifier verifies a raw OIDC ID token without a code exchange.
// Used for Google Identity Services (web sign-in) flows.
type IDTokenVerifier interface {
	VerifyIDToken(ctx context.Context, rawIDToken string) (*Identity, error)
}

// Revoker revokes a previously issued refresh token with the social provider.
// Used for Apple Sign In revocation at account purge (App Store 5.1.1(v)).
type Revoker interface {
	Revoke(ctx context.Context, refreshToken string) error
}
