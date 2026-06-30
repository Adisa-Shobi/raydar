package custom_test

import (
	"context"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/social"
)

// ---------------------------------------------------------------------------
// Reactivate — authentication bypass tests (§1)
// ---------------------------------------------------------------------------

// TestReactivate_ActiveAccount_EmptyPassword asserts that Reactivate rejects
// an empty password for an active account — no token must be issued.
// This is the critical bypass fix: the old code issued tokens with no check
// when deleted_at == nil.
func TestReactivate_ActiveAccount_EmptyPassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	email, pw := "alice@example.com", "SuperSecret99!"
	signupAndVerify(t, env, ctx, email, pw)

	_, _, provErr := env.provider.Reactivate(ctx, email, "")
	if provErr == nil {
		t.Fatal("expected error for empty password, got nil — auth bypass possible")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

// TestReactivate_ActiveAccount_WrongPassword verifies wrong-password rejection
// for an active account.
func TestReactivate_ActiveAccount_WrongPassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	email, pw := "bob@example.com", "SuperSecret99!"
	signupAndVerify(t, env, ctx, email, pw)

	_, _, provErr := env.provider.Reactivate(ctx, email, "WrongPass99!")
	if provErr == nil {
		t.Fatal("expected error for wrong password, got nil")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

// TestReactivate_ActiveAccount_ValidPassword verifies idempotent success:
// correct password on an already-active account returns a fresh session.
func TestReactivate_ActiveAccount_ValidPassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	email, pw := "carol@example.com", "SuperSecret99!"
	signupAndVerify(t, env, ctx, email, pw)

	u, tok, provErr := env.provider.Reactivate(ctx, email, pw)
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if u == nil || tok == nil {
		t.Fatal("expected AuthUser and AuthToken, got nil")
	}
	if tok.AccessToken == "" || tok.RefreshToken == "" {
		t.Error("expected non-empty access and refresh tokens")
	}
}

// TestReactivate_PendingDeletion_ValidPassword verifies the grace-window
// restore path: correct password on a soft-deleted account clears deleted_at
// and issues a session.
func TestReactivate_PendingDeletion_ValidPassword(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	email, pw := "dave@example.com", "SuperSecret99!"
	u := signupAndVerify(t, env, ctx, email, pw)
	env.users.softDelete(u.ID)

	restored, tok, provErr := env.provider.Reactivate(ctx, email, pw)
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if restored == nil || tok == nil {
		t.Fatal("expected AuthUser and AuthToken after reactivation")
	}

	fresh, err := env.users.FindByID(ctx, u.ID)
	if err != nil || fresh == nil {
		t.Fatalf("FindByID: %v", err)
	}
	if fresh.DeletedAt != nil {
		t.Error("expected DeletedAt to be nil after Reactivate, still set")
	}
}

// TestReactivate_SocialOnly_Rejected verifies that social-only accounts
// cannot use the password Reactivate endpoint; they reactivate via SocialLogin.
func TestReactivate_SocialOnly_Rejected(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	email := "eve@example.com"
	env.users.addSocialUser(email)

	_, _, provErr := env.provider.Reactivate(ctx, email, "anything")
	if provErr == nil {
		t.Fatal("expected error for social-only account, got nil")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

// TestReactivate_UnknownEmail_ReturnsAccountGone verifies that an unknown
// email returns the ACCOUNT_GONE error code.
func TestReactivate_UnknownEmail_ReturnsAccountGone(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, _, provErr := env.provider.Reactivate(ctx, "ghost@example.com", "anything")
	if provErr == nil {
		t.Fatal("expected error for unknown email, got nil")
		return
	}
	if provErr.Code != "ACCOUNT_GONE" {
		t.Errorf("Code = %q, want ACCOUNT_GONE", provErr.Code)
	}
}

// ---------------------------------------------------------------------------
// SocialLogin — pending-deletion behaviour (§4)
// ---------------------------------------------------------------------------

// TestSocialLogin_PendingDeletion_Blocked verifies that a social login with
// reactivate=false returns ACCOUNT_PENDING_DELETION when the account is soft-deleted.
func TestSocialLogin_PendingDeletion_Blocked(t *testing.T) {
	subject := "apple-sub-blocked"
	email := "frank@example.com"
	verifier := &memSocialVerifier{
		identity: &social.Identity{
			Subject:       subject,
			Email:         email,
			EmailVerified: true,
		},
	}
	env := newSocialTestEnv(t, map[domain.SocialProvider]social.Verifier{
		domain.SocialApple: verifier,
	})
	ctx := context.Background()

	// First social login — creates the account.
	_, _, err := env.provider.SocialLogin(ctx, domain.SocialApple, "code-1", "", "", false)
	if err != nil {
		t.Fatalf("initial SocialLogin: %v", err)
	}

	// Soft-delete the account.
	userID := env.users.byEmail[email]
	env.users.softDelete(userID)

	// Social login without reactivate flag must return ACCOUNT_PENDING_DELETION.
	_, _, provErr := env.provider.SocialLogin(ctx, domain.SocialApple, "code-2", "", "", false)
	if provErr == nil {
		t.Fatal("expected ACCOUNT_PENDING_DELETION error, got nil")
		return
	}
	if provErr.Code != "ACCOUNT_PENDING_DELETION" {
		t.Errorf("Code = %q, want ACCOUNT_PENDING_DELETION", provErr.Code)
	}
}

// TestSocialLogin_PendingDeletion_Reactivates verifies that reactivate=true
// cancels a pending deletion and returns a valid session.
func TestSocialLogin_PendingDeletion_Reactivates(t *testing.T) {
	subject := "apple-sub-reactivate"
	email := "george@example.com"
	verifier := &memSocialVerifier{
		identity: &social.Identity{
			Subject:       subject,
			Email:         email,
			EmailVerified: true,
		},
	}
	env := newSocialTestEnv(t, map[domain.SocialProvider]social.Verifier{
		domain.SocialApple: verifier,
	})
	ctx := context.Background()

	// First social login — creates the account.
	_, _, err := env.provider.SocialLogin(ctx, domain.SocialApple, "code-1", "", "", false)
	if err != nil {
		t.Fatalf("initial SocialLogin: %v", err)
	}

	// Soft-delete the account.
	userID := env.users.byEmail[email]
	env.users.softDelete(userID)

	// Social login with reactivate=true must restore the account.
	u, tok, provErr := env.provider.SocialLogin(ctx, domain.SocialApple, "code-2", "", "", true)
	if provErr != nil {
		t.Fatalf("SocialLogin(reactivate=true) returned error: %v", provErr)
	}
	if u == nil || tok == nil {
		t.Fatal("expected AuthUser and AuthToken after reactivation")
	}

	fresh, _ := env.users.FindByID(ctx, userID)
	if fresh == nil || fresh.DeletedAt != nil {
		t.Error("expected DeletedAt to be nil after SocialLogin reactivation")
	}
}
