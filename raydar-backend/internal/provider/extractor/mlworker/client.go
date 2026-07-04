package mlworker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/extractor"
)

type Config struct {
	BaseURL string
	Token   string
	Timeout time.Duration
}

const ProviderName = "mlworker"

// maxErrBodyBytes caps how much of an error response body we read for diagnostics.
const maxErrBodyBytes = 4096

type client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// New creates a new extractor.Provider that calls the ML Worker sidecar via HTTP.
// Both BaseURL and Token must be non-empty; an error is returned if either is missing
// so that misconfiguration fails fast at startup rather than silently at runtime.
func New(cfg Config) (extractor.Provider, error) {
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("mlworker: BaseURL is required (set ML_WORKER_URL)")
	}
	if cfg.Token == "" {
		return nil, fmt.Errorf("mlworker: Token is required (set ML_WORKER_SECRET_TOKEN)")
	}

	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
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

// doPost marshals reqBody, POSTs to endpoint, and unmarshals the response into dst.
func (c *client) doPost(ctx context.Context, op, endpoint string, reqBody, dst any) *domain.ProviderError {
	body, err := json.Marshal(reqBody)
	if err != nil {
		return domain.NewInternalError(ProviderName, op, fmt.Errorf("marshal request: %w", err))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+endpoint, bytes.NewReader(body))
	if err != nil {
		return domain.NewInternalError(ProviderName, op, fmt.Errorf("create request: %w", err))
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.NewUnavailableError(ProviderName, op, fmt.Errorf("request failed: %w", err))
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrBodyBytes))
		return domain.NewInternalError(ProviderName, op,
			fmt.Errorf("ml-worker returned %d: %s", resp.StatusCode, raw))
	}

	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return domain.NewInternalError(ProviderName, op, fmt.Errorf("parse response: %w", err))
	}

	return nil
}
