package social

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"io"
	"net/http"
	"strings"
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
		clientIDs:  []string{"com.example.app"},
		teamID:     "TEAMID123",
		keyID:      "KEYID456",
		privateKey: privKey,
	}

	secret, err := v.generateClientSecret("com.example.app")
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


// type roundTripFunc func(req *http.Request) *http.Response
type roundTripFunc func(req *http.Request) *http.Response
func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req), nil
}

func TestAppleVerify_FastFail(t *testing.T) {
	// Setup simple verifier without actual keys since we are only testing parse failure
	v := &appleVerifier{
		clientIDs: []string{"com.example.app"},
	}
	
	ctx := context.Background()

	t.Run("invalid id token fails fast", func(t *testing.T) {
		_, err := v.Verify(ctx, "auth-code", "invalid-jwt-string")
		if err == nil {
			t.Fatal("expected error for invalid id_token, got nil")
		}
		if !strings.Contains(err.Error(), "parsing unverified apple id token") {
			t.Errorf("expected parsing error, got: %v", err)
		}
	})
	
	// Creating a valid JWT just to verify it overrides targetClientID correctly
	// requires mocking the oidcVerifier which makes it complex. 
	// The fast-fail behavior is the most critical to cover.
}

func TestAppleRevoke_Precision(t *testing.T) {
	privKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	
	v := &appleVerifier{
		clientIDs:  []string{"com.example.app", "com.example.app.staging"},
		teamID:     "TEAM123",
		keyID:      "KEY123",
		privateKey: privKey,
	}
	
	ctx := context.Background()

	t.Run("invalid format fails fast", func(t *testing.T) {
		err := v.Revoke(ctx, "refresh_token_without_delimiter")
		if err == nil {
			t.Fatal("expected error for invalid format, got nil")
		}
		if !strings.Contains(err.Error(), "invalid apple refresh token format") {
			t.Errorf("expected format error, got: %v", err)
		}
	})

	t.Run("unsupported client ID fails fast", func(t *testing.T) {
		err := v.Revoke(ctx, "com.hacker.app:real_token")
		if err == nil {
			t.Fatal("expected error for unsupported client, got nil")
		}
		if !strings.Contains(err.Error(), "unsupported apple client id") {
			t.Errorf("expected unsupported client error, got: %v", err)
		}
	})

	t.Run("valid payload makes exact HTTP request", func(t *testing.T) {
		// Mock the HTTP client
		reqCount := 0
		mockTransport := roundTripFunc(func(req *http.Request) *http.Response {
			reqCount++
			body, _ := io.ReadAll(req.Body)
			
			// Verify the request form values
			if !strings.Contains(string(body), "client_id=com.example.app.staging") {
				t.Errorf("expected client_id in body, got: %s", string(body))
			}
			if !strings.Contains(string(body), "token=real_token") {
				t.Errorf("expected token in body, got: %s", string(body))
			}
			
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader("")),
			}
		})
		
		v.httpClient = &http.Client{Transport: mockTransport}

		err := v.Revoke(ctx, "com.example.app.staging:real_token")
		if err != nil {
			t.Fatalf("expected nil, got: %v", err)
		}
		
		if reqCount != 1 {
			t.Errorf("expected exactly 1 HTTP request, got %d", reqCount)
		}
	})
}
