package mlworker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"golang.org/x/sync/semaphore"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/extractor"
)

type Config struct {
	BaseURL     string
	Token       string
	Timeout     time.Duration
	Concurrency int64
}

const ProviderName = "mlworker"

// maxErrBodyBytes caps how much of an error response body we read for diagnostics.
const maxErrBodyBytes = 4096

// defaultConcurrency is used when Config.Concurrency is unset.
// We default to 1 because the ML worker uses a threading lock and processes
// one request at a time using all CPU cores. Sending multiple concurrent requests
// leads to connection blocking and thread starvation.
const defaultConcurrency = 1

type client struct {
	baseURL    string
	token      string
	httpClient *http.Client
	logger     *slog.Logger
	sem        *semaphore.Weighted
}

// New creates a new extractor.Provider that calls the ML Worker sidecar via HTTP.
// Both BaseURL and Token must be non-empty; an error is returned if either is missing
// so that misconfiguration fails fast at startup rather than silently at runtime.
func New(cfg Config, logger *slog.Logger) (extractor.Provider, error) {
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("mlworker: BaseURL is required (set ML_WORKER_URL)")
	}
	if cfg.Token == "" {
		return nil, fmt.Errorf("mlworker: Token is required (set ML_WORKER_SECRET_TOKEN)")
	}

	if cfg.Timeout == 0 {
		cfg.Timeout = 60 * time.Second
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = defaultConcurrency
	}

	addr := cfg.BaseURL
	if !strings.HasPrefix(addr, "http://") && !strings.HasPrefix(addr, "https://") {
		addr = "http://" + addr
	}
	addr = strings.TrimRight(addr, "/")

	return &client{
		baseURL:    addr,
		token:      cfg.Token,
		httpClient: &http.Client{Timeout: cfg.Timeout},
		logger:     logger,
		sem:        semaphore.NewWeighted(cfg.Concurrency),
	}, nil
}

func (c *client) Name() string {
	return ProviderName
}

type extractEntitiesRequest struct {
	Text   string            `json:"text"`
	Labels map[string]string `json:"labels"`
}

type extractEntitiesResponse struct {
	Entities []domain.ExtractedEntity `json:"entities"`
}

func (c *client) ExtractEntities(ctx context.Context, text string, labels map[string]string) ([]domain.ExtractedEntity, *domain.ProviderError) {
	var res extractEntitiesResponse
	if err := c.doPost(ctx, "ExtractEntities", "/v1/extract_entities", extractEntitiesRequest{
		Text:   text,
		Labels: labels,
	}, &res); err != nil {
		return nil, err
	}
	return res.Entities, nil
}

type extractStructuredRequest struct {
	Text            string              `json:"text"`
	Schema          map[string]any      `json:"schema"`
	Classifications map[string][]string `json:"classifications,omitempty"`
}

func (c *client) ExtractStructured(ctx context.Context, text string, schema map[string]any, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
	var res domain.StructuredExtraction
	if err := c.doPost(ctx, "ExtractStructured", "/v1/extract_structured", extractStructuredRequest{
		Text:            text,
		Schema:          schema,
		Classifications: classifications,
	}, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// maxAttempts bounds in-client retries for transient failures (transport
// errors, timeouts, 5xx, 429). Other 4xx and decode errors are permanent and
// never retried here.
const maxAttempts = 3

// retryBaseDelay is the backoff base; attempt 2 waits ~retryBaseDelay+jitter,
// attempt 3 waits ~2*retryBaseDelay+jitter.
const retryBaseDelay = 500 * time.Millisecond

// waitBackoff blocks for an exponential backoff delay with jitter before
// retry attempt n (n >= 2), or returns ctx.Err() if ctx is done first.
func waitBackoff(ctx context.Context, attempt int) error {
	delay := retryBaseDelay << (attempt - 2)
	jitter := time.Duration(rand.Int63n(int64(delay/2) + 1))
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay + jitter):
		return nil
	}
}

// doPost marshals reqBody, POSTs to endpoint, and unmarshals the response into
// dst. Transient failures (transport errors, timeouts, 5xx, 429) are retried
// up to maxAttempts with exponential backoff + jitter; other 4xx and decode
// errors are treated as permanent and returned immediately.
func (c *client) doPost(ctx context.Context, op, endpoint string, reqBody, dst any) *domain.ProviderError {
	body, err := json.Marshal(reqBody)
	if err != nil {
		c.logger.ErrorContext(ctx, "ml-worker request marshal failed",
			"operation", op, "error", err.Error())
		return domain.NewInternalError(ProviderName, op, fmt.Errorf("marshal request: %w", err))
	}

	url := c.baseURL + endpoint

	var lastErr *domain.ProviderError
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if attempt > 1 {
			if werr := waitBackoff(ctx, attempt); werr != nil {
				c.logger.WarnContext(ctx, "ml-worker retry aborted", "operation", op, "attempt", attempt, "error", werr.Error())
				return domain.NewUnavailableError(ProviderName, op, fmt.Errorf("retry wait: %w", werr))
			}
		}

		lastErr = c.doPostAttempt(ctx, op, url, body, attempt, dst)
		if lastErr == nil {
			return nil
		}
		if !lastErr.Retryable {
			return lastErr
		}
		c.logger.WarnContext(ctx, "ml-worker attempt failed, will retry if attempts remain",
			"operation", op, "attempt", attempt, "max_attempts", maxAttempts, "error", lastErr.Error())
	}

	c.logger.ErrorContext(ctx, "ml-worker request failed after retries",
		"operation", op, "attempts", maxAttempts, "error", lastErr.Error())
	return lastErr
}

// doPostAttempt performs a single POST attempt. It isolates the concurrency slot
// acquisition, HTTP execution, and response decoding into modular steps.
func (c *client) doPostAttempt(ctx context.Context, op, url string, body []byte, attempt int, dst any) *domain.ProviderError {
	if err := c.acquireConcurrencySlot(ctx, op); err != nil {
		return err
	}
	defer c.sem.Release(1)

	resp, reqErr := c.executeHTTPRequest(ctx, op, url, body, attempt)
	if reqErr != nil {
		return reqErr
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if err := c.handleHTTPStatus(ctx, op, resp); err != nil {
		return err
	}

	return c.decodeJSONResponse(ctx, op, resp, dst)
}

// acquireConcurrencySlot attempts to acquire the semaphore with a strict fail-fast timeout.
// This prevents background ingestion workers from indefinitely blocking when the ML worker is busy.
func (c *client) acquireConcurrencySlot(ctx context.Context, op string) *domain.ProviderError {
	// Fail-fast timeout: Do not block for longer than 5 seconds.
	acquireCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := c.sem.Acquire(acquireCtx, 1); err != nil {
		c.logger.WarnContext(ctx, "ml-worker request aborted waiting for concurrency slot",
			"operation", op, "error", err.Error())
		return domain.NewUnavailableError(ProviderName, op, fmt.Errorf("acquire concurrency slot: %w", err))
	}
	return nil
}

// executeHTTPRequest builds and sends the POST request to the ML worker.
func (c *client) executeHTTPRequest(ctx context.Context, op, url string, body []byte, attempt int) (*http.Response, *domain.ProviderError) {
	c.logger.DebugContext(ctx, "ml-worker request starting",
		"operation", op,
		"url", url,
		"attempt", attempt,
		"request_size_bytes", len(body))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		c.logger.ErrorContext(ctx, "ml-worker request creation failed",
			"operation", op, "url", url, "error", err.Error())
		return nil, domain.NewInternalError(ProviderName, op, fmt.Errorf("create request: %w", err))
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, domain.NewUnavailableError(ProviderName, op, fmt.Errorf("request failed: %w", err))
	}

	return resp, nil
}

// handleHTTPStatus processes the HTTP status code, converting errors into domain ProviderErrors.
func (c *client) handleHTTPStatus(ctx context.Context, op string, resp *http.Response) *domain.ProviderError {
	if resp.StatusCode == http.StatusOK {
		return nil
	}

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrBodyBytes))
	if resp.StatusCode >= http.StatusInternalServerError || resp.StatusCode == http.StatusTooManyRequests {
		if resp.StatusCode == http.StatusTooManyRequests {
			return domain.NewRateLimitedError(ProviderName, op,
				fmt.Errorf("ml-worker returned %d: %s", resp.StatusCode, raw))
		}
		return domain.NewUnavailableError(ProviderName, op,
			fmt.Errorf("ml-worker returned %d: %s", resp.StatusCode, raw))
	}

	c.logger.WarnContext(ctx, "ml-worker returned non-200 status",
		"operation", op,
		"status_code", resp.StatusCode,
		"response_body", string(raw))
	return domain.NewInternalError(ProviderName, op,
		fmt.Errorf("ml-worker returned %d: %s", resp.StatusCode, raw))
}

// decodeJSONResponse parses the JSON body into the destination struct.
func (c *client) decodeJSONResponse(ctx context.Context, op string, resp *http.Response, dst any) *domain.ProviderError {
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		c.logger.ErrorContext(ctx, "ml-worker response decode failed",
			"operation", op, "error", err.Error())
		return domain.NewInternalError(ProviderName, op, fmt.Errorf("parse response: %w", err))
	}

	c.logger.DebugContext(ctx, "ml-worker request succeeded", "operation", op)
	return nil
}
