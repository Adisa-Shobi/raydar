package domain

import (
	"fmt"
	"log/slog"
)

type ProviderErrorKind int

const (
	ErrAuthentication ProviderErrorKind = iota
	ErrAuthorization
	ErrNotFound
	ErrRateLimited
	ErrConflict
	ErrValidation
	ErrUnavailable
	ErrInternal
	ErrPaymentRequired
)

func (k ProviderErrorKind) String() string {
	switch k {
	case ErrAuthentication:
		return "authentication"
	case ErrAuthorization:
		return "authorization"
	case ErrNotFound:
		return "not_found"
	case ErrRateLimited:
		return "rate_limited"
	case ErrConflict:
		return "conflict"
	case ErrValidation:
		return "validation"
	case ErrUnavailable:
		return "unavailable"
	case ErrInternal:
		return "internal"
	case ErrPaymentRequired:
		return "payment_required"
	default:
		return fmt.Sprintf("unknown(%d)", int(k))
	}
}

type ProviderError struct {
	Kind      ProviderErrorKind
	Provider  string
	Operation string
	Message   string
	Cause     error
	Retryable bool
	// Code overrides the Kind-derived code in the HTTP response body when
	// set, so clients can branch on fine-grained failures within a Kind.
	Code string
	// Details carries structured data attached to the error response body
	// (e.g. purge_at for ACCOUNT_PENDING_DELETION). Omitted from JSON when nil.
	Details map[string]any
}

// Error returns a safe string that never includes the internal Cause.
// Use Unwrap() or structured logging (slog) to access the Cause for debugging.
func (e *ProviderError) Error() string {
	return fmt.Sprintf("%s.%s: %s", e.Provider, e.Operation, e.Message)
}

func (e *ProviderError) Unwrap() error {
	return e.Cause
}

// LogValue implements slog.LogValuer so structured loggers emit the Cause
// as a separate "cause" attribute rather than concatenating it into the message.
func (e *ProviderError) LogValue() slog.Value {
	attrs := []slog.Attr{
		slog.String("kind", e.Kind.String()),
		slog.String("provider", e.Provider),
		slog.String("operation", e.Operation),
		slog.String("message", e.Message),
	}
	if e.Cause != nil {
		attrs = append(attrs, slog.String("cause", e.Cause.Error()))
	}
	return slog.GroupValue(attrs...)
}

func NewAuthenticationError(provider, operation string, cause error) *ProviderError {
	return &ProviderError{
		Kind:      ErrAuthentication,
		Provider:  provider,
		Operation: operation,
		Message:   "authentication failed",
		Cause:     cause,
		Retryable: false,
	}
}

func NewAuthorizationError(provider, operation string, cause error) *ProviderError {
	return &ProviderError{
		Kind:      ErrAuthorization,
		Provider:  provider,
		Operation: operation,
		Message:   "insufficient permissions",
		Cause:     cause,
		Retryable: false,
	}
}

func NewNotFoundError(provider, operation string, cause error) *ProviderError {
	return &ProviderError{
		Kind:      ErrNotFound,
		Provider:  provider,
		Operation: operation,
		Message:   "resource not found",
		Cause:     cause,
		Retryable: false,
	}
}

func NewRateLimitedError(provider, operation string, cause error) *ProviderError {
	return &ProviderError{
		Kind:      ErrRateLimited,
		Provider:  provider,
		Operation: operation,
		Message:   "rate limited",
		Cause:     cause,
		Retryable: true,
	}
}

func NewConflictError(provider, operation, message string, cause error) *ProviderError {
	return &ProviderError{
		Kind:      ErrConflict,
		Provider:  provider,
		Operation: operation,
		Message:   message,
		Cause:     cause,
		Retryable: false,
	}
}

func NewValidationError(provider, operation, message string, cause error) *ProviderError {
	return &ProviderError{
		Kind:      ErrValidation,
		Provider:  provider,
		Operation: operation,
		Message:   message,
		Cause:     cause,
		Retryable: false,
	}
}

func NewUnavailableError(provider, operation string, cause error) *ProviderError {
	return &ProviderError{
		Kind:      ErrUnavailable,
		Provider:  provider,
		Operation: operation,
		Message:   "service unavailable",
		Cause:     cause,
		Retryable: true,
	}
}

func NewInternalError(provider, operation string, cause error) *ProviderError {
	return &ProviderError{
		Kind:      ErrInternal,
		Provider:  provider,
		Operation: operation,
		Message:   "internal error",
		Cause:     cause,
		Retryable: false,
	}
}

// NewPaymentRequiredError returns a ProviderError that maps to 402 PLUS_REQUIRED.
// Details carries structured data for the client (e.g. {"feature":"insights"}).
// Code is intentionally left empty so the Kind-derived "PLUS_REQUIRED" stands.
func NewPaymentRequiredError(provider, operation, message string, details map[string]any) *ProviderError {
	return &ProviderError{
		Kind:      ErrPaymentRequired,
		Provider:  provider,
		Operation: operation,
		Message:   message,
		Details:   details,
		Retryable: false,
	}
}
