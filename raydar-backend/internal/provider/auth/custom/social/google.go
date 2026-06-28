package social

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type googleVerifier struct {
	oauth2Config *oauth2.Config
	oidcVerifier *oidc.IDTokenVerifier
}

func NewGoogleVerifier(ctx context.Context, clientID, clientSecret, redirectURL string) (*googleVerifier, error) {
	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, fmt.Errorf("initialising google oidc provider: %w", err)
	}

	return &googleVerifier{
		oauth2Config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			Endpoint:     google.Endpoint,
			RedirectURL:  redirectURL,
			Scopes:       []string{oidc.ScopeOpenID, "email"},
		},
		oidcVerifier: provider.Verifier(&oidc.Config{ClientID: clientID}),
	}, nil
}

func (g *googleVerifier) VerifyIDToken(ctx context.Context, rawIDToken string) (*Identity, error) {
	idToken, err := g.oidcVerifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("verifying google id token: %w", err)
	}

	var claims struct {
		Name          string `json:"name"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("extracting google id token claims: %w", err)
	}

	return &Identity{
		Subject:       idToken.Subject,
		Name:          claims.Name,
		Email:         claims.Email,
		EmailVerified: claims.EmailVerified,
	}, nil
}

func (g *googleVerifier) Verify(ctx context.Context, code, idToken string) (*Identity, error) {
	oauthToken, err := g.oauth2Config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("exchanging google auth code: %w", err)
	}

	rawIDToken, ok := oauthToken.Extra("id_token").(string)
	if !ok {
		return nil, fmt.Errorf("no id_token in google token response")
	}

	verifiedToken, err := g.oidcVerifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("verifying google id token: %w", err)
	}

	var claims struct {
		Name          string `json:"name"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := verifiedToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("extracting google id token claims: %w", err)
	}

	return &Identity{
		Subject:       verifiedToken.Subject,
		Name:          claims.Name,
		Email:         claims.Email,
		EmailVerified: claims.EmailVerified,
	}, nil
}
