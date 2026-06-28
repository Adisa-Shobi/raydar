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
	clientIDs    []string
	teamID       string
	keyID        string
	privateKey   *ecdsa.PrivateKey
	oidcVerifier *oidc.IDTokenVerifier
	httpClient   *http.Client
	tokenURL     string
	redirectURL  string
}

func NewAppleVerifier(ctx context.Context, clientIDs []string, teamID, keyID, privateKeyPEM, redirectURL string) (*appleVerifier, error) {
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
		clientIDs:    clientIDs,
		teamID:       teamID,
		keyID:        keyID,
		privateKey:   ecKey,
		oidcVerifier: provider.Verifier(&oidc.Config{SkipClientIDCheck: true}),
		httpClient:   http.DefaultClient,
		tokenURL:     "https://appleid.apple.com/auth/token",
		redirectURL:  redirectURL,
	}, nil
}

// generateClientSecret creates a short-lived JWT used as the client_secret
// when exchanging an authorization code with Apple's token endpoint.
func (a *appleVerifier) generateClientSecret(clientID string) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer:    a.teamID,
		Subject:   clientID,
		Audience:  jwt.ClaimStrings{"https://appleid.apple.com"},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["kid"] = a.keyID

	return token.SignedString(a.privateKey)
}

func (a *appleVerifier) Verify(ctx context.Context, code, idToken string) (*Identity, error) {
	var targetClientID string
	if len(a.clientIDs) > 0 {
		targetClientID = a.clientIDs[0]
	}

	if idToken != "" {
		parser := new(jwt.Parser)
		token, _, err := parser.ParseUnverified(idToken, jwt.MapClaims{})
		if err != nil {
			return nil, fmt.Errorf("parsing unverified apple id token: %w", err)
		}
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if aud, ok := claims["aud"].(string); ok {
				for _, id := range a.clientIDs {
					if id == aud {
						targetClientID = aud
						break
					}
				}
			}
		}
	}

	if targetClientID == "" {
		return nil, fmt.Errorf("no valid apple client ID available")
	}

	clientSecret, err := a.generateClientSecret(targetClientID)
	if err != nil {
		return nil, fmt.Errorf("generating apple client secret: %w", err)
	}

	data := url.Values{
		"client_id":     {targetClientID},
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

	verifiedToken, err := a.oidcVerifier.Verify(ctx, tokenResp.IDToken)
	if err != nil {
		return nil, fmt.Errorf("verifying apple id token: %w", err)
	}

	validAudience := false
	for _, aud := range verifiedToken.Audience {
		if aud == targetClientID {
			validAudience = true
			break
		}
	}
	if !validAudience {
		return nil, fmt.Errorf("apple token audience invalid: expected %s, got %v", targetClientID, verifiedToken.Audience)
	}

	// Apple may return email_verified as a string "true" or a bool true.
	var rawClaims map[string]json.RawMessage
	if err := verifiedToken.Claims(&rawClaims); err != nil {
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
		Subject:       verifiedToken.Subject,
		Name:          "",
		Email:         email,
		EmailVerified: emailVerified,
	}
	if tokenResp.RefreshToken != "" {
		encodedToken := targetClientID + ":" + tokenResp.RefreshToken
		id.RefreshToken = &encodedToken
	}
	return id, nil
}

// Revoke calls Apple's token-revocation endpoint for the given refresh token.
// Required by App Store Guideline 5.1.1(v) at account purge time.
// Best-effort: the caller should log and proceed even on failure.
func (a *appleVerifier) Revoke(ctx context.Context, refreshToken string) error {
	parts := strings.SplitN(refreshToken, ":", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid apple refresh token format")
	}
	targetClientID := parts[0]
	actualToken := parts[1]

	supported := false
	for _, id := range a.clientIDs {
		if id == targetClientID {
			supported = true
			break
		}
	}
	if !supported {
		return fmt.Errorf("unsupported apple client id in refresh token: %s", targetClientID)
	}

	return a.revokeForClient(ctx, actualToken, targetClientID)
}

func (a *appleVerifier) revokeForClient(ctx context.Context, refreshToken, clientID string) error {
	clientSecret, err := a.generateClientSecret(clientID)
	if err != nil {
		return fmt.Errorf("generating apple client secret for revoke: %w", err)
	}

	data := url.Values{
		"client_id":       {clientID},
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
