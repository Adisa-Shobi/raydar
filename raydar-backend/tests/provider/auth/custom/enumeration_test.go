package custom_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom"
)

func TestErrInvalidCredentials(t *testing.T) {
	cause := errors.New("user not found")
	provErr := custom.ErrInvalidCredentials(cause)

	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
	if provErr.Message != custom.MsgInvalidCredentials {
		t.Errorf("Message = %q, want %q", provErr.Message, custom.MsgInvalidCredentials)
	}
	if provErr.Cause != cause {
		t.Error("Cause should be preserved for internal logging")
	}
}

func TestErrInvalidCredentialsSameForDifferentCauses(t *testing.T) {
	noUser := custom.ErrInvalidCredentials(errors.New("user not found"))
	badPass := custom.ErrInvalidCredentials(errors.New("wrong password"))

	if noUser.Message != badPass.Message {
		t.Error("message should be identical regardless of cause")
	}
	if noUser.Kind != badPass.Kind {
		t.Error("kind should be identical regardless of cause")
	}
}

func TestErrSignupFailed(t *testing.T) {
	cause := errors.New("duplicate email")
	provErr := custom.ErrSignupFailed(cause)

	if provErr.Message != custom.MsgSignupSuccess {
		t.Errorf("Message = %q, want %q (same shape as success)", provErr.Message, custom.MsgSignupSuccess)
	}
	if provErr.Cause != cause {
		t.Error("Cause should be preserved for internal logging")
	}
}

func TestTimedResponsePadsShortExecution(t *testing.T) {
	clock := newTestClock()
	floor := 500 * time.Millisecond

	realStart := time.Now()
	result, provErr := custom.TimedResponse(
		context.Background(),
		floor,
		clock.Now,
		func() (string, *domain.ProviderError) {
			// Simulate fast path (user not found -> no Argon2id)
			clock.Advance(10 * time.Millisecond)
			return "ok", nil
		},
	)
	realElapsed := time.Since(realStart)

	if result != "ok" || provErr != nil {
		t.Fatalf("unexpected result: %q, %v", result, provErr)
	}
	if realElapsed < floor-50*time.Millisecond {
		t.Errorf("elapsed = %v, should be padded to ~%v", realElapsed, floor)
	}
}

func TestTimedResponseDoesNotPadSlowExecution(t *testing.T) {
	clock := newTestClock()
	floor := 200 * time.Millisecond

	realStart := time.Now()
	result, _ := custom.TimedResponse(
		context.Background(),
		floor,
		clock.Now,
		func() (string, *domain.ProviderError) {
			// Simulate slow path that exceeds the floor
			clock.Advance(300 * time.Millisecond)
			return "ok", nil
		},
	)
	realElapsed := time.Since(realStart)

	if result != "ok" {
		t.Fatalf("unexpected result: %q", result)
	}
	// Should return almost immediately since fn already exceeded the floor
	if realElapsed > 100*time.Millisecond {
		t.Errorf("elapsed = %v, should not add extra padding when fn exceeds floor", realElapsed)
	}
}

func TestTimedResponseRespectsContextCancellation(t *testing.T) {
	clock := newTestClock()
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	realStart := time.Now()
	_, _ = custom.TimedResponse(
		ctx,
		5*time.Second,
		clock.Now,
		func() (string, *domain.ProviderError) {
			clock.Advance(1 * time.Millisecond)
			return "ok", nil
		},
	)
	realElapsed := time.Since(realStart)

	if realElapsed > time.Second {
		t.Errorf("elapsed = %v, should have exited early on context cancellation", realElapsed)
	}
}

func TestTimedResponsePreservesError(t *testing.T) {
	clock := newTestClock()
	expectedErr := custom.ErrInvalidCredentials(nil)

	_, provErr := custom.TimedResponse(
		context.Background(),
		100*time.Millisecond,
		clock.Now,
		func() (string, *domain.ProviderError) {
			clock.Advance(10 * time.Millisecond)
			return "", expectedErr
		},
	)

	if provErr != expectedErr {
		t.Error("error should be passed through unchanged")
	}
}
