package wellknown

import (
	"github.com/gofiber/fiber/v2"
	"github.com/shobi/raydar-backend/internal/core/config"
)

type Handler struct {
	config      config.ServerConfig
	appleTeamID string
}

func NewHandler(cfg config.ServerConfig, appleTeamID string) *Handler {
	return &Handler{
		config:      cfg,
		appleTeamID: appleTeamID,
	}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/.well-known/apple-app-site-association", h.AppleAppSiteAssociation)
	router.Get("/.well-known/assetlinks.json", h.AssetLinks)
}

func (h *Handler) AppleAppSiteAssociation(c *fiber.Ctx) error {
	details := make([]fiber.Map, 0, len(h.config.IOSAppBundleIDs))
	for _, bundleID := range h.config.IOSAppBundleIDs {
		appIDStr := h.appleTeamID + "." + bundleID
		details = append(details, fiber.Map{
			"appID":      appIDStr,
			"paths":      []string{"*"},
			"appIDs":     []string{appIDStr},
			"components": []fiber.Map{{"/": "/*"}},
		})
	}

	data := fiber.Map{
		"applinks": fiber.Map{
			"apps":    []string{},
			"details": details,
		},
	}

	c.Set("Cache-Control", "public, max-age=3600")
	return c.JSON(data)
}

func (h *Handler) AssetLinks(c *fiber.Ctx) error {
	data := make([]fiber.Map, 0, len(h.config.AndroidPackageNames))
	for _, pkg := range h.config.AndroidPackageNames {
		data = append(data, fiber.Map{
			"relation": []string{"delegate_permission/common.handle_all_urls"},
			"target": fiber.Map{
				"namespace":                "android_app",
				"package_name":             pkg,
				"sha256_cert_fingerprints": []string{h.config.AndroidCertFingerprint},
			},
		})
	}

	c.Set("Cache-Control", "public, max-age=3600")
	return c.JSON(data)
}
