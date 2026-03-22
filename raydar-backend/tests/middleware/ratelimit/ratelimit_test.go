package ratelimit_test

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/middleware/ratelimit"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func setupApp(store ratelimit.Store, limit int64, window time.Duration) *fiber.App {
	app := fiber.New()
	app.Use(ratelimit.Middleware(ratelimit.Config{
		Group:  "test",
		Limit:  limit,
		Window: window,
		Store:  store,
		Logger: discardLogger(),
	}))
	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.SendString("pong")
	})
	return app
}

func doGet(app *fiber.App, path string) *http.Response {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	resp, _ := app.Test(req, -1)
	return resp
}

func closeBody(t *testing.T, resp *http.Response) {
	t.Helper()
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func parseErrorResponse(t *testing.T, resp *http.Response) httputil.ErrorResponse {
	t.Helper()
	defer closeBody(t, resp)
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var er httputil.ErrorResponse
	if err := json.Unmarshal(b, &er); err != nil {
		t.Fatalf("unmarshal: %v (body: %s)", err, b)
	}
	return er
}

func TestRequestsWithinLimitReturn200WithHeaders(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	app := setupApp(store, 3, time.Minute)

	for i := 0; i < 3; i++ {
		resp := doGet(app, "/ping")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("request %d: status = %d, want 200", i+1, resp.StatusCode)
		}
		if resp.Header.Get("X-RateLimit-Limit") != "3" {
			t.Errorf("request %d: X-RateLimit-Limit = %q, want %q", i+1, resp.Header.Get("X-RateLimit-Limit"), "3")
		}
		closeBody(t, resp)
	}
}

func TestExceedingLimitReturns429(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	app := setupApp(store, 2, time.Minute)

	// Exhaust limit.
	for i := 0; i < 2; i++ {
		resp := doGet(app, "/ping")
		closeBody(t, resp)
	}

	resp := doGet(app, "/ping")
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", resp.StatusCode)
	}

	er := parseErrorResponse(t, resp)
	if er.Error.Code != "RATE_LIMITED" {
		t.Errorf("code = %q, want %q", er.Error.Code, "RATE_LIMITED")
	}
	if er.Error.Message != "rate limit exceeded" {
		t.Errorf("message = %q, want %q", er.Error.Message, "rate limit exceeded")
	}
}

func TestRetryAfterHeaderOnRejection(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	app := setupApp(store, 1, time.Minute)

	resp := doGet(app, "/ping")
	closeBody(t, resp)

	resp = doGet(app, "/ping")
	defer closeBody(t, resp)

	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", resp.StatusCode)
	}
	ra := resp.Header.Get("Retry-After")
	if ra == "" {
		t.Fatal("Retry-After header missing")
		return
	}
}

func TestDifferentIPsSeparateBuckets(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	app := fiber.New()

	app.Use(ratelimit.Middleware(ratelimit.Config{
		Group:  "test",
		Limit:  1,
		Window: time.Minute,
		KeyFunc: func(c *fiber.Ctx) string {
			return c.Get("X-Test-IP")
		},
		Store:  store,
		Logger: discardLogger(),
	}))
	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.SendString("pong")
	})

	// IP-A first request: allowed.
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("X-Test-IP", "1.1.1.1")
	resp, _ := app.Test(req, -1)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("IP-A first: status = %d, want 200", resp.StatusCode)
	}
	closeBody(t, resp)

	// IP-B first request: also allowed (separate bucket).
	req = httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("X-Test-IP", "2.2.2.2")
	resp, _ = app.Test(req, -1)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("IP-B first: status = %d, want 200", resp.StatusCode)
	}
	closeBody(t, resp)

	// IP-A second request: rejected (limit=1).
	req = httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("X-Test-IP", "1.1.1.1")
	resp, _ = app.Test(req, -1)
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("IP-A second: status = %d, want 429", resp.StatusCode)
	}
	closeBody(t, resp)
}

func TestWindowExpiryAllowsNewRequests(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	app := setupApp(store, 1, 50*time.Millisecond)

	resp := doGet(app, "/ping")
	closeBody(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("first request: status = %d, want 200", resp.StatusCode)
	}

	// Should be rejected now.
	resp = doGet(app, "/ping")
	closeBody(t, resp)
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("second request: status = %d, want 429", resp.StatusCode)
	}

	// Wait for window to expire.
	time.Sleep(60 * time.Millisecond)

	resp = doGet(app, "/ping")
	closeBody(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("after expiry: status = %d, want 200", resp.StatusCode)
	}
}

func TestStoreErrorFailsOpen(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	store.ErrOnAllow = errors.New("redis down")
	app := setupApp(store, 1, time.Minute)

	resp := doGet(app, "/ping")
	defer closeBody(t, resp)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 (fail open)", resp.StatusCode)
	}
}

func TestRejectionMatchesErrorResponseFormat(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	app := setupApp(store, 1, time.Minute)

	resp := doGet(app, "/ping")
	closeBody(t, resp)

	resp = doGet(app, "/ping")
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", resp.StatusCode)
	}

	er := parseErrorResponse(t, resp)

	want := httputil.ErrorResponse{
		Error: httputil.ErrorBody{
			Code:    "RATE_LIMITED",
			Message: "rate limit exceeded",
		},
	}
	if er != want {
		t.Errorf("body = %+v, want %+v", er, want)
	}
}
