package admin

import (
	"github.com/gofiber/fiber/v2"

	authsubhandler "github.com/shobi/raydar-backend/internal/handler/admin/auth"
	submissionsubhandler "github.com/shobi/raydar-backend/internal/handler/admin/submission"
	templatesubhandler "github.com/shobi/raydar-backend/internal/handler/admin/template"
	"github.com/shobi/raydar-backend/internal/service"
)

// Handler composes the admin auth, template, and submission sub-handlers under a
// single /admin group.
type Handler struct {
	auth       *authsubhandler.Handler
	template   *templatesubhandler.Handler
	submission *submissionsubhandler.Handler
}

func NewHandler(
	authSvc    *service.AdminAuthService,
	tplSvc     templatesubhandler.TemplateService,
	failureSvc *service.ParseFailureService,
	submSvc    *service.TemplateSubmissionService,
) *Handler {
	return &Handler{
		auth:       authsubhandler.NewHandler(authSvc),
		template:   templatesubhandler.NewHandler(tplSvc, failureSvc, submSvc),
		submission: submissionsubhandler.NewHandler(submSvc),
	}
}

// RegisterRoutes mounts all admin routes under /admin on the given router.
// templateAuth is applied only to protected routes (requires admin_templates scope).
func (h *Handler) RegisterRoutes(router fiber.Router, templateAuth fiber.Handler) {
	g := router.Group("/admin")
	h.auth.RegisterRoutes(g)
	h.template.RegisterRoutes(g, templateAuth)
	h.submission.RegisterRoutes(g, templateAuth)
}
