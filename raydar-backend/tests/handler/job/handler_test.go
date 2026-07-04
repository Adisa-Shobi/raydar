package job_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/shobi/raydar-backend/internal/domain"
	jobHandler "github.com/shobi/raydar-backend/internal/handler/job"
	"github.com/shobi/raydar-backend/internal/worker/job"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"log/slog"
	"context"
)

func TestJobHandler(t *testing.T) {
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	ctx := context.Background()

	store := job.NewStatusStore(client)
	logger := slog.Default()

	app := fiber.New()
	handler := jobHandler.NewHandler(store, logger)

	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "test-user"})
		return c.Next()
	})
	
	handler.RegisterRoutes(app, func(c *fiber.Ctx) error { return c.Next() })

	t.Run("Get Nonexistent Job", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/job/unknown", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("Get Existing Job", func(t *testing.T) {
		st := job.JobStatus{
			JobID:     "job-1",
			Type:      "test",
			UserID:    "test-user",
			Status:    job.StatusRunning,
			Processed: 10,
		}
		require.NoError(t, store.Set(ctx, st))

		req := httptest.NewRequest(http.MethodGet, "/job/job-1", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var resStatus job.JobStatus
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&resStatus))
		assert.Equal(t, "job-1", resStatus.JobID)
		assert.Equal(t, job.StatusRunning, resStatus.Status)
		assert.Equal(t, 10, resStatus.Processed)
	})

	t.Run("Get Other Users Job", func(t *testing.T) {
		st := job.JobStatus{
			JobID:     "job-2",
			Type:      "test",
			UserID:    "other-user",
			Status:    job.StatusRunning,
		}
		require.NoError(t, store.Set(ctx, st))

		req := httptest.NewRequest(http.MethodGet, "/job/job-2", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
