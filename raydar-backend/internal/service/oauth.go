package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/shobi/raydar-backend/internal/core/crypto"
	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/oauth"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"golang.org/x/sync/singleflight"
)

type OAuthService struct {
	providers *provider.Registry[oauth.OAuthProvider]
	repo      oauthrepo.Repository
	enc       crypto.Encryptor
	logger    *slog.Logger
	sf        singleflight.Group
}

func NewOAuthService(
	providers *provider.Registry[oauth.OAuthProvider],
	repo oauthrepo.Repository,
	enc crypto.Encryptor,
	logger *slog.Logger,
) *OAuthService {
	return &OAuthService{
		providers: providers,
		repo:      repo,
		enc:       enc,
		logger:    logger,
	}
}

func (s *OAuthService) GetProvider(name string) (oauth.OAuthProvider, *domain.ProviderError) {
	p, err := s.providers.Get(name)
	if err != nil {
		return nil, domain.NewValidationError("oauth", "GetProvider",
			fmt.Sprintf("unsupported oauth provider: %s", name), nil)
	}
	return p, nil
}

// Connect returns the OAuth authorization URL for the given provider.
// The user ID is encrypted into the state parameter so the callback can
// identify the user without requiring an Authorization header (OAuth redirect).
func (s *OAuthService) Connect(userID, providerName string) (string, *domain.ProviderError) {
	p, provErr := s.GetProvider(providerName)
	if provErr != nil {
		return "", provErr
	}

	state, err := s.encryptState(userID)
	if err != nil {
		s.logger.Error("failed to encrypt oauth state", "error", err)
		return "", domain.NewInternalError("oauth", "Connect", err)
	}

	return p.GetAuthURL(state), nil
}

// Callback exchanges the authorization code for tokens, encrypts them, and
// stores them in the database. Returns the decrypted userID for downstream use.
func (s *OAuthService) Callback(ctx context.Context, providerName, code, state string) (string, *domain.ProviderError) {
	p, provErr := s.GetProvider(providerName)
	if provErr != nil {
		return "", provErr
	}

	userID, err := s.decryptState(state)
	if err != nil {
		return "", domain.NewValidationError("oauth", "Callback", "invalid state parameter", err)
	}
	// Callback is unauthenticated (no auth middleware ran), so ctx carries no
	// principal yet. storeTokens below reaches rls.Do, which requires one.
	ctx = rls.WithPrincipal(ctx, userID, false)

	token, provErr := p.ExchangeCode(ctx, code)
	if provErr != nil {
		s.logger.ErrorContext(ctx, "oauth code exchange failed", "error", provErr)
		return "", provErr
	}

	var connectedEmail *string
	if token.Email != "" {
		connectedEmail = &token.Email
	}

	if storeErr := s.storeTokens(ctx, userID, providerName, token, connectedEmail); storeErr != nil {
		return "", storeErr
	}

	return userID, nil
}

func (s *OAuthService) Disconnect(ctx context.Context, userID, providerName string) *domain.ProviderError {
	p, provErr := s.GetProvider(providerName)
	if provErr != nil {
		return provErr
	}

	var conn *oauthrepo.Connection
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		conn, err = s.repo.FindByUserAndProvider(ctx, userID, providerName)
		return err
	})
	if err != nil {
		return domain.NewInternalError("oauth", "Disconnect", err)
	}
	if conn == nil {
		return domain.NewNotFoundError("oauth", "Disconnect", fmt.Errorf("no connection found for provider %s", providerName))
	}

	if conn.AccessToken != nil {
		accessToken, err := s.enc.Decrypt(conn.AccessToken)
		if err != nil {
			s.logger.ErrorContext(ctx, "failed to decrypt access token for revocation", "error", err)
		} else {
			if revokeErr := p.RevokeToken(ctx, string(accessToken)); revokeErr != nil {
				s.logger.ErrorContext(ctx, "token revocation failed (proceeding with disconnect)", "error", revokeErr)
			}
		}
	}

	if err := rls.Do(ctx, func(ctx context.Context) error {
		return s.repo.Delete(ctx, userID, providerName)
	}); err != nil {
		if errors.Is(err, oauthrepo.ErrNotFound) {
			return domain.NewNotFoundError("oauth", "Disconnect",
				fmt.Errorf("connection for provider %s was disconnected concurrently", providerName))
		}
		return domain.NewInternalError("oauth", "Disconnect", err)
	}

	return nil
}

// expiryBuffer is how far before the actual expiry we consider a token stale.
const expiryBuffer = 5 * time.Minute

// GetAccessToken returns a valid access token for the given user and provider.
// If forceRefresh is true, or the stored token is expired (or within the
// expiry buffer), the refresh token is used to obtain a new access token and
// the updated tokens are persisted before returning.
func (s *OAuthService) GetAccessToken(ctx context.Context, userID, providerName string, forceRefresh bool) (string, *domain.ProviderError) {
	p, provErr := s.GetProvider(providerName)
	if provErr != nil {
		return "", provErr
	}

	var conn *oauthrepo.Connection
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		conn, err = s.repo.FindByUserAndProvider(ctx, userID, providerName)
		return err
	})
	if err != nil {
		return "", domain.NewInternalError("oauth", "GetAccessToken", err)
	}
	if conn == nil {
		return "", domain.NewNotFoundError("oauth", "GetAccessToken",
			fmt.Errorf("no connection found for provider %s", providerName))
	}

	needsRefresh := forceRefresh
	if !needsRefresh && conn.ExpiresAt != nil {
		needsRefresh = time.Now().After(conn.ExpiresAt.Add(-expiryBuffer))
	}

	if needsRefresh {
		if conn.RefreshToken == nil {
			return "", domain.NewAuthenticationError("oauth", "GetAccessToken",
				fmt.Errorf("no refresh token available for provider %s", providerName))
		}

		refreshPlain, err := s.enc.Decrypt(conn.RefreshToken)
		if err != nil {
			return "", domain.NewInternalError("oauth", "GetAccessToken", err)
		}

		sfKey := userID + ":" + providerName
		v, sfErr, _ := s.sf.Do(sfKey, func() (any, error) {
			// ponytail: WithoutTx so a token refresh outliving the request
			// (via singleflight, or serving a different waiter) doesn't write
			// through a tx the request handler is about to commit/rollback.
			freshCtx := database.WithoutTx(context.WithoutCancel(ctx))
			newToken, provErr := p.RefreshToken(freshCtx, string(refreshPlain))
			if provErr != nil {
				return nil, provErr
			}
			if newToken.RefreshToken == "" {
				newToken.RefreshToken = string(refreshPlain)
			}
			if err := s.storeTokens(freshCtx, userID, providerName, newToken, nil); err != nil {
				return nil, err
			}
			return newToken.AccessToken, nil
		})
		if sfErr != nil {
			if provErr, ok := sfErr.(*domain.ProviderError); ok {
				return "", provErr
			}
			return "", domain.NewInternalError("oauth", "GetAccessToken", sfErr)
		}
		return v.(string), nil
	}

	accessPlain, err := s.enc.Decrypt(conn.AccessToken)
	if err != nil {
		return "", domain.NewInternalError("oauth", "GetAccessToken", err)
	}

	return string(accessPlain), nil
}

func (s *OAuthService) Status(ctx context.Context, userID string) ([]oauthrepo.ConnectedEmail, *domain.ProviderError) {
	var conns []oauthrepo.ConnectedEmail
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		conns, err = s.repo.ListProviders(ctx, userID)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("oauth", "Status", err)
	}
	return conns, nil
}

const stateTTL = 10 * time.Minute

func (s *OAuthService) encryptState(userID string) (string, error) {
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	payload := userID + "|" + ts
	enc, err := s.enc.Encrypt([]byte(payload))
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(enc), nil
}

func (s *OAuthService) decryptState(state string) (string, error) {
	data, err := base64.URLEncoding.DecodeString(state)
	if err != nil {
		return "", fmt.Errorf("decoding state: %w", err)
	}
	plaintext, err := s.enc.Decrypt(data)
	if err != nil {
		return "", fmt.Errorf("decrypting state: %w", err)
	}
	parts := strings.SplitN(string(plaintext), "|", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid state format")
	}
	ts, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return "", fmt.Errorf("invalid state timestamp: %w", err)
	}
	if time.Since(time.Unix(ts, 0)) > stateTTL {
		return "", fmt.Errorf("state expired")
	}
	return parts[0], nil
}

func (s *OAuthService) storeTokens(ctx context.Context, userID, providerName string, token *domain.OAuthToken, email *string) *domain.ProviderError {
	accessEnc, err := s.enc.Encrypt([]byte(token.AccessToken))
	if err != nil {
		return domain.NewInternalError("oauth", "storeTokens", err)
	}

	refreshEnc, err := s.enc.Encrypt([]byte(token.RefreshToken))
	if err != nil {
		return domain.NewInternalError("oauth", "storeTokens", err)
	}

	var expiresAt *time.Time
	if !token.ExpiresAt.IsZero() {
		expiresAt = &token.ExpiresAt
	}

	if err := rls.Do(ctx, func(ctx context.Context) error {
		return s.repo.Upsert(ctx, userID, providerName, accessEnc, refreshEnc, expiresAt, email)
	}); err != nil {
		return domain.NewInternalError("oauth", "storeTokens", err)
	}

	return nil
}
