package resend

import (
	"fmt"
	"net/http"

	"github.com/shobi/raydar-backend/internal/domain"
)

func classifyAPIError(resp *http.Response, operation string) *domain.ProviderError {
	err := fmt.Errorf("resend API %s: HTTP %d", operation, resp.StatusCode)

	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return domain.NewAuthenticationError(ProviderName, operation, err)
	case http.StatusForbidden:
		return domain.NewAuthorizationError(ProviderName, operation, err)
	case http.StatusNotFound:
		return domain.NewNotFoundError(ProviderName, operation, err)
	case http.StatusUnprocessableEntity:
		return domain.NewValidationError(ProviderName, operation, "invalid request", err)
	case http.StatusTooManyRequests:
		return domain.NewRateLimitedError(ProviderName, operation, err)
	default:
		if resp.StatusCode >= 500 {
			return domain.NewUnavailableError(ProviderName, operation, err)
		}
		return domain.NewInternalError(ProviderName, operation, err)
	}
}
