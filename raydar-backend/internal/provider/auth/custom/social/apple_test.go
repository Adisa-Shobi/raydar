package social

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestAppleClientSecretGeneration(t *testing.T) {
	// Generate a test ES256 key pair.
	privKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generating key: %v", err)
	}

	privDER, err := x509.MarshalPKCS8PrivateKey(privKey)
	if err != nil {
		t.Fatalf("marshalling PKCS8 key: %v", err)
	}
	privPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privDER})

	v := &appleVerifier{
		clientID:   "com.example.app",
		teamID:     "TEAMID123",
		keyID:      "KEYID456",
		privateKey: privKey,
	}

	secret, err := v.generateClientSecret()
	if err != nil {
		t.Fatalf("generateClientSecret: %v", err)
	}

	// Parse the JWT without verification to inspect claims and headers.
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	token, _, err := parser.ParseUnverified(secret, &jwt.RegisteredClaims{})
	if err != nil {
		t.Fatalf("parsing client secret JWT: %v", err)
	}

	// Verify header.
	if token.Method.Alg() != "ES256" {
		t.Errorf("alg = %q, want ES256", token.Method.Alg())
	}
	kid, ok := token.Header["kid"]
	if !ok || kid != "KEYID456" {
		t.Errorf("kid = %v, want KEYID456", kid)
	}

	// Verify claims.
	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok {
		t.Fatal("could not cast claims")
	}
	if claims.Issuer != "TEAMID123" {
		t.Errorf("iss = %q, want TEAMID123", claims.Issuer)
	}
	if claims.Subject != "com.example.app" {
		t.Errorf("sub = %q, want com.example.app", claims.Subject)
	}
	if len(claims.Audience) == 0 || claims.Audience[0] != "https://appleid.apple.com" {
		t.Errorf("aud = %v, want [https://appleid.apple.com]", claims.Audience)
	}
	if claims.ExpiresAt == nil {
		t.Fatal("exp should be set")
	}
	// Expiry should be ~5 minutes from now.
	expDelta := time.Until(claims.ExpiresAt.Time)
	if expDelta < 4*time.Minute || expDelta > 6*time.Minute {
		t.Errorf("exp delta = %v, want ~5m", expDelta)
	}

	// Verify the signature with the public key.
	_, err = jwt.Parse(secret, func(_ *jwt.Token) (interface{}, error) {
		return &privKey.PublicKey, nil
	})
	if err != nil {
		t.Fatalf("signature verification failed: %v", err)
	}

	_ = privPEM // ensure the PEM encoding works (used by NewAppleVerifier)
}
