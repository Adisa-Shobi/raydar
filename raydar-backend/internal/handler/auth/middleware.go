package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
)

// openRLSContext opens a tx, applies the RLS GUCs via rls.SetContext, and
// stashes the tx on ctx so repositories pick it up. Returns the tx so the
// caller can commit/rollback after c.Next(). admin=true also sets app.is_admin
// for cross-user reads.
//
// When h.pool is nil (test wiring), returns (nil, nil) and the caller skips
// the commit dance.
func (h *Handler) openRLSContext(c *fiber.Ctx, userID string, admin bool) (pgx.Tx, error) {
	if h.pool == nil {
		return nil, nil
	}
	ctx := c.UserContext()
	tx, err := h.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	if err := rls.SetContext(ctx, tx, userID, admin); err != nil {
		_ = tx.Rollback(ctx)
		return nil, err
	}
	c.SetUserContext(database.WithTx(ctx, tx))
	return tx, nil
}

func (h *Handler) commitOrRollback(c *fiber.Ctx, tx pgx.Tx, nextErr error) error {
	if tx == nil {
		return nextErr
	}
	ctx := c.UserContext()
	if nextErr != nil {
		_ = tx.Rollback(ctx)
		return nextErr
	}
	if err := tx.Commit(ctx); err != nil {
		h.logger.ErrorContext(ctx, "rls: commit tx", "error", err)
		return c.SendStatus(http.StatusInternalServerError)
	}
	return nil
}

var errMissingAuth = errors.New("missing authorization header")
var errInvalidAuth = errors.New("invalid authorization header format")

// RequireAuth returns middleware that validates a Bearer token from the
// Authorization header. On success it stores the authenticated *domain.AuthUser
// in c.Locals("user") and the raw token string in c.Locals("token").
func (h *Handler) RequireAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		token, err := extractBearerToken(c)
		if err != nil {
			return httputil.NoCacheJSON(c, http.StatusUnauthorized, httputil.ErrorResponse{
				Error: httputil.ErrorBody{
					Code:    "AUTHENTICATION_ERROR",
					Message: err.Error(),
				},
			})
		}

		user, provErr := h.service.ValidateToken(c.Context(), token)
		if provErr != nil {
			return httputil.WriteProviderError(c, provErr)
		}

		c.Locals("user", user)
		c.Locals("token", token)

		tx, rlsErr := h.openRLSContext(c, user.ID, false)
		if rlsErr != nil {
			h.logger.ErrorContext(c.UserContext(), "rls: open user context", "error", rlsErr)
			return c.SendStatus(http.StatusInternalServerError)
		}
		return h.commitOrRollback(c, tx, c.Next())
	}
}

// RequireScope returns middleware that validates a scoped Bearer token.
// Scoped tokens (admin) get app.is_admin='true' so RLS read-policies allow
// cross-user reads. WITH CHECK clauses still gate writes to the token holder.
func (h *Handler) RequireScope(scope string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token, err := extractBearerToken(c)
		if err != nil {
			return httputil.NoCacheJSON(c, http.StatusUnauthorized, httputil.ErrorResponse{
				Error: httputil.ErrorBody{
					Code:    "AUTHENTICATION_ERROR",
					Message: err.Error(),
				},
			})
		}

		user, provErr := h.service.ValidateScopedToken(c.Context(), token, scope)
		if provErr != nil {
			return httputil.WriteProviderError(c, provErr)
		}

		c.Locals("user", user)
		c.Locals("token", token)

		tx, rlsErr := h.openRLSContext(c, user.ID, true)
		if rlsErr != nil {
			h.logger.ErrorContext(c.UserContext(), "rls: open admin context", "error", rlsErr)
			return c.SendStatus(http.StatusInternalServerError)
		}
		return h.commitOrRollback(c, tx, c.Next())
	}
}

// RequireAuthOrScope returns middleware that accepts either a regular (unscoped)
// token or a scoped token matching the given scope. Useful for endpoints that
// are shared between regular users and admin callers.
func (h *Handler) RequireAuthOrScope(scope string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rawToken, err := extractBearerToken(c)
		if err != nil {
			return httputil.NoCacheJSON(c, http.StatusUnauthorized, httputil.ErrorResponse{
				Error: httputil.ErrorBody{
					Code:    "AUTHENTICATION_ERROR",
					Message: err.Error(),
				},
			})
		}

		user, provErr := h.service.ValidateToken(c.Context(), rawToken)
		if provErr == nil {
			c.Locals("user", user)
			c.Locals("token", rawToken)
			tx, rlsErr := h.openRLSContext(c, user.ID, false)
			if rlsErr != nil {
				h.logger.ErrorContext(c.UserContext(), "rls: open user context", "error", rlsErr)
				return c.SendStatus(http.StatusInternalServerError)
			}
			return h.commitOrRollback(c, tx, c.Next())
		}
		// Only fall through to scoped validation when the token was rejected
		// specifically because it carries a scope (ErrAuthorization). Any other
		// failure (expired, revoked, bad signature) is returned immediately.
		if provErr.Kind != domain.ErrAuthorization {
			return httputil.WriteProviderError(c, provErr)
		}

		user, provErr = h.service.ValidateScopedToken(c.Context(), rawToken, scope)
		if provErr != nil {
			return httputil.WriteProviderError(c, provErr)
		}

		c.Locals("user", user)
		c.Locals("token", rawToken)
		tx, rlsErr := h.openRLSContext(c, user.ID, true)
		if rlsErr != nil {
			h.logger.ErrorContext(c.UserContext(), "rls: open admin context", "error", rlsErr)
			return c.SendStatus(http.StatusInternalServerError)
		}
		return h.commitOrRollback(c, tx, c.Next())
	}
}

func extractBearerToken(c *fiber.Ctx) (string, error) {
	header := c.Get("Authorization")
	if header == "" {
		return "", errMissingAuth
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", errInvalidAuth
	}

	return parts[1], nil
}
