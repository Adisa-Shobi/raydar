package custom

import (
	"context"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
)

const ProviderName = "custom"

const (
	MsgInvalidCredentials = domain.MsgInvalidCredentials
	MsgSignupSuccess      = domain.MsgSignupSuccess
	MsgEmailNotVerified   = domain.MsgEmailNotVerified
)

func ErrInvalidCredentials(cause error) *domain.ProviderError {
	return &domain.ProviderError{
		Kind:      domain.ErrAuthentication,
		Provider:  ProviderName,
		Operation: "Login",
		Message:   MsgInvalidCredentials,
		Cause:     cause,
	}
}

func ErrEmailNotVerified(cause error) *domain.ProviderError {
	return &domain.ProviderError{
		Kind:      domain.ErrAuthorization,
		Provider:  ProviderName,
		Operation: "Login",
		Message:   MsgEmailNotVerified,
		Cause:     cause,
	}
}

func ErrInvalidOrExpiredCode(provider, operation string) *domain.ProviderError {
	return &domain.ProviderError{
		Kind:      domain.ErrAuthentication,
		Provider:  provider,
		Operation: operation,
		Message:   "invalid or expired code",
	}
}

func ErrSignupFailed(cause error) *domain.ProviderError {
	return &domain.ProviderError{
		Kind:      domain.ErrInternal,
		Provider:  ProviderName,
		Operation: "Signup",
		Message:   MsgSignupSuccess,
		Cause:     cause,
	}
}

func ErrAccountGone() *domain.ProviderError {
	return &domain.ProviderError{
		Kind:      domain.ErrNotFound,
		Provider:  ProviderName,
		Operation: "Reactivate",
		Message:   "account has been permanently deleted",
		Code:      "ACCOUNT_GONE",
	}
}

// TimedResponse pads execution to a fixed floor duration, preventing timing
// side-channels from leaking whether a code path was fast (user not found)
// or slow (Argon2id ran). floor = 0 disables padding (useful in tests).
func TimedResponse[T any](ctx context.Context, floor time.Duration, now func() time.Time, fn func() (T, *domain.ProviderError)) (T, *domain.ProviderError) {
	if floor <= 0 {
		return fn()
	}
	start := now()
	result, provErr := fn()
	elapsed := now().Sub(start)

	remaining := floor - elapsed
	if remaining > 0 {
		timer := time.NewTimer(remaining)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
		}
	}

	return result, provErr
}
