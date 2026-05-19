package ingestion_test

import (
	"context"
	"log/slog"
	"sync"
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
func (m *mockEmailProvider) BuildSubjectQuery(_ string) string  { return "" }

var _ email.EmailProvider = (*mockEmailProvider)(nil)

// --- Mock Queue ---

type mockQueue struct {
	mu           sync.Mutex
	enqueued     []ingestion.Job
	enqueueBlock <-chan struct{} // optional — Enqueue blocks until receive
}

func (q *mockQueue) Enqueue(_ context.Context, job ingestion.Job) error {
	if q.enqueueBlock != nil {
		<-q.enqueueBlock
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.enqueued = append(q.enqueued, job)
	return nil
}
func (q *mockQueue) Dequeue(_ context.Context, _ time.Duration) (*ingestion.Job, error) {
	return nil, nil
}
func (q *mockQueue) snapshotLen() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.enqueued)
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

// The routing-matrix tests below call Dispatch directly so assertions are
// deterministic. HandleNotification's async wrapper is covered separately.

func TestDispatch_ImmediateMode(t *testing.T) {
	q := &mockQueue{}
	df := &mockDirtyFlagger{}
	svc := ingestion.NewService(
		newTestProviderRegistry(&mockEmailProvider{}), nil, nil, nil, nil,
		nil, q, df, "immediate", nil, nil, discardLogger(),
	)

	if err := svc.Dispatch(context.Background(), "gmail", "user@test.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.enqueued) != 1 || q.enqueued[0].EmailAddress != "user@test.com" {
		t.Fatalf("expected 1 enqueued job for user@test.com, got %+v", q.enqueued)
	}
	if len(df.marked) != 0 {
		t.Errorf("expected no dirty flags, got %d", len(df.marked))
	}
}

func TestDispatch_SweepMode(t *testing.T) {
	q := &mockQueue{}
	df := &mockDirtyFlagger{}
	svc := ingestion.NewService(
		newTestProviderRegistry(&mockEmailProvider{}), nil, nil, nil, nil,
		nil, q, df, "sweep", nil, nil, discardLogger(),
	)

	if err := svc.Dispatch(context.Background(), "gmail", "user@test.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(df.marked) != 1 || df.marked[0].EmailAddress != "user@test.com" {
		t.Fatalf("expected 1 dirty flag for user@test.com, got %+v", df.marked)
	}
	if len(q.enqueued) != 0 {
		t.Errorf("expected no enqueued jobs, got %d", len(q.enqueued))
	}
}

func TestDispatch_SweepWithZeroInterval_FallsBackToImmediate(t *testing.T) {
	cfg := config.IngestionConfig{Mode: "sweep", SweepIntervalSeconds: 0}
	cfg.Validate()
	if cfg.Mode != "immediate" {
		t.Fatalf("expected mode %q after Validate, got %q", "immediate", cfg.Mode)
	}

	q := &mockQueue{}
	df := &mockDirtyFlagger{}
	svc := ingestion.NewService(
		newTestProviderRegistry(&mockEmailProvider{}), nil, nil, nil, nil,
		nil, q, df, cfg.Mode, nil, nil, discardLogger(),
	)

	if err := svc.Dispatch(context.Background(), "gmail", "user@test.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.enqueued) != 1 {
		t.Fatalf("expected 1 enqueued job, got %d", len(q.enqueued))
	}
	if len(df.marked) != 0 {
		t.Errorf("expected no dirty flags, got %d", len(df.marked))
	}
}

func TestDispatch_UnknownModeFallsBackToImmediate(t *testing.T) {
	q := &mockQueue{}
	df := &mockDirtyFlagger{}
	svc := ingestion.NewService(
		newTestProviderRegistry(&mockEmailProvider{}), nil, nil, nil, nil,
		nil, q, df, "bogus", nil, nil, discardLogger(),
	)

	if err := svc.Dispatch(context.Background(), "gmail", "user@test.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.enqueued) != 1 {
		t.Fatalf("expected 1 enqueued job, got %d", len(q.enqueued))
	}
	if len(df.marked) != 0 {
		t.Errorf("expected no dirty flags, got %d", len(df.marked))
	}
}

// TestHandleNotification_ReturnsBeforeDispatchCompletes pins the
// fire-and-forget contract: a slow Enqueue must not delay the webhook ack.
func TestHandleNotification_ReturnsBeforeDispatchCompletes(t *testing.T) {
	enqueueGate := make(chan struct{})
	q := &mockQueue{enqueueBlock: enqueueGate}
	defer close(enqueueGate)

	prov := &mockEmailProvider{
		parseNotif: &domain.PushNotification{EmailAddress: "user@test.com", HistoryID: 1},
	}
	svc := ingestion.NewService(
		newTestProviderRegistry(prov), nil, nil, nil, nil,
		nil, q, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	start := time.Now()
	if err := svc.HandleNotification(context.Background(), "gmail", []byte(`{}`)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	elapsed := time.Since(start)
	if elapsed > 100*time.Millisecond {
		t.Fatalf("HandleNotification blocked on Enqueue (took %v)", elapsed)
	}
}

// TestHandleNotification_DispatchesAsync verifies the parsed notification
// eventually reaches the queue without the caller waiting on it.
func TestHandleNotification_DispatchesAsync(t *testing.T) {
	q := &mockQueue{}
	prov := &mockEmailProvider{
		parseNotif: &domain.PushNotification{EmailAddress: "user@test.com", HistoryID: 1},
	}
	svc := ingestion.NewService(
		newTestProviderRegistry(prov), nil, nil, nil, nil,
		nil, q, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	if err := svc.HandleNotification(context.Background(), "gmail", []byte(`{}`)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if q.snapshotLen() == 1 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("expected 1 enqueued job within 500ms, got %d", q.snapshotLen())
}
