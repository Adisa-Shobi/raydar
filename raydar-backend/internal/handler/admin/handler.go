package admin

import (
	"github.com/gofiber/fiber/v2"

	authsubhandler "github.com/shobi/raydar-backend/internal/handler/admin/auth"
	templatesubhandler "github.com/shobi/raydar-backend/internal/handler/admin/template"
	"github.com/shobi/raydar-backend/internal/service"
)

// Handler composes the admin auth and template sub-handlers under a single
// /admin group. RegisterRoutes follows the same contract as every other handler
// in this codebase: the caller passes the parent router; the group is created internally.
type Handler struct {
	auth     *authsubhandler.Handler
	template *templatesubhandler.Handler
}

func NewHandler(
	authSvc     *service.AdminAuthService,
	tplSvc      templatesubhandler.TemplateService,
	failureSvc  *service.ParseFailureService,
) *Handler {
	return &Handler{
		auth:     authsubhandler.NewHandler(authSvc),
		template: templatesubhandler.NewHandler(tplSvc, failureSvc),
	}
}

// RegisterRoutes mounts all admin routes under /admin on the given router.
// templateAuth is applied only to template routes (requires admin_templates scope).
func (h *Handler) RegisterRoutes(router fiber.Router, templateAuth fiber.Handler) {
	g := router.Group("/admin")
	h.auth.RegisterRoutes(g)
	h.template.RegisterRoutes(g, templateAuth)
}
