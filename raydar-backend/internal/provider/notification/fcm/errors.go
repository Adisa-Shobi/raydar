package fcm

import (
	"firebase.google.com/go/v4/messaging"

	"github.com/shobi/raydar-backend/internal/domain"
)

func classifyError(operation string, err error) *domain.ProviderError {
	if messaging.IsUnregistered(err) {
		return domain.NewValidationError(ProviderName, operation,
			"device token is no longer valid", err)
	}
	if messaging.IsInvalidArgument(err) {
		return domain.NewValidationError(ProviderName, operation,
			"invalid message payload", err)
	}
	if messaging.IsSenderIDMismatch(err) {
		return domain.NewAuthenticationError(ProviderName, operation, err)
	}
	if messaging.IsQuotaExceeded(err) {
		return domain.NewRateLimitedError(ProviderName, operation, err)
	}
	if messaging.IsUnavailable(err) || messaging.IsInternal(err) {
		return domain.NewUnavailableError(ProviderName, operation, err)
	}
	return domain.NewInternalError(ProviderName, operation, err)
}
