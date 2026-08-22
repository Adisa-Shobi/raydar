package httputil

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
)

type ErrorBody struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// MapProviderError converts a domain.ProviderError to an HTTP status code and
// a JSON-safe error response. The response uses provErr.Message (user-facing)
// and never exposes the internal Cause.
func MapProviderError(provErr *domain.ProviderError) (int, ErrorResponse) {
	var status int
	var code string

	// Services wrap rls.Do's pool-saturation error into NewInternalError like
	// any other Cause; catch it here in one place rather than at each of the
	// ~70 call sites, so it sheds load with a 503 instead of masquerading as 500.
	if errors.Is(provErr.Cause, rls.ErrAcquireTimeout) {
		return http.StatusServiceUnavailable, ErrorResponse{Error: ErrorBody{
			Code:    "SERVICE_UNAVAILABLE",
			Message: "service temporarily unavailable, please retry",
		}}
	}

	switch provErr.Kind {
	case domain.ErrAuthentication:
		status = http.StatusUnauthorized
		code = "AUTHENTICATION_ERROR"
	case domain.ErrAuthorization:
		status = http.StatusForbidden
		code = "AUTHORIZATION_ERROR"
	case domain.ErrNotFound:
		status = http.StatusNotFound
		code = "NOT_FOUND"
	case domain.ErrRateLimited:
		status = http.StatusTooManyRequests
		code = "RATE_LIMITED"
	case domain.ErrConflict:
		status = http.StatusConflict
		code = "CONFLICT"
	case domain.ErrValidation:
		status = http.StatusBadRequest
		code = "VALIDATION_ERROR"
	case domain.ErrUnavailable:
		status = http.StatusServiceUnavailable
		code = "SERVICE_UNAVAILABLE"
	case domain.ErrPaymentRequired:
		status = http.StatusPaymentRequired
		code = "PLUS_REQUIRED"
	default:
		status = http.StatusInternalServerError
		code = "INTERNAL_ERROR"
	}

	// Kind drives status; service-specified Code wins in the body.
	if provErr.Code != "" {
		code = provErr.Code
	}

	return status, ErrorResponse{
		Error: ErrorBody{
			Code:    code,
			Message: provErr.Message,
			Details: provErr.Details,
		},
	}
}

// WriteProviderError maps the ProviderError and writes the response. Returns
// the fiber error so handlers can `return httputil.WriteProviderError(c, err)`.
func WriteProviderError(c *fiber.Ctx, provErr *domain.ProviderError) error {
	status, body := MapProviderError(provErr)
	return NoCacheJSON(c, status, body)
}
