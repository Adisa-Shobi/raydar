// Package revenuecat is the REST client for RevenueCat's v1 API. Only the
// subscriber lookup is needed — GET /subscribers/{app_user_id} returns the
// entitlement state that is the source of truth for Plus (#198).
package revenuecat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
)

const providerName = "revenuecat"

// Client fetches a customer's current entitlement state from RevenueCat.
type Client interface {
	// GetSubscriber returns the customer's entitlement + subscription maps. The
	// endpoint is get-or-create: an unknown app_user_id returns 200 with empty
	// maps (meaning "no Plus"); a non-nil ProviderError (retryable on 429/5xx/
	// network) means the worker should retry.
	GetSubscriber(ctx context.Context, appUserID string) (*domain.RCSubscriber, *domain.ProviderError)
}

var _ Client = (*HTTPClient)(nil)

type HTTPClient struct {
	baseURL    string
	secretKey  string
	httpClient *http.Client
}

func NewHTTPClient(baseURL, secretKey string) *HTTPClient {
	return &HTTPClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		secretKey:  secretKey,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *HTTPClient) GetSubscriber(ctx context.Context, appUserID string) (*domain.RCSubscriber, *domain.ProviderError) {
	const maxAttempts = 2
	var lastErr *domain.ProviderError
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		sub, provErr := c.getSubscriberOnce(ctx, appUserID)
		if provErr == nil {
			return sub, nil
		}
		lastErr = provErr
		if !provErr.Retryable || attempt == maxAttempts {
			break
		}
		select {
		case <-ctx.Done():
			return nil, domain.NewUnavailableError(providerName, "GetSubscriber", ctx.Err())
		case <-time.After(time.Duration(attempt) * 250 * time.Millisecond):
		}
	}
	return nil, lastErr
}

func (c *HTTPClient) getSubscriberOnce(ctx context.Context, appUserID string) (*domain.RCSubscriber, *domain.ProviderError) {
	endpoint := fmt.Sprintf("%s/subscribers/%s", c.baseURL, url.PathEscape(appUserID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, domain.NewInternalError(providerName, "GetSubscriber", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.secretKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// network / timeout — retryable
		return nil, domain.NewUnavailableError(providerName, "GetSubscriber", err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusOK:
		var data domain.RCCustomerResponse
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return nil, domain.NewInternalError(providerName, "GetSubscriber", err)
		}
		return &data.Subscriber, nil
	case resp.StatusCode == http.StatusTooManyRequests, resp.StatusCode >= 500:
		return nil, domain.NewUnavailableError(providerName, "GetSubscriber",
			fmt.Errorf("revenuecat status %d", resp.StatusCode))
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		// misconfigured secret key — not retryable
		return nil, domain.NewAuthenticationError(providerName, "GetSubscriber",
			fmt.Errorf("revenuecat status %d", resp.StatusCode))
	default:
		return nil, domain.NewInternalError(providerName, "GetSubscriber",
			fmt.Errorf("revenuecat status %d", resp.StatusCode))
	}
}
