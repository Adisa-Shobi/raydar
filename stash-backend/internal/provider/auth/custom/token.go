package custom

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// TokenStore abstracts the backing store for token revocation (Redis in production).
type TokenStore interface {
	// SetRevoked marks a jti as revoked with a TTL.
	SetRevoked(ctx context.Context, jti string, ttl time.Duration) error
	// IsRevoked returns true if the jti has been revoked.
	IsRevoked(ctx context.Context, jti string) (bool, error)
	// RevokeAllForUser revokes all active tokens for a user.
	RevokeAllForUser(ctx context.Context, userID string, ttl time.Duration) error
	// IsUserRevoked returns true if a blanket revocation exists for the user
	// issued before the given time.
	IsUserRevoked(ctx context.Context, userID string, issuedAt time.Time) (bool, error)
}

type TokenManagerConfig struct {
	PrivateKeyPEM string
	PublicKeyPEM  string
	Issuer        string
	Audience      string
	AccessExpiry  time.Duration
	NowFunc       func() time.Time // defaults to time.Now; override in tests
}

type TokenManager struct {
	privateKey *ecdsa.PrivateKey
	publicKey  *ecdsa.PublicKey
	issuer     string
	audience   string
	expiry     time.Duration
	store      TokenStore
	now        func() time.Time
}

func NewTokenManager(cfg TokenManagerConfig, store TokenStore) (*TokenManager, error) {
	priv, err := parseECPrivateKey(cfg.PrivateKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("parsing private key: %w", err)
	}

	pub, err := parseECPublicKey(cfg.PublicKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("parsing public key: %w", err)
	}

	nowFn := cfg.NowFunc
	if nowFn == nil {
		nowFn = time.Now
	}

	return &TokenManager{
		privateKey: priv,
		publicKey:  pub,
		issuer:     cfg.Issuer,
		audience:   cfg.Audience,
		expiry:     cfg.AccessExpiry,
		store:      store,
		now:        nowFn,
	}, nil
}

func (tm *TokenManager) Issue(ctx context.Context, userID string) (string, time.Time, error) {
	_ = ctx
	now := tm.now()
	exp := now.Add(tm.expiry)
	jti := uuid.New().String()

	claims := jwt.RegisteredClaims{
		Issuer:    tm.issuer,
		Audience:  jwt.ClaimStrings{tm.audience},
		Subject:   userID,
		ID:        jti,
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(exp),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	signed, err := token.SignedString(tm.privateKey)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("signing token: %w", err)
	}

	return signed, exp, nil
}

// Validate parses and validates a JWT, checking the algorithm whitelist,
// all mandatory claims, and revocation status.
func (tm *TokenManager) Validate(ctx context.Context, tokenStr string) (*jwt.RegisteredClaims, error) {
	claims := &jwt.RegisteredClaims{}

	token, err := jwt.ParseWithClaims(tokenStr, claims,
		func(_ *jwt.Token) (any, error) { return tm.publicKey, nil },
		jwt.WithValidMethods([]string{"ES256"}),
		jwt.WithIssuer(tm.issuer),
		jwt.WithAudience(tm.audience),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(tm.now),
	)
	if err != nil {
		return nil, fmt.Errorf("parsing token: %w", err)
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	if claims.ID == "" {
		return nil, fmt.Errorf("missing jti claim")
	}
	if claims.Subject == "" {
		return nil, fmt.Errorf("missing sub claim")
	}

	revoked, err := tm.store.IsRevoked(ctx, claims.ID)
	if err != nil {
		return nil, fmt.Errorf("checking revocation: %w", err)
	}
	if revoked {
		return nil, fmt.Errorf("token has been revoked")
	}

	if claims.IssuedAt != nil {
		userRevoked, err := tm.store.IsUserRevoked(ctx, claims.Subject, claims.IssuedAt.Time)
		if err != nil {
			return nil, fmt.Errorf("checking user revocation: %w", err)
		}
		if userRevoked {
			return nil, fmt.Errorf("token has been revoked")
		}
	}

	return claims, nil
}

func (tm *TokenManager) Revoke(ctx context.Context, tokenStr string) error {
	claims := &jwt.RegisteredClaims{}

	// Parse without full validation — the token may already be expired but we
	// still want to extract the jti to revoke it.
	_, _, err := jwt.NewParser(
		jwt.WithValidMethods([]string{"ES256"}),
	).ParseUnverified(tokenStr, claims)
	if err != nil {
		return fmt.Errorf("parsing token for revocation: %w", err)
	}

	if claims.ID == "" {
		return fmt.Errorf("missing jti claim")
	}

	ttl := tm.expiry
	if claims.ExpiresAt != nil {
		remaining := claims.ExpiresAt.Sub(tm.now())
		if remaining > 0 {
			ttl = remaining
		} else {
			return nil
		}
	}

	return tm.store.SetRevoked(ctx, claims.ID, ttl)
}

func (tm *TokenManager) RevokeAllForUser(ctx context.Context, userID string) error {
	return tm.store.RevokeAllForUser(ctx, userID, tm.expiry)
}

func parseECPrivateKey(pemStr string) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}

	key, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		parsed, pkcsErr := x509.ParsePKCS8PrivateKey(block.Bytes)
		if pkcsErr != nil {
			return nil, fmt.Errorf("parsing EC private key: %w", err)
		}
		ecKey, ok := parsed.(*ecdsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("PKCS8 key is not ECDSA")
		}
		return ecKey, nil
	}

	return key, nil
}

func parseECPublicKey(pemStr string) (*ecdsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parsing public key: %w", err)
	}

	ecKey, ok := pub.(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("key is not ECDSA")
	}

	return ecKey, nil
}
