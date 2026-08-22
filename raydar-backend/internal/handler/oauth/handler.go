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
	"github.com/shobi/raydar-backend/internal/middleware/rls"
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
	billingSvc        *service.BillingService
	logger            *slog.Logger
}

func NewHandler(cfg config.ServerConfig, svc *service.OAuthService, emailSvc *service.EmailService, epRepo emailprovider.Repository, emailRegistry *provider.Registry[email.EmailProvider], logger *slog.Logger) *Handler {
	return &Handler{config: cfg, service: svc, emailSvc: emailSvc, emailProviderRepo: epRepo, emailRegistry: emailRegistry, logger: logger}
}

// Set post-construction: billing is built after OAuth in server.go.
func (h *Handler) WithBillingService(billingSvc *service.BillingService) *Handler {
	h.billingSvc = billingSvc
	return h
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

var successTmpl = template.Must(template.New("success").Parse(successHTML))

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

	userID, provErr := h.service.Callback(c.UserContext(), provider, code, state)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	// Callback is unauthenticated, so c.UserContext() carries no principal yet.
	// The calls below reach rls.Do and need one.
	ctx := rls.WithPrincipal(c.UserContext(), userID, false)

	// Best-effort: subscribe to push notifications after successful OAuth connect.
	if h.emailSvc != nil {
		if subErr := h.emailSvc.SubscribeWatch(ctx, userID, provider); subErr != nil {
			h.logger.WarnContext(ctx, "post-callback watch subscribe failed",
				"user_id", userID, "provider", provider, "error", subErr)
		}
	}

	// Best-effort card-less trial grant. Insert-once on the repo side.
	if h.billingSvc != nil {
		if grantErr := h.billingSvc.GrantTrial(ctx, userID); grantErr != nil {
			h.logger.WarnContext(ctx, "post-callback trial grant failed",
				"user_id", userID, "provider", provider, "error", grantErr)
		}
	}

	c.Set("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Type("html")

	var buf bytes.Buffer
	if err := successTmpl.Execute(&buf, struct{ DeepLinkDomain string }{h.config.DeepLinkDomain}); err != nil {
		h.logger.ErrorContext(ctx, "failed to execute success HTML template", "error", err)
		return c.SendStatus(http.StatusInternalServerError)
	}

	return c.Send(buf.Bytes())
}

func (h *Handler) Disconnect(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	provider := c.Params("provider")

	// Best-effort: unsubscribe from push notifications before disconnecting.
	if h.emailSvc != nil {
		h.emailSvc.UnsubscribeWatch(c.UserContext(), user.ID, provider)
	}

	provErr := h.service.Disconnect(c.UserContext(), user.ID, provider)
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

	conns, provErr := h.service.Status(c.UserContext(), user.ID)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	providers := make([]providerStatus, 0, len(conns))
	for _, conn := range conns {
		providers = append(providers, providerStatus{Provider: conn.Provider, Email: conn.Email})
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
	rows, err := h.emailProviderRepo.ListActive(c.UserContext())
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
