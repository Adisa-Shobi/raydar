package domain

import "time"

type AuthUser struct {
	ID                 string
	Name               string
	Email              string
	Provider           string
	EmailVerified      bool
	OnboardingComplete bool
	HasPassword        bool
	CreatedAt          time.Time
}

func (u *AuthUser) AlertTopic() string {
	return AlertTopicForUser(u.ID)
}

// AlertTopicForUser is the per-user push topic, derivable from a bare user ID
// without constructing an AuthUser.
func AlertTopicForUser(userID string) string {
	return "user-" + userID + "-alerts"
}

type AuthToken struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	TokenType    string
}

type SocialProvider string

const (
	SocialGoogle SocialProvider = "google"
	SocialApple  SocialProvider = "apple"
)

// Enumeration-safe user-facing messages shared across providers and handlers.
const (
	MsgSignupSuccess      = "Account created successfully"
	MsgPasswordResetSent  = "If that email exists, we've sent a reset link"
	MsgInvalidCredentials = "Invalid email or password"
	MsgSocialLoginFailed  = "Social login failed"
	MsgEmailNotVerified   = "Email not verified"
	MsgVerificationSent   = "Verification code sent"
	MsgDeletionCodeSent   = "If your account exists, a deletion code has been sent"
	// MsgAccountDeletionWarning is echoed in the DELETE /user response to remind
	// users that deleting their Raydar account does not cancel store subscriptions.
	MsgAccountDeletionWarning = "Your account has been scheduled for deletion. " +
		"Deleting your Raydar account does not cancel any active App Store or Google Play subscriptions. " +
		"Please cancel those separately."
)

// GraceWindow is the account-deletion recovery window. Purge fires after this
// duration; purge_at = deleted_at + GraceWindow. One constant ensures the
// client-displayed deadline can never drift from the actual purge cutoff.
const GraceWindow = 30 * 24 * time.Hour
