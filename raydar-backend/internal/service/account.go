package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
	mailerPkg "github.com/shobi/raydar-backend/internal/mailer"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/otp"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"github.com/shobi/raydar-backend/internal/repository/user"
)

const deletionCodeExpiry = 10 * time.Minute

func errOTPInvalid() *domain.ProviderError {
	return &domain.ProviderError{
		Kind:      domain.ErrAuthentication,
		Provider:  "account",
		Operation: "DeleteAccount",
		Message:   "invalid or expired code",
		Code:      "OTP_INVALID",
	}
}

func errStepUpInvalidCredentials(cause *domain.ProviderError) *domain.ProviderError {
	return &domain.ProviderError{
		Kind:      domain.ErrAuthentication,
		Provider:  "account",
		Operation: "DeleteAccount",
		Message:   domain.MsgInvalidCredentials,
		Code:      "AUTHENTICATION_ERROR",
		Cause:     cause,
	}
}

// AccountService owns the account-deletion lifecycle.
type AccountService struct {
	users     user.Repository
	authSvc   *AuthService
	mail      *mailerPkg.Service
	oauthRepo oauthrepo.Repository
	oauthSvc  *OAuthService
	otp       otp.Store
	pool      *pgxpool.Pool
	logger    *slog.Logger
}

// WithOAuthDeps sets the OAuth repository and service used for grant revocation
// at purge time. Called from server.go after the OAuth block is wired.
func (s *AccountService) WithOAuthDeps(repo oauthrepo.Repository, svc *OAuthService) {
	s.oauthRepo = repo
	s.oauthSvc = svc
}

func NewAccountService(
	users user.Repository,
	authSvc *AuthService,
	mail *mailerPkg.Service,
	oauthRepo oauthrepo.Repository,
	oauthSvc *OAuthService,
	otpStore otp.Store,
	pool *pgxpool.Pool,
	logger *slog.Logger,
) *AccountService {
	return &AccountService{
		users:     users,
		authSvc:   authSvc,
		mail:      mail,
		oauthRepo: oauthRepo,
		oauthSvc:  oauthSvc,
		otp:       otpStore,
		pool:      pool,
		logger:    logger,
	}
}

// RequestDeletionCode issues and emails an OTP for social-only account deletion
// step-up. Password accounts are silently skipped (they use their password).
// Always returns nil — enumeration-safe from the caller's perspective.
func (s *AccountService) RequestDeletionCode(ctx context.Context, userID string) *domain.ProviderError {
	var u *user.User
	if err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		u, err = s.users.FindByID(ctx, userID)
		return err
	}); err != nil {
		s.logger.WarnContext(ctx, "RequestDeletionCode: lookup failed", "user_id", userID, "error", err)
		return nil
	}
	if u == nil {
		return nil
	}

	// Password accounts step up with their password; no OTP needed.
	if u.PasswordHash != nil {
		return nil
	}

	code, err := s.otp.Issue(ctx, userID, otp.PurposeAccountDeletion, deletionCodeExpiry)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to issue deletion OTP", "user_id", userID, "error", err)
		return nil
	}

	go s.mail.SendAccountDeletion(context.WithoutCancel(ctx), u.Email, code)
	return nil
}

// DeleteAccount performs step-up re-auth, soft-deletes the account, and
// revokes all active sessions. Returns purge_at on success.
// password is used for password accounts; code for social-only (OTP step-up).
func (s *AccountService) DeleteAccount(ctx context.Context, userID string, password, code *string) (purgeAt time.Time, _ *domain.ProviderError) {
	var u *user.User
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		u, err = s.users.FindByID(ctx, userID)
		return err
	})
	if err != nil {
		return time.Time{}, domain.NewInternalError("account", "DeleteAccount", err)
	}
	if u == nil {
		return time.Time{}, domain.NewNotFoundError("account", "DeleteAccount", fmt.Errorf("user not found"))
	}

	if u.DeletedAt != nil {
		// Already soft-deleted — idempotent; return existing purge_at.
		return u.DeletedAt.Add(domain.GraceWindow), nil
	}

	// Step-up re-authentication.
	if u.PasswordHash != nil {
		if password == nil || *password == "" {
			return time.Time{}, errStepUpInvalidCredentials(nil)
		}
		if provErr := s.authSvc.VerifyPasswordCredential(ctx, u.Email, *password); provErr != nil {
			return time.Time{}, provErr
		}
	} else {
		// Social-only: OTP step-up.
		if code == nil || *code == "" {
			return time.Time{}, errOTPInvalid()
		}
		if err := s.otp.Consume(ctx, userID, *code, otp.PurposeAccountDeletion); err != nil {
			if errors.Is(err, otp.ErrInvalidCode) {
				return time.Time{}, errOTPInvalid()
			}
			return time.Time{}, domain.NewInternalError("account", "DeleteAccount", err)
		}
	}

	if err := rls.Do(ctx, func(ctx context.Context) error {
		return s.users.SoftDelete(ctx, userID)
	}); err != nil {
		return time.Time{}, domain.NewInternalError("account", "DeleteAccount", err)
	}

	// Revoke all active sessions immediately (best-effort; log failures).
	if provErr := s.authSvc.RevokeAllUserSessions(ctx, userID); provErr != nil {
		s.logger.ErrorContext(ctx, "session revocation failed during account deletion", "user_id", userID, "error", provErr)
	}

	// Re-fetch the user to obtain the DB-written deleted_at, so purge_at is
	// anchored to the same timestamp the purge ticker will use.
	var fresh *user.User
	err = rls.Do(ctx, func(ctx context.Context) error {
		var err error
		fresh, err = s.users.FindByID(ctx, userID)
		return err
	})
	if err != nil || fresh == nil || fresh.DeletedAt == nil {
		return time.Time{}, domain.NewInternalError("account", "DeleteAccount",
			fmt.Errorf("re-fetching user after soft-delete: %w", err))
	}
	return fresh.DeletedAt.Add(domain.GraceWindow), nil
}

// PurgeExpired hard-deletes users whose grace window has elapsed, revoking
// OAuth grants (Google + Apple) per user before the cascade delete fires.
// Returns counts of purged rows, total candidates, and best-effort revocation failures.
func (s *AccountService) PurgeExpired(ctx context.Context) (purged int, candidates int, revokeFailures int) {
	cutoff := time.Now().UTC().Add(-domain.GraceWindow)

	var ids []string
	err := rls.RunAsAdmin(ctx, s.pool, func(ctx context.Context) error {
		var err error
		ids, err = s.users.PurgeDeletedBefore(ctx, cutoff)
		return err
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "purge: querying candidates failed", "error", err)
		return
	}
	candidates = len(ids)

	for _, id := range ids {
		// Revoke Google OAuth grants before cascade delete removes the tokens.
		if s.oauthRepo != nil && s.oauthSvc != nil {
			conns, listErr := s.oauthRepo.ListProviders(ctx, id)
			if listErr != nil {
				s.logger.ErrorContext(ctx, "purge: listing oauth connections", "user_id", id, "error", listErr)
				revokeFailures++
			} else {
				for _, conn := range conns {
					if provErr := s.oauthSvc.Disconnect(ctx, id, conn.Provider); provErr != nil {
						s.logger.ErrorContext(ctx, "purge: oauth revocation failed", "user_id", id, "provider", conn.Provider, "error", provErr)
						revokeFailures++
					}
				}
			}
		}

		// Revoke Apple Sign In grant (App Store 5.1.1(v)).
		if provErr := s.authSvc.RevokeSocialGrants(ctx, id); provErr != nil {
			s.logger.ErrorContext(ctx, "purge: apple grant revocation failed", "user_id", id, "error", provErr)
			revokeFailures++
		}

		// M8 audit: log erasure per user (ID prefix only — no raw PII).
		s.logger.InfoContext(ctx, "purge: erasing user",
			"user_id_prefix", safePrefix(id),
			"purge_time", time.Now().UTC().Format(time.RFC3339))
	}

	if len(ids) == 0 {
		return
	}

	// raydar_api has no direct grant on users; raydar_admin does (000024).
	var rowsAffected int64
	err = rls.RunAsAdmin(ctx, s.pool, func(ctx context.Context) error {
		tag, err := database.From(ctx, s.pool).Exec(ctx, `DELETE FROM users WHERE deleted_at < $1`, cutoff)
		rowsAffected = tag.RowsAffected()
		return err
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "purge: hard-delete failed", "error", err)
		return
	}
	purged = int(rowsAffected)
	return
}

func safePrefix(id string) string {
	if len(id) < 8 {
		return id
	}
	return id[:8]
}
