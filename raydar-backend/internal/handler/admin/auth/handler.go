package auth

import (
	"context"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
)

type adminAuthService interface {
	AuthenticateAdmin(ctx context.Context, rawIDToken string) (string, time.Time, *domain.ProviderError)
}

// Handler issues admin-scoped JWTs by delegating to AdminAuthService.
type Handler struct {
	svc adminAuthService
}

func NewHandler(svc adminAuthService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Post("/auth/google", h.GoogleAuth)
}

// --- Request / Response DTOs ---

type googleAuthRequest struct {
	IDToken string `json:"id_token" validate:"required"`
}

type adminTokenResponse struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expires_at"`
}

// --- Handler ---

func (h *Handler) GoogleAuth(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[googleAuthRequest](c)
	if err != nil {
		return nil
	}

	tok, expiresAt, provErr := h.svc.AuthenticateAdmin(c.Context(), req.IDToken)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, adminTokenResponse{
		Token:     tok,
		ExpiresAt: expiresAt.Unix(),
	})
}
