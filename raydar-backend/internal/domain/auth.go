package domain

import "time"

type AuthUser struct {
	ID                 string
	Email              string
	Provider           string
	EmailVerified      bool
	OnboardingComplete bool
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
)
