package onboarding_test

import (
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
	"github.com/shobi/raydar-backend/internal/handler/onboarding"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/job"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestApp builds an isolated handler + Redis for one subtest, so subtests
// don't leak active-job pointers into each other and pass regardless of
// run order (including `go test -run` against a single subtest).
func newTestApp(t *testing.T) *fiber.App {
	t.Helper()
	mr := miniredis.RunT(t)

	redisOpt, err := asynq.ParseRedisURI("redis://" + mr.Addr())
	if err != nil {
		t.Fatalf("failed to parse redis url: %v", err)
	}
	asynqClient := asynq.NewClient(redisOpt)
	t.Cleanup(func() { _ = asynqClient.Close() })

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	statusStore := job.NewStatusStore(rdb)
	jobPipeline := job.NewPipeline(asynqClient, statusStore)
	scanSvc := service.NewScanService(jobPipeline)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := onboarding.NewHandler(scanSvc, logger)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "test-user"})
		return c.Next()
	})
	handler.RegisterRoutes(app, func(c *fiber.Ctx) error { return c.Next() }, func(c *fiber.Ctx) error { return c.Next() })
	return app
}

func TestOnboardingHandler_Discover(t *testing.T) {
	t.Run("Enqueue Discovery Success", func(t *testing.T) {
		app := newTestApp(t)
		req := httptest.NewRequest(http.MethodPost, "/onboarding/senders/discover", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusAccepted, resp.StatusCode)
		assert.Contains(t, resp.Header.Get("Location"), "/api/v1/job/onboarding:discover:test-user:")
	})

	t.Run("Re-tap Returns The Same In-flight Job", func(t *testing.T) {
		app := newTestApp(t)

		req1 := httptest.NewRequest(http.MethodPost, "/onboarding/senders/discover", nil)
		resp1, err := app.Test(req1)
		require.NoError(t, err)
		assert.Equal(t, http.StatusAccepted, resp1.StatusCode)
		loc1 := resp1.Header.Get("Location")
		require.Contains(t, loc1, "/api/v1/job/onboarding:discover:test-user:")

		req2 := httptest.NewRequest(http.MethodPost, "/onboarding/senders/discover", nil)
		resp2, err := app.Test(req2)
		require.NoError(t, err)
		assert.Equal(t, http.StatusAccepted, resp2.StatusCode)
		assert.Equal(t, loc1, resp2.Header.Get("Location"))
	})
}
