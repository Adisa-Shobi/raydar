package fcm_test

import (
	"context"
	"errors"
	"testing"

	"firebase.google.com/go/v4/messaging"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/notification/fcm"
)

type mockSender struct {
	messageID string
	err       error
}

func (m *mockSender) Send(_ context.Context, _ *messaging.Message) (string, error) {
	return m.messageID, m.err
}

func newTestProvider(s *mockSender) *fcm.Provider {
	return fcm.NewTestProvider(s)
}

// --- Name ---

func TestName(t *testing.T) {
	p := newTestProvider(&mockSender{})
	if p.Name() != "fcm" {
		t.Errorf("Name() = %q, want %q", p.Name(), "fcm")
	}
}

// --- SupportsType ---

func TestSupportsType_Push(t *testing.T) {
	p := newTestProvider(&mockSender{})
	if !p.SupportsType(domain.NotificationPush) {
		t.Error("SupportsType(NotificationPush) = false, want true")
	}
}

func TestSupportsType_SMS(t *testing.T) {
	p := newTestProvider(&mockSender{})
	if p.SupportsType(domain.NotificationSMS) {
		t.Error("SupportsType(NotificationSMS) = true, want false")
	}
}

func TestSupportsType_Email(t *testing.T) {
	p := newTestProvider(&mockSender{})
	if p.SupportsType(domain.NotificationEmail) {
		t.Error("SupportsType(NotificationEmail) = true, want false")
	}
}

// --- CheckStatus ---

func TestCheckStatus_ReturnsValidationError(t *testing.T) {
	p := newTestProvider(&mockSender{})

	status, provErr := p.CheckStatus(t.Context(), "some-receipt-id")
	if status != nil {
		t.Errorf("status = %v, want nil", status)
	}
	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}

// --- Send ---

func TestSend_Success(t *testing.T) {
	p := newTestProvider(&mockSender{
		messageID: "projects/test/messages/12345",
	})

	receipt, provErr := p.Send(t.Context(), domain.Notification{
		Type:      domain.NotificationPush,
		Recipient: "device-token-abc",
		Title:     "Test Title",
		Body:      "Test Body",
		Data:      map[string]string{"key": "value"},
	})

	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if receipt.ReceiptID != "projects/test/messages/12345" {
		t.Errorf("ReceiptID = %q, want %q", receipt.ReceiptID, "projects/test/messages/12345")
	}
	if receipt.Provider != "fcm" {
		t.Errorf("Provider = %q, want %q", receipt.Provider, "fcm")
	}
	if receipt.SentAt.IsZero() {
		t.Error("SentAt should not be zero")
	}
}

func TestSend_Error(t *testing.T) {
	p := newTestProvider(&mockSender{
		err: errors.New("connection refused"),
	})

	receipt, provErr := p.Send(t.Context(), domain.Notification{
		Type:      domain.NotificationPush,
		Recipient: "device-token-abc",
		Title:     "Test",
		Body:      "Test",
	})

	if receipt != nil {
		t.Errorf("receipt = %v, want nil", receipt)
	}
	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrInternal {
		t.Errorf("Kind = %v, want ErrInternal", provErr.Kind)
	}
}
