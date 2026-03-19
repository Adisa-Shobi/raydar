package oauth

import (
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	service  *service.OAuthService
	emailSvc *service.EmailService
	logger   *slog.Logger
}

func NewHandler(svc *service.OAuthService, emailSvc *service.EmailService, logger *slog.Logger) *Handler {
	return &Handler{service: svc, emailSvc: emailSvc, logger: logger}
}

// RegisterRoutes mounts OAuth endpoints. requireAuth is the auth middleware
// that sets c.Locals("user") to *domain.AuthUser.
func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	oauth := router.Group("/oauth")
	oauth.Post("/connect/:provider", requireAuth, h.Connect)
	oauth.Get("/callback/:provider", h.Callback) // no auth — OAuth redirect
	oauth.Post("/disconnect/:provider", requireAuth, h.Disconnect)
	oauth.Get("/status", requireAuth, h.Status)
}

type connectResponse struct {
	URL string `json:"url"`
}

func (h *Handler) Connect(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	provider := c.Params("provider")

	url, provErr := h.service.Connect(user.ID, provider)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, connectResponse{URL: url})
}

func (h *Handler) Callback(c *fiber.Ctx) error {
	provider := c.Params("provider")
	code := c.Query("code")
	state := c.Query("state")

	if code == "" || state == "" {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "code and state query parameters are required",
			},
		})
	}

	userID, provErr := h.service.Callback(c.Context(), provider, code, state)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	// Best-effort: subscribe to push notifications after successful OAuth connect.
	if h.emailSvc != nil {
		if subErr := h.emailSvc.SubscribeWatch(c.Context(), userID, provider); subErr != nil {
			h.logger.WarnContext(c.Context(), "post-callback watch subscribe failed",
				"user_id", userID, "provider", provider, "error", subErr)
		}
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: "connected successfully",
	})
}

func (h *Handler) Disconnect(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	provider := c.Params("provider")

	// Best-effort: unsubscribe from push notifications before disconnecting.
	if h.emailSvc != nil {
		h.emailSvc.UnsubscribeWatch(c.Context(), user.ID, provider)
	}

	provErr := h.service.Disconnect(c.Context(), user.ID, provider)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: "disconnected successfully",
	})
}

type statusResponse struct {
	Providers []string `json:"providers"`
}

func (h *Handler) Status(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	providers, provErr := h.service.Status(c.Context(), user.ID)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	if providers == nil {
		providers = []string{}
	}

	return httputil.NoCacheJSON(c, http.StatusOK, statusResponse{Providers: providers})
}
