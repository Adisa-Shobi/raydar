package user

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	service    *service.UserSettingsService
	accountSvc *service.AccountService
}

func NewHandler(svc *service.UserSettingsService, accountSvc *service.AccountService) *Handler {
	return &Handler{service: svc, accountSvc: accountSvc}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler, deletionRL ...fiber.Handler) {
	u := router.Group("/user", requireAuth)
	u.Get("/settings", h.GetSettings)
	u.Patch("/settings", h.UpdateSettings)
	u.Post("/onboarding-complete", h.CompleteOnboarding)

	// Each chain gets its own backing slice to prevent append aliasing.
	chain := func(h fiber.Handler) []fiber.Handler {
		return append(append([]fiber.Handler{}, deletionRL...), h)
	}
	u.Post("/deletion/request-code", chain(h.RequestDeletionCode)...)
	u.Delete("", chain(h.DeleteAccount)...)
}

// --- Request / Response DTOs ---

type deleteAccountRequest struct {
	Password *string `json:"password"`
	Code     *string `json:"code"`
}

type deleteAccountResponse struct {
	Message string `json:"message"`
	PurgeAt string `json:"purge_at"`
}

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

	settings, provErr := h.service.Get(c.UserContext(), user.ID)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toSettingsResponse(settings))
}

func (h *Handler) CompleteOnboarding(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	provErr := h.service.CompleteOnboarding(c.UserContext(), user.ID)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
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

	settings, provErr := h.service.Update(c.UserContext(), user.ID, params)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toSettingsResponse(settings))
}

func (h *Handler) RequestDeletionCode(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	// Enumeration-safe: always return 200 regardless of account type or internal errors.
	_ = h.accountSvc.RequestDeletionCode(c.UserContext(), user.ID)

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: domain.MsgDeletionCodeSent,
	})
}

func (h *Handler) DeleteAccount(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[deleteAccountRequest](c)
	if err != nil {
		return nil
	}

	user := c.Locals("user").(*domain.AuthUser)

	purgeAt, provErr := h.accountSvc.DeleteAccount(c.UserContext(), user.ID, req.Password, req.Code)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, deleteAccountResponse{
		Message: domain.MsgAccountDeletionWarning,
		PurgeAt: purgeAt.UTC().Format(time.RFC3339),
	})
}
