package mlworker_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/extractor/mlworker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_Name(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	client, err := mlworker.New(mlworker.Config{BaseURL: "http://localhost", Token: "token"}, logger)
	require.NoError(t, err)
	assert.Equal(t, "mlworker", client.Name())
}

func TestClient_ExtractEntities_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/extract_entities", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"entities": []map[string]interface{}{
				{"text": "John", "label": "NAME", "start": 0, "end": 4, "score": 0.99},
			},
		})
	}))
	defer srv.Close()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	client, clientErr := mlworker.New(mlworker.Config{BaseURL: srv.URL, Token: "token"}, logger)
	require.NoError(t, clientErr)
	entities, err := client.ExtractEntities(context.Background(), "John Smith", map[string]string{"NAME": "A name"})

	require.Nil(t, err)
	require.Len(t, entities, 1)
	assert.Equal(t, "John", entities[0].Text)
	assert.Equal(t, 0, entities[0].Start)
	assert.Equal(t, 4, entities[0].End)
}

func TestClient_ExtractStructured_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/extract_structured", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(domain.StructuredExtraction{
			Fields: map[string]any{
				"merchant": "Uber",
				"amount":   "15.00",
			},
		})
	}))
	defer srv.Close()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	client, clientErr := mlworker.New(mlworker.Config{BaseURL: srv.URL, Token: "token"}, logger)
	require.NoError(t, clientErr)
	data, err := client.ExtractStructured(context.Background(), "Uber ride 15.00", map[string]interface{}{
		"merchant": "string",
		"amount":   "string",
	}, nil)

	require.Nil(t, err)
	require.NotNil(t, data)
	assert.Equal(t, "Uber", data.Fields["merchant"])
	assert.Equal(t, "15.00", data.Fields["amount"])
}

// TestClient_ExtractEntities_RetriesOn429 guards against 429 falling into the
// generic "permanent 4xx" bucket: it should be retried like a 5xx, since
// domain.NewRateLimitedError exists specifically to mark it transient.
func TestClient_ExtractEntities_RetriesOn429(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"entities": []any{}})
	}))
	defer srv.Close()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	client, clientErr := mlworker.New(mlworker.Config{BaseURL: srv.URL, Token: "token"}, logger)
	require.NoError(t, clientErr)

	_, err := client.ExtractEntities(context.Background(), "John Smith", map[string]string{"NAME": "A name"})

	require.Nil(t, err)
	assert.Equal(t, int32(2), atomic.LoadInt32(&hits), "expected the 429 to be retried once before succeeding")
}

// TestClient_ExtractEntities_NoRetryOn400 guards the other direction: a
// genuine permanent 4xx must still fail on the first attempt, not be
// swept into the new 429 retry path.
func TestClient_ExtractEntities_NoRetryOn400(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	client, clientErr := mlworker.New(mlworker.Config{BaseURL: srv.URL, Token: "token"}, logger)
	require.NoError(t, clientErr)

	_, err := client.ExtractEntities(context.Background(), "John Smith", map[string]string{"NAME": "A name"})

	require.NotNil(t, err)
	assert.Equal(t, int32(1), atomic.LoadInt32(&hits), "a permanent 4xx must not be retried")
}

// TestClient_ConcurrencySlotFreedDuringBackoff guards against the
// concurrency semaphore being held for an entire multi-attempt retry (which
// would starve every other caller for the whole backoff window): with
// Concurrency=1, a request that's retrying a 500 (and therefore sleeping
// between attempts) must not block an unrelated concurrent request from
// acquiring the single slot during that backoff gap.
func TestClient_ConcurrencySlotFreedDuringBackoff(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/extract_entities" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(domain.StructuredExtraction{Fields: map[string]any{"ok": "true"}})
	}))
	defer srv.Close()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	client, clientErr := mlworker.New(mlworker.Config{BaseURL: srv.URL, Token: "token", Concurrency: 1}, logger)
	require.NoError(t, clientErr)

	go func() {
		_, _ = client.ExtractEntities(context.Background(), "text", map[string]string{"NAME": "a name"})
	}()

	// Let the first attempt fail and enter its backoff wait before firing
	// the second, unrelated request.
	time.Sleep(50 * time.Millisecond)

	start := time.Now()
	data, err := client.ExtractStructured(context.Background(), "text", map[string]interface{}{"ok": "string"}, nil)
	elapsed := time.Since(start)

	require.Nil(t, err)
	require.NotNil(t, data)
	assert.Less(t, elapsed, 300*time.Millisecond,
		"second request should acquire the freed slot during the first request's backoff, not wait out its whole retry sequence")
}

func TestClient_SemaphoreTimeout_ReturnsTransientError(t *testing.T) {
	// A server that hangs until instructed to stop, to lock the single concurrency slot
	blockCh := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-blockCh
	}))
	defer srv.Close()
	defer close(blockCh) // Ensure the hanging request is released on test end

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	client, err := mlworker.New(mlworker.Config{BaseURL: srv.URL, Token: "token", Concurrency: 1}, logger)
	require.NoError(t, err)

	// Occupy the only slot
	go func() {
		_, _ = client.ExtractStructured(context.Background(), "text", nil, nil)
	}()

	// Give the goroutine time to acquire the semaphore
	time.Sleep(50 * time.Millisecond)

	// Pass a very small context timeout.
	// The semaphore acquire will fail, and doWithRetries will attempt to sleep but immediately
	// abort because the context is already done.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	
	_, pErr := client.ExtractStructured(ctx, "text2", nil, nil)
	
	require.NotNil(t, pErr)
	assert.Equal(t, domain.ErrUnavailable, pErr.Kind, "semaphore acquisition timeout must be a transient error so the worker retries it")
	assert.True(t, pErr.Retryable, "must be retryable")
	assert.Contains(t, pErr.Cause.Error(), "context deadline exceeded")
}
