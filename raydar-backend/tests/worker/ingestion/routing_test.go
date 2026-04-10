package ingestion_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/worker/ingestion"
)

// --- Mock EmailProvider ---

type mockEmailProvider struct {
	parseNotif *domain.PushNotification
	parseErr   *domain.ProviderError
}

func (m *mockEmailProvider) Name() string          { return "gmail" }
func (m *mockEmailProvider) OAuthProvider() string  { return "google" }
func (m *mockEmailProvider) Subscribe(_ context.Context, _ string) (*domain.EmailSubscription, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailProvider) Unsubscribe(_ context.Context, _ string) *domain.ProviderError {
	return nil
}
func (m *mockEmailProvider) ListMessages(_ context.Context, _, _ string, _ int) ([]domain.EmailMessage, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailProvider) GetMessage(_ context.Context, _, _ string) (*domain.EmailMessage, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailProvider) ParseNotification(_ []byte) (*domain.PushNotification, *domain.ProviderError) {
	return m.parseNotif, m.parseErr
}
func (m *mockEmailProvider) BuildSenderQuery(_ []string) string { return "" }

var _ email.EmailProvider = (*mockEmailProvider)(nil)

// --- Mock Queue ---

type mockQueue struct {
	enqueued []ingestion.Job
}

func (q *mockQueue) Enqueue(_ context.Context, job ingestion.Job) error {
	q.enqueued = append(q.enqueued, job)
	return nil
}
func (q *mockQueue) Dequeue(_ context.Context, _ time.Duration) (*ingestion.Job, error) {
	return nil, nil
}

// --- Mock DirtyFlagger ---

type mockDirtyFlagger struct {
	marked []ingestion.Job
}

func (d *mockDirtyFlagger) MarkDirty(_ context.Context, provider, email string) error {
	d.marked = append(d.marked, ingestion.Job{ProviderName: provider, EmailAddress: email})
	return nil
}
func (d *mockDirtyFlagger) ClearDirty(_ context.Context, _, _ string) error { return nil }
func (d *mockDirtyFlagger) ListDirty(_ context.Context) ([]ingestion.Job, error) {
	return nil, nil
}

// --- Helpers ---

func discardLogger() *slog.Logger { return slog.New(slog.DiscardHandler) }

func newTestProviderRegistry(p email.EmailProvider) *provider.Registry[email.EmailProvider] {
	reg := provider.NewRegistry[email.EmailProvider]()
	_ = reg.Register("gmail", p)
	return reg
}

func TestHandleNotification_ImmediateMode(t *testing.T) {
	q := &mockQueue{}
	df := &mockDirtyFlagger{}
	prov := &mockEmailProvider{
		parseNotif: &domain.PushNotification{EmailAddress: "user@test.com", HistoryID: 123},
	}

	svc := ingestion.NewService(
		newTestProviderRegistry(prov), nil, nil, nil, nil,
		nil, q, df, "immediate", nil, nil, discardLogger(),
	)

	err := svc.HandleNotification(context.Background(), "gmail", []byte(`{}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.enqueued) != 1 {
		t.Fatalf("expected 1 enqueued job, got %d", len(q.enqueued))
	}
	if q.enqueued[0].EmailAddress != "user@test.com" {
		t.Errorf("email = %q, want %q", q.enqueued[0].EmailAddress, "user@test.com")
	}
	if len(df.marked) != 0 {
		t.Errorf("expected no dirty flags, got %d", len(df.marked))
	}
}

func TestHandleNotification_SweepMode(t *testing.T) {
	q := &mockQueue{}
	df := &mockDirtyFlagger{}
	prov := &mockEmailProvider{
		parseNotif: &domain.PushNotification{EmailAddress: "user@test.com", HistoryID: 456},
	}

	svc := ingestion.NewService(
		newTestProviderRegistry(prov), nil, nil, nil, nil,
		nil, q, df, "sweep", nil, nil, discardLogger(),
	)

	err := svc.HandleNotification(context.Background(), "gmail", []byte(`{}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(df.marked) != 1 {
		t.Fatalf("expected 1 dirty flag, got %d", len(df.marked))
	}
	if df.marked[0].EmailAddress != "user@test.com" {
		t.Errorf("email = %q, want %q", df.marked[0].EmailAddress, "user@test.com")
	}
	if len(q.enqueued) != 0 {
		t.Errorf("expected no enqueued jobs, got %d", len(q.enqueued))
	}
}

func TestHandleNotification_SweepWithZeroInterval_FallsBackToImmediate(t *testing.T) {
	// Validate() should normalize mode to "immediate" when sweep interval <= 0
	cfg := config.IngestionConfig{Mode: "sweep", SweepIntervalSeconds: 0}
	cfg.Validate()
	if cfg.Mode != "immediate" {
		t.Fatalf("expected mode %q after Validate, got %q", "immediate", cfg.Mode)
	}

	// Wire a Service with the validated mode — notification should enqueue, not dirty-flag
	q := &mockQueue{}
	df := &mockDirtyFlagger{}
	prov := &mockEmailProvider{
		parseNotif: &domain.PushNotification{EmailAddress: "user@test.com", HistoryID: 999},
	}

	svc := ingestion.NewService(
		newTestProviderRegistry(prov), nil, nil, nil, nil,
		nil, q, df, cfg.Mode, nil, nil, discardLogger(),
	)

	err := svc.HandleNotification(context.Background(), "gmail", []byte(`{}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.enqueued) != 1 {
		t.Fatalf("expected 1 enqueued job, got %d", len(q.enqueued))
	}
	if len(df.marked) != 0 {
		t.Errorf("expected no dirty flags, got %d", len(df.marked))
	}
}

func TestHandleNotification_UnknownModeFallsBackToImmediate(t *testing.T) {
	q := &mockQueue{}
	df := &mockDirtyFlagger{}
	prov := &mockEmailProvider{
		parseNotif: &domain.PushNotification{EmailAddress: "user@test.com", HistoryID: 789},
	}

	svc := ingestion.NewService(
		newTestProviderRegistry(prov), nil, nil, nil, nil,
		nil, q, df, "bogus", nil, nil, discardLogger(),
	)

	err := svc.HandleNotification(context.Background(), "gmail", []byte(`{}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.enqueued) != 1 {
		t.Fatalf("expected 1 enqueued job, got %d", len(q.enqueued))
	}
	if len(df.marked) != 0 {
		t.Errorf("expected no dirty flags, got %d", len(df.marked))
	}
}
