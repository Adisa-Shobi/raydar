package scan_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/handler/scan"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/job"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScanHandler_Scan(t *testing.T) {
	// Setup miniredis
	mr := miniredis.RunT(t)

	redisOpt, err := asynq.ParseRedisURI("redis://" + mr.Addr())
	if err != nil {
		t.Fatalf("failed to parse redis url: %v", err)
	}
	asynqClient := asynq.NewClient(redisOpt)
	defer func() { _ = asynqClient.Close() }()

	rdb := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	statusStore := job.NewStatusStore(rdb)
	jobPipeline := job.NewPipeline(asynqClient, statusStore)
	scanSvc := service.NewScanService(jobPipeline)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := scan.NewHandler(scanSvc, logger)

	app := fiber.New()

	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "test-user"})
		return c.Next()
	})
	
	handler.RegisterRoutes(app, func(c *fiber.Ctx) error { return c.Next() }, func(c *fiber.Ctx) error { return c.Next() })

	t.Run("Enqueue Scan Success", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"lookback_days": 10})
		req := httptest.NewRequest(http.MethodPost, "/scan", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusAccepted, resp.StatusCode)
		assert.Contains(t, resp.Header.Get("Location"), "/api/v1/job/onboarding:scan:test-user:")
	})

	t.Run("Enqueue Duplicate Scan Is Idempotent", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"lookback_days": 10})
		
		// First scan
		req1 := httptest.NewRequest(http.MethodPost, "/scan", bytes.NewReader(body))
		req1.Header.Set("Content-Type", "application/json")
		resp1, err := app.Test(req1)
		require.NoError(t, err)
		assert.Equal(t, http.StatusAccepted, resp1.StatusCode)
		loc1 := resp1.Header.Get("Location")
		require.Contains(t, loc1, "/api/v1/job/onboarding:scan:test-user:")

		// Second duplicate scan
		req2 := httptest.NewRequest(http.MethodPost, "/scan", bytes.NewReader(body))
		req2.Header.Set("Content-Type", "application/json")
		resp2, err := app.Test(req2)
		require.NoError(t, err)
		assert.Equal(t, http.StatusAccepted, resp2.StatusCode)
		loc2 := resp2.Header.Get("Location")
		
		// Both should point to the exact same JobID
		assert.Equal(t, loc1, loc2)
	})

	t.Run("Invalid Lookback Days", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"lookback_days": 100}) // max is 90
		req := httptest.NewRequest(http.MethodPost, "/scan", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		
		resp, err := app.Test(req)
		require.NoError(t, err)
		b, _ := io.ReadAll(resp.Body)
		t.Logf("Response body: %s", string(b))
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}
