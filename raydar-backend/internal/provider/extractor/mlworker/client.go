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
	BaseURL string
	Token   string
	Timeout time.Duration
	Concurrency int64
}

const ProviderName = "mlworker"

// maxErrBodyBytes caps how much of an error response body we read for diagnostics.
const maxErrBodyBytes = 4096

// defaultConcurrency is used when Config.Concurrency is unset.
const defaultConcurrency = 4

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

// doPostAttempt performs a single POST attempt. The concurrency semaphore is
// acquired only for the duration of this attempt (not the backoff waits
// between retries in doPost), so a slow/unavailable ml-worker can't tie up a
// concurrency slot for the entire multi-attempt retry window.
func (c *client) doPostAttempt(ctx context.Context, op, url string, body []byte, attempt int, dst any) *domain.ProviderError {
	if err := c.sem.Acquire(ctx, 1); err != nil {
		c.logger.WarnContext(ctx, "ml-worker request aborted waiting for concurrency slot",
			"operation", op, "error", err.Error())
		return domain.NewUnavailableError(ProviderName, op, fmt.Errorf("acquire concurrency slot: %w", err))
	}
	defer c.sem.Release(1)

	c.logger.DebugContext(ctx, "ml-worker request starting",
		"operation", op,
		"url", url,
		"attempt", attempt,
		"request_size_bytes", len(body))

	req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if reqErr != nil {
		c.logger.ErrorContext(ctx, "ml-worker request creation failed",
			"operation", op, "url", url, "error", reqErr.Error())
		return domain.NewInternalError(ProviderName, op, fmt.Errorf("create request: %w", reqErr))
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", c.token)

	resp, doErr := c.httpClient.Do(req)
	if doErr != nil {
		return domain.NewUnavailableError(ProviderName, op, fmt.Errorf("request failed: %w", doErr))
	}

	if resp.StatusCode >= http.StatusInternalServerError || resp.StatusCode == http.StatusTooManyRequests {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrBodyBytes))
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests {
			return domain.NewRateLimitedError(ProviderName, op,
				fmt.Errorf("ml-worker returned %d: %s", resp.StatusCode, raw))
		}
		return domain.NewUnavailableError(ProviderName, op,
			fmt.Errorf("ml-worker returned %d: %s", resp.StatusCode, raw))
	}

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrBodyBytes))
		_ = resp.Body.Close()
		c.logger.WarnContext(ctx, "ml-worker returned non-200 status",
			"operation", op,
			"status_code", resp.StatusCode,
			"response_body", string(raw))
		return domain.NewInternalError(ProviderName, op,
			fmt.Errorf("ml-worker returned %d: %s", resp.StatusCode, raw))
	}

	decodeErr := json.NewDecoder(resp.Body).Decode(dst)
	_ = resp.Body.Close()
	if decodeErr != nil {
		c.logger.ErrorContext(ctx, "ml-worker response decode failed",
			"operation", op,
			"error", decodeErr.Error())
		return domain.NewInternalError(ProviderName, op, fmt.Errorf("parse response: %w", decodeErr))
	}

	c.logger.DebugContext(ctx, "ml-worker request succeeded",
		"operation", op, "attempt", attempt)
	return nil
}
