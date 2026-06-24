package wellknown

import (
	"github.com/gofiber/fiber/v2"
	"github.com/shobi/raydar-backend/internal/core/config"
)

type Handler struct {
	config config.ServerConfig
}

func NewHandler(cfg config.ServerConfig) *Handler {
	return &Handler{
		config: cfg,
	}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/.well-known/apple-app-site-association", h.AppleAppSiteAssociation)
	router.Get("/.well-known/assetlinks.json", h.AssetLinks)
}

func (h *Handler) AppleAppSiteAssociation(c *fiber.Ctx) error {
	appID := h.config.AppleTeamID + "." + h.config.IOSAppBundleID

	data := fiber.Map{
		"applinks": fiber.Map{
			"apps": []string{},
			"details": []fiber.Map{
				{
					"appID":      appID,
					"paths":      []string{"/oauth/success"},
					"components": []fiber.Map{{"/": "/oauth/success"}},
				},
			},
		},
	}

	c.Set("Cache-Control", "public, max-age=3600")
	return c.JSON(data)
}

func (h *Handler) AssetLinks(c *fiber.Ctx) error {
	data := []fiber.Map{
		{
			"relation": []string{"delegate_permission/common.handle_all_urls"},
			"target": fiber.Map{
				"namespace":    "android_app",
				"package_name": h.config.AndroidPackageName,
				"sha256_cert_fingerprints": []string{
					h.config.AndroidCertFingerprint,
				},
			},
		},
	}

	c.Set("Cache-Control", "public, max-age=3600")
	return c.JSON(data)
}
