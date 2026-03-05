package auth

import (
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/httputil"
	"github.com/shobi/stash-backend/internal/service"
)

type Handler struct {
	service *service.AuthService
	logger  *slog.Logger
}

func NewHandler(svc *service.AuthService, logger *slog.Logger) *Handler {
	return &Handler{
		service: svc,
		logger:  logger,
	}
}

func (h *Handler) RegisterRoutes(router fiber.Router, middleware ...fiber.Handler) {
	auth := router.Group("/auth", middleware...)
	auth.Post("/signup", h.Signup)
	auth.Post("/login", h.Login)
	auth.Post("/login/social", h.SocialLogin)
	auth.Post("/refresh", h.RefreshToken)
	auth.Post("/forgot-password", h.ForgotPassword)
	auth.Post("/reset-password", h.ResetPassword)
	auth.Post("/logout", h.RequireAuth(), h.Logout)
}

// --- Request DTOs ---

type signupRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type socialLoginRequest struct {
	Provider string `json:"provider"`
	Code     string `json:"code"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

type resetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

// --- Response DTOs ---

type authResponse struct {
	User  userResponse  `json:"user"`
	Token tokenResponse `json:"token"`
}

type userResponse struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	Provider      string `json:"provider"`
	EmailVerified bool   `json:"email_verified"`
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int64  `json:"expires_at"`
	TokenType    string `json:"token_type"`
}

// --- Handlers ---

func (h *Handler) Signup(c *fiber.Ctx) error {
	var req signupRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "invalid request body",
			},
		})
	}

	if req.Email == "" || req.Password == "" {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "email and password are required",
			},
		})
	}

	user, token, provErr := h.service.Signup(c.Context(), req.Email, req.Password)
	if provErr != nil {
		// Enumeration safety: duplicate email returns ErrInternal with
		// Message == MsgSignupSuccess. Return 201 with generic success.
		if provErr.Kind == domain.ErrInternal && provErr.Message == domain.MsgSignupSuccess {
			return httputil.NoCacheJSON(c, http.StatusCreated, httputil.MessageResponse{
				Message: domain.MsgSignupSuccess,
			})
		}
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusCreated, authResponse{
		User:  toUserResponse(user),
		Token: toTokenResponse(token),
	})
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "invalid request body",
			},
		})
	}

	if req.Email == "" || req.Password == "" {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "email and password are required",
			},
		})
	}

	user, token, provErr := h.service.Login(c.Context(), req.Email, req.Password)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, authResponse{
		User:  toUserResponse(user),
		Token: toTokenResponse(token),
	})
}

func (h *Handler) SocialLogin(c *fiber.Ctx) error {
	var req socialLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "invalid request body",
			},
		})
	}

	if req.Provider == "" || req.Code == "" {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "provider and code are required",
			},
		})
	}

	provider := domain.SocialProvider(req.Provider)

	user, token, provErr := h.service.SocialLogin(c.Context(), provider, req.Code)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, authResponse{
		User:  toUserResponse(user),
		Token: toTokenResponse(token),
	})
}

func (h *Handler) RefreshToken(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "invalid request body",
			},
		})
	}

	if req.RefreshToken == "" {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "refresh_token is required",
			},
		})
	}

	token, provErr := h.service.RefreshToken(c.Context(), req.RefreshToken)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, tokenResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresAt:    token.ExpiresAt.Unix(),
		TokenType:    token.TokenType,
	})
}

func (h *Handler) ForgotPassword(c *fiber.Ctx) error {
	var req forgotPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "invalid request body",
			},
		})
	}

	if req.Email == "" {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "email is required",
			},
		})
	}

	// Enumeration safety: always return 200 regardless of outcome.
	provErr := h.service.ForgotPassword(c.Context(), req.Email)
	if provErr != nil {
		h.logger.ErrorContext(c.Context(), "forgot password error", "error", provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: domain.MsgPasswordResetSent,
	})
}

func (h *Handler) ResetPassword(c *fiber.Ctx) error {
	var req resetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "invalid request body",
			},
		})
	}

	if req.Token == "" || req.NewPassword == "" {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "token and new_password are required",
			},
		})
	}

	provErr := h.service.ResetPassword(c.Context(), req.Token, req.NewPassword)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: "Password reset successfully",
	})
}

func (h *Handler) Logout(c *fiber.Ctx) error {
	token, _ := c.Locals("token").(string)

	provErr := h.service.Logout(c.Context(), token)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: "Logged out successfully",
	})
}

// --- Helpers ---

func toUserResponse(u *domain.AuthUser) userResponse {
	return userResponse{
		ID:            u.ID,
		Email:         u.Email,
		Provider:      u.Provider,
		EmailVerified: u.EmailVerified,
	}
}

func toTokenResponse(t *domain.AuthToken) tokenResponse {
	return tokenResponse{
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
		ExpiresAt:    t.ExpiresAt.Unix(),
		TokenType:    t.TokenType,
	}
}
