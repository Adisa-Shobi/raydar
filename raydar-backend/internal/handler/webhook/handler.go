package webhook

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
)

// NotificationHandler processes inbound push notifications from email providers.
type NotificationHandler interface {
	HandleNotification(ctx context.Context, providerName string, data []byte) *domain.ProviderError
}

type Handler struct {
	notificationHandler NotificationHandler
	logger       *slog.Logger
}

func NewHandler(nh NotificationHandler, logger *slog.Logger) *Handler {
	return &Handler{notificationHandler: nh, logger: logger}
}

// RegisterRoutes mounts webhook endpoints on the given router.
// These routes have no auth — they are called by external push services.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Post("/webhooks/:provider", h.HandlePush)
}

func (h *Handler) HandlePush(c *fiber.Ctx) error {
	provider := c.Params("provider")

	provErr := h.notificationHandler.HandleNotification(c.Context(), provider, c.Body())
	if provErr != nil {
		h.logger.WarnContext(c.Context(), "webhook: notification handling failed",
			"provider", provider, "error", provErr)
		status, body := httputil.MapProviderError(provErr)
		return c.Status(status).JSON(body)
	}

	return c.SendStatus(http.StatusOK)
}
