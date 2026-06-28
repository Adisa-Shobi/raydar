package custom_test

import (
	"context"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/provider/auth/custom/otp"
)

const testFloor = 80 * time.Millisecond

// assertPadsToFloor runs fn and asserts that real wall-clock elapsed >= floor/2.
// We use floor/2 as the threshold to allow for timer jitter while still catching
// a zero-sleep path.
func assertPadsToFloor(t *testing.T, floor time.Duration, fn func()) {
	t.Helper()
	start := time.Now()
	fn()
	elapsed := time.Since(start)
	if elapsed < floor/2 {
		t.Errorf("elapsed = %v, want >= %v (timing floor not applied)", elapsed, floor/2)
	}
}

func TestVerifyEmailPadsToTimingFloor(t *testing.T) {
	env := newTestEnvWithTimingFloor(t, testFloor)
	ctx := context.Background()

	user, _, provErr := env.provider.Signup(ctx, "Test User", "alice@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}
	_, provErr = env.provider.RequestEmailVerification(ctx, user.ID)
	if provErr != nil {
		t.Fatalf("RequestEmailVerification: %v", provErr)
	}
	code := env.otpStore.extractUnusedCode(t, otp.PurposeEmailVerification)

	assertPadsToFloor(t, testFloor, func() {
		if err := env.provider.VerifyEmail(ctx, "alice@example.com", code); err != nil {
			t.Errorf("VerifyEmail: %v", err)
		}
	})
}

func TestVerifyResetPINPadsToTimingFloor(t *testing.T) {
	env := newTestEnvWithTimingFloor(t, testFloor)
	ctx := context.Background()

	user := signupAndVerify(t, env, ctx, "bob@example.com", "strongpass123")
	_, provErr := env.provider.ForgotPassword(ctx, user.Email)
	if provErr != nil {
		t.Fatalf("ForgotPassword: %v", provErr)
	}
	code := env.otpStore.extractUnusedCode(t, otp.PurposePasswordReset)

	assertPadsToFloor(t, testFloor, func() {
		_, err := env.provider.VerifyResetPIN(ctx, "bob@example.com", code)
		if err != nil {
			t.Errorf("VerifyResetPIN: %v", err)
		}
	})
}

func TestResendEmailVerificationPadsToTimingFloor(t *testing.T) {
	env := newTestEnvWithTimingFloor(t, testFloor)
	ctx := context.Background()

	user, _, provErr := env.provider.Signup(ctx, "Test User", "carol@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}

	assertPadsToFloor(t, testFloor, func() {
		_, err := env.provider.ResendEmailVerification(ctx, user.Email)
		if err != nil {
			t.Errorf("ResendEmailVerification: %v", err)
		}
	})
}

func TestTimingFloorDisabledWhenZero(t *testing.T) {
	env := newTestEnv(t) // floor = 0 (disabled)
	ctx := context.Background()

	user, _, provErr := env.provider.Signup(ctx, "Test User", "dave@example.com", "strongpass123")
	if provErr != nil {
		t.Fatalf("Signup: %v", provErr)
	}
	_, provErr = env.provider.RequestEmailVerification(ctx, user.ID)
	if provErr != nil {
		t.Fatalf("RequestEmailVerification: %v", provErr)
	}
	code := env.otpStore.extractUnusedCode(t, otp.PurposeEmailVerification)

	// With floor=0, the call should complete well under 50ms (no artificial padding).
	start := time.Now()
	_ = env.provider.VerifyEmail(ctx, "dave@example.com", code)
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		t.Errorf("elapsed = %v with floor=0; expected fast path (< 50ms)", elapsed)
	}
}
