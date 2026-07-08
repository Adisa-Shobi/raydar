package ingestion_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/core/access"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/ingestion"
	"github.com/shobi/raydar-backend/tests/testhelpers/emailprov"
	"github.com/shobi/raydar-backend/tests/testhelpers/extractorprov"
)

// onceQueue hands out job on the first Dequeue call, then blocks until ctx
// is cancelled (as a real Redis BRPOP-style queue would when empty), while
// recording every Enqueue call.
type onceQueue struct {
	job ingestion.Job

	mu       sync.Mutex
	dequeued bool
	enqueued []ingestion.Job
}

func (q *onceQueue) Dequeue(ctx context.Context, _ time.Duration) (*ingestion.Job, error) {
	q.mu.Lock()
	if !q.dequeued {
		q.dequeued = true
		j := q.job
		q.mu.Unlock()
		return &j, nil
	}
	q.mu.Unlock()

	<-ctx.Done()
	return nil, ctx.Err()
}

func (q *onceQueue) Enqueue(_ context.Context, job ingestion.Job) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.enqueued = append(q.enqueued, job)
	return nil
}

func (q *onceQueue) enqueuedCount() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.enqueued)
}

// TestWorker_RetryableFailure_RequeuesJob guards against the push-notification
// path silently dropping a message: Dequeue permanently removes the job
// before ProcessJob runs, so a transient failure (e.g. ml-worker unavailable)
// must be put back on the queue, not just logged.
func TestWorker_RetryableFailure_RequeuesJob(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "msg-1", From: "biller@example.com"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID: id, From: "biller@example.com",
				Subject: "receipt", Body: "some receipt body",
				ReceivedAt: time.Now(),
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "biller@example.com",
			TemplateID:   nil, // no template -> routes to AI fallback
		}},
	}
	extProv := &extractorprov.Fake{
		ExtractStructuredFn: func(_ context.Context, _ string, _ map[string]interface{}, _ map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			return nil, domain.NewUnavailableError("mlworker", "extract_structured", fmt.Errorf("timeout"))
		},
	}
	txnParser := service.NewTransactionParser(extProv, nil, nil, discardLogger())
	gate := access.NewAccessGate(nil, "", nil, discardLogger())

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, &mockTransactionRepo{},
		&fakeFailureRepo{}, &onceQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithAI(gate, txnParser)

	q := &onceQueue{job: ingestion.Job{ProviderName: "gmail", EmailAddress: "user@test.com"}}
	worker := ingestion.NewWorker(q, svc, discardLogger())

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		worker.Run(ctx)
		close(done)
	}()

	start := time.Now()
	deadline := time.After(7 * time.Second)
	for q.enqueuedCount() == 0 {
		select {
		case <-deadline:
			cancel()
			t.Fatalf("timed out waiting for the failed job to be requeued")
		case <-time.After(10 * time.Millisecond):
		}
	}
	elapsed := time.Since(start)

	cancel()
	<-done

	if got := q.enqueuedCount(); got != 1 {
		t.Fatalf("expected the job to be requeued exactly once, got %d", got)
	}
	// Guards against reintroducing an immediate requeue: Dequeue clears the
	// inflight dedup key before processing, so requeuing right away would let
	// the job spin back around the loop instantly with no backoff at all.
	if elapsed < 4*time.Second {
		t.Fatalf("job was requeued after only %s, expected a backoff delay before retry", elapsed)
	}
}
