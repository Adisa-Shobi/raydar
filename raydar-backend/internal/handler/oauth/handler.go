package oauth

import (
	"bytes"
	_ "embed"
	"html/template"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	emailprovider "github.com/shobi/raydar-backend/internal/repository/emailprovider"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	config            config.ServerConfig
	service           *service.OAuthService
	emailSvc          *service.EmailService
	emailProviderRepo emailprovider.Repository
	emailRegistry     *provider.Registry[email.EmailProvider]
	logger            *slog.Logger
}

func NewHandler(cfg config.ServerConfig, svc *service.OAuthService, emailSvc *service.EmailService, epRepo emailprovider.Repository, emailRegistry *provider.Registry[email.EmailProvider], logger *slog.Logger) *Handler {
	return &Handler{config: cfg, service: svc, emailSvc: emailSvc, emailProviderRepo: epRepo, emailRegistry: emailRegistry, logger: logger}
}

// RegisterRoutes mounts OAuth endpoints. requireAuth is the auth middleware
// that sets c.Locals("user") to *domain.AuthUser.
func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	oauth := router.Group("/oauth")
	oauth.Post("/connect/:provider", requireAuth, h.Connect)
	oauth.Get("/callback/:provider", h.Callback) // no auth — OAuth redirect
	oauth.Post("/disconnect/:provider", requireAuth, h.Disconnect)
	oauth.Get("/status", requireAuth, h.Status)
	oauth.Get("/email-providers", requireAuth, h.EmailProviders)
}

type connectResponse struct {
	URL string `json:"url"`
}

func (h *Handler) Connect(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	provider := c.Params("provider")

	url, provErr := h.service.Connect(user.ID, provider)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, connectResponse{URL: url})
}

//go:embed templates/success.html
var successHTML string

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
		return httputil.WriteProviderError(c, provErr)
	}

	// Best-effort: subscribe to push notifications after successful OAuth connect.
	if h.emailSvc != nil {
		if subErr := h.emailSvc.SubscribeWatch(c.Context(), userID, provider); subErr != nil {
			h.logger.WarnContext(c.Context(), "post-callback watch subscribe failed",
				"user_id", userID, "provider", provider, "error", subErr)
		}
	}

	c.Set("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Type("html")

	t, err := template.New("success").Parse(successHTML)
	if err != nil {
		h.logger.ErrorContext(c.Context(), "failed to parse success HTML template", "error", err)
		return c.SendStatus(http.StatusInternalServerError)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, h.config); err != nil {
		h.logger.ErrorContext(c.Context(), "failed to execute success HTML template", "error", err)
		return c.SendStatus(http.StatusInternalServerError)
	}

	return c.Send(buf.Bytes())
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
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: "disconnected successfully",
	})
}

type providerStatus struct {
	Provider string `json:"provider"`
	Email    string `json:"email,omitempty"`
}

type statusResponse struct {
	Providers []providerStatus `json:"providers"`
}

func (h *Handler) Status(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	conns, provErr := h.service.Status(c.Context(), user.ID)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	providers := make([]providerStatus, 0, len(conns))
	for _, c := range conns {
		providers = append(providers, providerStatus{Provider: c.Provider, Email: c.Email})
	}

	return httputil.NoCacheJSON(c, http.StatusOK, statusResponse{Providers: providers})
}

type emailProviderInfo struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	LogoURL       string `json:"logo_url"`
	Available     bool   `json:"available"`
	OAuthProvider string `json:"oauth_provider,omitempty"`
}

type emailProvidersResponse struct {
	Providers []emailProviderInfo `json:"providers"`
}

func (h *Handler) EmailProviders(c *fiber.Ctx) error {
	rows, err := h.emailProviderRepo.ListActive(c.Context())
	if err != nil {
		return httputil.NoCacheJSON(c, http.StatusInternalServerError, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "INTERNAL_ERROR",
				Message: "Failed to fetch email providers",
			},
		})
	}

	providers := make([]emailProviderInfo, len(rows))
	for i, r := range rows {
		info := emailProviderInfo{
			Code:    r.Code,
			Name:    r.Name,
			LogoURL: r.LogoURL,
		}
		if ep, ok := h.emailRegistry.Find(r.Code); ok {
			info.Available = true
			info.OAuthProvider = ep.OAuthProvider()
		}
		providers[i] = info
	}

	return httputil.NoCacheJSON(c, http.StatusOK, emailProvidersResponse{Providers: providers})
}
