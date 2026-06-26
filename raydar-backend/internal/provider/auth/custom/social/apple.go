package social

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/golang-jwt/jwt/v5"
)

type appleVerifier struct {
	clientID     string
	teamID       string
	keyID        string
	privateKey   *ecdsa.PrivateKey
	oidcVerifier *oidc.IDTokenVerifier
	httpClient   *http.Client
	tokenURL     string
	redirectURL  string
}

func NewAppleVerifier(ctx context.Context, clientID, teamID, keyID, privateKeyPEM, redirectURL string) (*appleVerifier, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		return nil, fmt.Errorf("failed to decode apple private key PEM")
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parsing apple private key: %w", err)
	}

	ecKey, ok := key.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("apple private key is not ECDSA")
	}

	provider, err := oidc.NewProvider(ctx, "https://appleid.apple.com")
	if err != nil {
		return nil, fmt.Errorf("initialising apple oidc provider: %w", err)
	}

	return &appleVerifier{
		clientID:     clientID,
		teamID:       teamID,
		keyID:        keyID,
		privateKey:   ecKey,
		oidcVerifier: provider.Verifier(&oidc.Config{ClientID: clientID}),
		httpClient:   http.DefaultClient,
		tokenURL:     "https://appleid.apple.com/auth/token",
		redirectURL:  redirectURL,
	}, nil
}

// generateClientSecret creates a short-lived JWT used as the client_secret
// when exchanging an authorization code with Apple's token endpoint.
func (a *appleVerifier) generateClientSecret() (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer:    a.teamID,
		Subject:   a.clientID,
		Audience:  jwt.ClaimStrings{"https://appleid.apple.com"},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["kid"] = a.keyID

	return token.SignedString(a.privateKey)
}

func (a *appleVerifier) Verify(ctx context.Context, code string) (*Identity, error) {
	clientSecret, err := a.generateClientSecret()
	if err != nil {
		return nil, fmt.Errorf("generating apple client secret: %w", err)
	}

	data := url.Values{
		"client_id":     {a.clientID},
		"client_secret": {clientSecret},
		"code":          {code},
		"grant_type":    {"authorization_code"},
	}
	
	if a.redirectURL != "" {
		data.Set("redirect_uri", a.redirectURL)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("building apple token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling apple token endpoint: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading apple token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("apple token endpoint returned status %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp struct {
		IDToken      string `json:"id_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("decoding apple token response: %w", err)
	}

	idToken, err := a.oidcVerifier.Verify(ctx, tokenResp.IDToken)
	if err != nil {
		return nil, fmt.Errorf("verifying apple id token: %w", err)
	}

	// Apple may return email_verified as a string "true" or a bool true.
	var rawClaims map[string]json.RawMessage
	if err := idToken.Claims(&rawClaims); err != nil {
		return nil, fmt.Errorf("extracting apple id token claims: %w", err)
	}

	var email string
	if raw, ok := rawClaims["email"]; ok {
		if err := json.Unmarshal(raw, &email); err != nil {
			return nil, fmt.Errorf("parsing apple email claim: %w", err)
		}
	}

	emailVerified := ParseEmailVerified(rawClaims["email_verified"])

	id := &Identity{
		Subject:       idToken.Subject,
		Email:         email,
		EmailVerified: emailVerified,
	}
	if tokenResp.RefreshToken != "" {
		id.RefreshToken = &tokenResp.RefreshToken
	}
	return id, nil
}

// Revoke calls Apple's token-revocation endpoint for the given refresh token.
// Required by App Store Guideline 5.1.1(v) at account purge time.
// Best-effort: the caller should log and proceed even on failure.
func (a *appleVerifier) Revoke(ctx context.Context, refreshToken string) error {
	clientSecret, err := a.generateClientSecret()
	if err != nil {
		return fmt.Errorf("generating apple client secret for revoke: %w", err)
	}

	data := url.Values{
		"client_id":       {a.clientID},
		"client_secret":   {clientSecret},
		"token":           {refreshToken},
		"token_type_hint": {"refresh_token"},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://appleid.apple.com/auth/revoke", strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("building apple revoke request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("calling apple revoke endpoint: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("apple revoke returned status %d: %s", resp.StatusCode, body)
	}
	return nil
}

// ParseEmailVerified handles Apple's quirk where email_verified can be
// a JSON boolean (true) or a JSON string ("true").
func ParseEmailVerified(raw json.RawMessage) bool {
	if raw == nil {
		return false
	}

	var boolVal bool
	if err := json.Unmarshal(raw, &boolVal); err == nil {
		return boolVal
	}

	var strVal string
	if err := json.Unmarshal(raw, &strVal); err == nil {
		return strVal == "true"
	}

	return false
}
