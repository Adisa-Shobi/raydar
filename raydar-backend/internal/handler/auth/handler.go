package auth

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/token"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	service            *service.AuthService
	logger             *slog.Logger
	userIDSecret       string
	resetSessionExpiry time.Duration
	// pool is used by RequireAuth/RequireScope to open the per-request RLS tx.
	// May be nil in tests that don't touch the DB; middleware then skips the
	// tx step.
	pool *pgxpool.Pool
}

func NewHandler(svc *service.AuthService, logger *slog.Logger, userIDSecret string, pool *pgxpool.Pool, resetSessionExpiry time.Duration) *Handler {
	return &Handler{
		service:            svc,
		logger:             logger,
		userIDSecret:       userIDSecret,
		pool:               pool,
		resetSessionExpiry: resetSessionExpiry,
	}
}

func (h *Handler) toUserResponse(u *domain.AuthUser) userResponse {
	return userResponse{
		ID:                 u.ID,
		Name:               u.Name,
		Email:              u.Email,
		Provider:           u.Provider,
		EmailVerified:      u.EmailVerified,
		OnboardingComplete: u.OnboardingComplete,
		HasPassword:        u.HasPassword,
		NotificationTopic:  u.AlertTopic(),
		UserHash:           featureflags.HashUserID(u.ID, h.userIDSecret),
		CreatedAt: func() string {
			if u.CreatedAt.IsZero() {
				return ""
			}
			return u.CreatedAt.UTC().Format(time.RFC3339)
		}(),
	}
}

// RegisterRoutes mounts auth routes. resetRL is applied only to the two
// password-reset endpoints (forgot-password and verify-reset-pin); it typically
// combines the IP and per-email limiters in a single atomic Redis call.
// middleware (variadic) is applied to all other auth routes as group middleware.
func (h *Handler) RegisterRoutes(router fiber.Router, resetRL fiber.Handler, middleware ...fiber.Handler) {
	// General auth routes — group middleware (e.g. IP rate limiter) applies.
	auth := router.Group("/auth", middleware...)
	auth.Post("/signup", h.Signup)
	auth.Post("/login", h.Login)
	auth.Post("/login/social", h.SocialLogin)
	auth.Post("/refresh", h.RefreshToken)
	auth.Post("/reset-password", h.RequireScope(token.ScopePasswordReset), h.ResetPassword)
	auth.Post("/verify-email", h.VerifyEmail)
	auth.Post("/resend-verification", h.ResendVerification)
	auth.Post("/logout", h.RequireAuth(), h.Logout)
	auth.Post("/reactivate", h.Reactivate)

	// Reset routes bypass the group RL and use the combined limiter instead,
	// which checks IP + email atomically in one Redis round-trip.
	reset := router.Group("/auth")
	reset.Post("/forgot-password", resetRL, h.ForgotPassword)
	reset.Post("/verify-reset-pin", resetRL, h.VerifyResetPIN)
}

// --- Request DTOs ---

type signupRequest struct {
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required" notrim:"true"`
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required" notrim:"true"`
}

type socialLoginRequest struct {
	Provider   string `json:"provider" validate:"required"`
	Code       string `json:"code" validate:"required"`
	IDToken    string `json:"id_token"`
	Name       string `json:"name"`
	Reactivate bool   `json:"reactivate"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type forgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type verifyResetPINRequest struct {
	Email string `json:"email" validate:"required,email"`
	Code  string `json:"code" validate:"required"`
}

type resetPasswordRequest struct {
	NewPassword string `json:"new_password" validate:"required" notrim:"true"`
}

type verifyEmailRequest struct {
	Email string `json:"email" validate:"required,email"`
	Code  string `json:"code" validate:"required"`
}

type resendVerificationRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type reactivateRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password"`
}

// --- Response DTOs ---

type authResponse struct {
	User  userResponse  `json:"user"`
	Token tokenResponse `json:"token"`
}

type userResponse struct {
	ID                 string `json:"id"`
	Name               string `json:"name,omitempty"`
	Email              string `json:"email"`
	Provider           string `json:"provider"`
	EmailVerified      bool   `json:"email_verified"`
	OnboardingComplete bool   `json:"onboarding_complete"`
	HasPassword        bool   `json:"has_password"`
	NotificationTopic  string `json:"notification_topic"`
	UserHash           string `json:"user_hash,omitempty"`
	CreatedAt          string `json:"created_at,omitempty"`
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int64  `json:"expires_at"`
	TokenType    string `json:"token_type"`
}

type resetTokenResponse struct {
	ResetToken string `json:"reset_token"`
	ExpiresIn  int    `json:"expires_in"`
}

// --- Handlers ---

func (h *Handler) Signup(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[signupRequest](c)
	if err != nil {
		return nil
	}

	user, _, provErr := h.service.Signup(c.Context(), req.Name, req.Email, req.Password)
	if provErr != nil {
		if provErr.Kind == domain.ErrInternal && provErr.Message == domain.MsgSignupSuccess {
			// Duplicate email — return identical response to prevent enumeration.
			return httputil.NoCacheJSON(c, http.StatusCreated, httputil.MessageResponse{
				Message: domain.MsgVerificationSent,
			})
		}
		if user != nil {
			// Account created but verification dispatch failed — mask the error
			// and let the client retry via POST /auth/resend-verification.
			h.logger.ErrorContext(c.Context(), "signup verification dispatch failed", "error", provErr)
			return httputil.NoCacheJSON(c, http.StatusCreated, httputil.MessageResponse{
				Message: domain.MsgVerificationSent,
			})
		}
		return httputil.WriteProviderError(c, provErr)
	}

	// Success — return the same shape as the duplicate-email case so
	// an attacker cannot distinguish new vs existing accounts.
	return httputil.NoCacheJSON(c, http.StatusCreated, httputil.MessageResponse{
		Message: domain.MsgVerificationSent,
	})
}

func (h *Handler) Login(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[loginRequest](c)
	if err != nil {
		return nil
	}

	user, token, provErr := h.service.Login(c.Context(), req.Email, req.Password)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, authResponse{
		User:  h.toUserResponse(user),
		Token: toTokenResponse(token),
	})
}

func (h *Handler) SocialLogin(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[socialLoginRequest](c)
	if err != nil {
		return nil
	}

	provider := domain.SocialProvider(req.Provider)

	user, token, provErr := h.service.SocialLogin(c.Context(), provider, req.Code, req.IDToken, req.Name, req.Reactivate)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, authResponse{
		User:  h.toUserResponse(user),
		Token: toTokenResponse(token),
	})
}

func (h *Handler) RefreshToken(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[refreshRequest](c)
	if err != nil {
		return nil
	}

	token, provErr := h.service.RefreshToken(c.Context(), req.RefreshToken)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, tokenResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresAt:    token.ExpiresAt.Unix(),
		TokenType:    token.TokenType,
	})
}

func (h *Handler) ForgotPassword(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[forgotPasswordRequest](c)
	if err != nil {
		return nil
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

func (h *Handler) VerifyResetPIN(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[verifyResetPINRequest](c)
	if err != nil {
		return nil
	}

	resetToken, provErr := h.service.VerifyResetPIN(c.Context(), req.Email, req.Code)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, resetTokenResponse{
		ResetToken: resetToken,
		ExpiresIn:  int(h.resetSessionExpiry / time.Second),
	})
}

func (h *Handler) ResetPassword(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[resetPasswordRequest](c)
	if err != nil {
		return nil
	}

	user, _ := c.Locals("user").(*domain.AuthUser)
	resetToken, _ := c.Locals("token").(string)

	provErr := h.service.ResetPassword(c.Context(), user.ID, resetToken, req.NewPassword)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: "Password reset successfully",
	})
}

func (h *Handler) VerifyEmail(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[verifyEmailRequest](c)
	if err != nil {
		return nil
	}

	provErr := h.service.VerifyEmail(c.Context(), req.Email, req.Code)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: "Email verified successfully",
	})
}

func (h *Handler) ResendVerification(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[resendVerificationRequest](c)
	if err != nil {
		return nil
	}

	provErr := h.service.ResendEmailVerification(c.Context(), req.Email)
	if provErr != nil {
		h.logger.ErrorContext(c.Context(), "resend verification error", "error", provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: domain.MsgVerificationSent,
	})
}

func (h *Handler) Logout(c *fiber.Ctx) error {
	token, _ := c.Locals("token").(string)

	provErr := h.service.Logout(c.Context(), token)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{
		Message: "Logged out successfully",
	})
}

func (h *Handler) Reactivate(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[reactivateRequest](c)
	if err != nil {
		return nil
	}

	user, token, provErr := h.service.Reactivate(c.Context(), req.Email, req.Password)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, authResponse{
		User:  h.toUserResponse(user),
		Token: toTokenResponse(token),
	})
}

// --- Helpers ---


func toTokenResponse(t *domain.AuthToken) tokenResponse {
	return tokenResponse{
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
		ExpiresAt:    t.ExpiresAt.Unix(),
		TokenType:    t.TokenType,
	}
}
