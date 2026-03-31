package openexchangerates

import (
	"fmt"
	"net/http"

	"github.com/shobi/raydar-backend/internal/domain"
)

func classifyAPIError(resp *http.Response, operation string) *domain.ProviderError {
	err := fmt.Errorf("openexchangerates API %s: HTTP %d", operation, resp.StatusCode)

	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return domain.NewAuthenticationError(ProviderName, operation, err)
	case http.StatusForbidden:
		return domain.NewAuthorizationError(ProviderName, operation, err)
	case http.StatusNotFound:
		return domain.NewNotFoundError(ProviderName, operation, err)
	case http.StatusTooManyRequests:
		return domain.NewRateLimitedError(ProviderName, operation, err)
	default:
		if resp.StatusCode >= 500 {
			return domain.NewUnavailableError(ProviderName, operation, err)
		}
		return domain.NewInternalError(ProviderName, operation, err)
	}
}
