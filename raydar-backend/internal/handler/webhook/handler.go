package webhook

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
)

// NotificationHandler processes inbound push notifications.
type NotificationHandler interface {
	HandleNotification(ctx context.Context, providerName string, data []byte) *domain.ProviderError
}

// ProviderRoute pairs a webhook provider name with its optional auth middleware.
type ProviderRoute struct {
	Name       string
	Middleware fiber.Handler
}

type Handler struct {
	notificationHandler NotificationHandler
	logger              *slog.Logger
}

func NewHandler(nh NotificationHandler, logger *slog.Logger) *Handler {
	return &Handler{
		notificationHandler: nh,
		logger:              logger,
	}
}

// RegisterRoutes mounts one route per ProviderRoute.
func (h *Handler) RegisterRoutes(router fiber.Router, routes ...ProviderRoute) {
	for _, r := range routes {
		h.mount(router, r.Name, r.Middleware)
	}
}

// mount builds and registers a single provider route.
func (h *Handler) mount(router fiber.Router, provider string, mw fiber.Handler) {
	chain := make([]fiber.Handler, 0, 2)
	if mw != nil {
		chain = append(chain, mw)
	}
	chain = append(chain, func(c *fiber.Ctx) error {
		c.Locals("provider", provider)
		return h.HandlePush(c)
	})
	router.Post("/webhooks/"+provider, chain...)
}

func (h *Handler) HandlePush(c *fiber.Ctx) error {
	provider, _ := c.Locals("provider").(string)
	if provider == "" {
		provider = c.Params("provider")
	}

	provErr := h.notificationHandler.HandleNotification(c.Context(), provider, c.Body())
	if provErr != nil {
		h.logger.WarnContext(c.Context(), "webhook: notification handling failed",
			"provider", provider, "error", provErr)
		return httputil.WriteProviderError(c, provErr)
	}

	return c.SendStatus(http.StatusOK)
}
