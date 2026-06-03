// Package billing exposes the RevenueCat webhook intake and the Plus
// entitlement read endpoint (#198).
//
//	POST /api/v1/billing/revenuecat/webhook  — RC webhook (header-auth, async 200)
//	GET  /api/v1/billing/entitlements        — caller's effective Plus state (JWT)
package billing

import (
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	service *service.BillingService
	logger  *slog.Logger
}

func NewHandler(svc *service.BillingService, logger *slog.Logger) *Handler {
	return &Handler{service: svc, logger: logger}
}

// RegisterRoutes mounts the billing routes. The webhook is not JWT-gated (RC
// can't present a user token) — it is header-authenticated in HandleWebhook.
func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	router.Post("/billing/revenuecat/webhook", h.HandleWebhook)

	g := router.Group("/billing", requireAuth)
	g.Get("/entitlements", h.GetEntitlements)
}

// HandleWebhook authenticates, enqueues, and 200s immediately; the worker does
// the REST re-sync. A 500 only if the durable enqueue fails, so RC redelivers.
func (h *Handler) HandleWebhook(c *fiber.Ctx) error {
	if !h.service.VerifyWebhookAuth(c.Get(fiber.HeaderAuthorization)) {
		return c.SendStatus(http.StatusUnauthorized)
	}
	if err := h.service.EnqueueWebhook(c.Context(), c.Body()); err != nil {
		h.logger.ErrorContext(c.Context(), "billing: enqueueing webhook failed", "error", err)
		return c.SendStatus(http.StatusInternalServerError)
	}
	return c.SendStatus(http.StatusOK)
}

// GetEntitlements returns the authenticated user's effective Plus state.
func (h *Handler) GetEntitlements(c *fiber.Ctx) error {
	user, ok := c.Locals("user").(*domain.AuthUser)
	if !ok || user == nil {
		return httputil.NoCacheJSON(c, http.StatusUnauthorized,
			httputil.ErrorResponse{Error: httputil.ErrorBody{Code: "AUTHENTICATION_ERROR", Message: "authentication required"}})
	}
	state, err := h.service.ResolveEntitlement(c.Context(), user.ID)
	if err != nil {
		h.logger.ErrorContext(c.Context(), "billing: resolving entitlement failed",
			"user_id", user.ID, "error", err)
		return httputil.NoCacheJSON(c, http.StatusInternalServerError,
			httputil.ErrorResponse{Error: httputil.ErrorBody{Code: "INTERNAL_ERROR", Message: "could not resolve entitlement"}})
	}
	return httputil.NoCacheJSON(c, http.StatusOK, state)
}
