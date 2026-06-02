package user

import (
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	service *service.UserSettingsService
}

func NewHandler(svc *service.UserSettingsService) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	u := router.Group("/user", requireAuth)
	u.Get("/settings", h.GetSettings)
	u.Patch("/settings", h.UpdateSettings)
	u.Post("/onboarding-complete", h.CompleteOnboarding)
}

// --- Request / Response DTOs ---

type updateSettingsRequest struct {
	Timezone                *string                         `json:"timezone"`
	DateFormat              *string                         `json:"date_format"`
	BaseCurrency            *string                         `json:"base_currency"`
	CountryOfResidence      *string                         `json:"country_of_residence" validate:"omitempty,iso3166_1_alpha2"`
	CountriesOfBanking      *[]string                       `json:"countries_of_banking" validate:"omitempty,dive,iso3166_1_alpha2"`
	NotificationPreferences *domain.NotificationPreferences `json:"notification_preferences"`
}

type settingsResponse struct {
	Timezone                string                         `json:"timezone"`
	DateFormat              string                         `json:"date_format"`
	BaseCurrency            string                         `json:"base_currency"`
	CountryOfResidence      string                         `json:"country_of_residence"`
	CountriesOfBanking      []string                       `json:"countries_of_banking"`
	NotificationPreferences domain.NotificationPreferences `json:"notification_preferences"`
}

func toSettingsResponse(s *domain.UserSettings) settingsResponse {
	banking := s.CountriesOfBanking
	if banking == nil {
		banking = []string{}
	}
	return settingsResponse{
		Timezone:                s.Timezone,
		DateFormat:              s.DateFormat,
		BaseCurrency:            s.BaseCurrency,
		CountryOfResidence:      s.CountryOfResidence,
		CountriesOfBanking:      banking,
		NotificationPreferences: s.NotificationPreferences,
	}
}

// --- Handlers ---

func (h *Handler) GetSettings(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	settings, provErr := h.service.Get(c.Context(), user.ID)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toSettingsResponse(settings))
}

func (h *Handler) CompleteOnboarding(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	provErr := h.service.CompleteOnboarding(c.Context(), user.ID)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: "Onboarding completed successfully",
	})
}

func (h *Handler) UpdateSettings(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[updateSettingsRequest](c)
	if err != nil {
		return nil
	}

	user := c.Locals("user").(*domain.AuthUser)

	if req.NotificationPreferences != nil {
		if err := req.NotificationPreferences.Validate(); err != nil {
			return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
				Error: httputil.ErrorBody{
					Code:    "VALIDATION_ERROR",
					Message: err.Error(),
				},
			})
		}
	}

	params := domain.UpdateSettingsParams{
		Timezone:                req.Timezone,
		DateFormat:              req.DateFormat,
		BaseCurrency:            req.BaseCurrency,
		CountryOfResidence:      req.CountryOfResidence,
		CountriesOfBanking:      req.CountriesOfBanking,
		NotificationPreferences: req.NotificationPreferences,
	}

	settings, provErr := h.service.Update(c.Context(), user.ID, params)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toSettingsResponse(settings))
}
