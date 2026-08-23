package ratelimit_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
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

// --- EmailBodyKey ---

func TestEmailBodyKey_NormalisesEmail(t *testing.T) {
	kf := ratelimit.EmailBodyKey()
	var captured string
	app := fiber.New()
	app.Post("/", func(c *fiber.Ctx) error {
		captured = kf(c)
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodPost, "/",
		strings.NewReader(`{"email":" USER@EXAMPLE.COM "}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)
	closeBody(t, resp)

	if captured != "user@example.com" {
		t.Errorf("key = %q, want %q", captured, "user@example.com")
	}
}

func TestEmailBodyKey_FallsBackToIPWhenEmailMissing(t *testing.T) {
	kf := ratelimit.EmailBodyKey()
	var captured string
	app := fiber.New()
	app.Post("/", func(c *fiber.Ctx) error {
		captured = kf(c)
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"not_email":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)
	closeBody(t, resp)

	// Falls back to IP; must not be empty or the email value.
	if captured == "" || captured == "user@example.com" {
		t.Errorf("expected IP fallback key, got %q", captured)
	}
}

func TestEmailBodyKey_FallsBackToIPOnInvalidJSON(t *testing.T) {
	kf := ratelimit.EmailBodyKey()
	var captured string
	app := fiber.New()
	app.Post("/", func(c *fiber.Ctx) error {
		captured = kf(c)
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`not-json`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)
	closeBody(t, resp)

	if captured == "" {
		t.Error("expected non-empty fallback key on invalid JSON body")
	}
}

// --- FailClosed ---

func TestStoreErrorFailsClosed(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	store.ErrOnAllow = errors.New("store unavailable")
	app := fiber.New()
	app.Use(ratelimit.Middleware(ratelimit.Config{
		Group:      "test",
		Limit:      1,
		Window:     time.Minute,
		Store:      store,
		Logger:     discardLogger(),
		FailClosed: true,
	}))
	app.Get("/ping", func(c *fiber.Ctx) error { return c.SendString("pong") })

	resp := doGet(app, "/ping")
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (fail closed)", resp.StatusCode)
	}
	er := parseErrorResponse(t, resp)
	if er.Error.Code != "SERVICE_UNAVAILABLE" {
		t.Errorf("code = %q, want %q", er.Error.Code, "SERVICE_UNAVAILABLE")
	}
	if resp.Header.Get("Retry-After") == "" {
		t.Error("Retry-After header missing on 503")
	}
}

// --- BuildCombined (sequential fallback via MemoryStore) ---

func TestBuildCombined_BothSpecsEnforced(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	factory := ratelimit.NewFactory(store, discardLogger())

	ipSpec := ratelimit.LimiterSpec{Group: "ip", Limit: 5, Window: time.Minute, KeyFunc: ratelimit.IPKey()}
	emailSpec := ratelimit.LimiterSpec{Group: "email", Limit: 1, Window: time.Minute, KeyFunc: ratelimit.EmailBodyKey()}

	app := fiber.New()
	app.Post("/", factory.BuildCombined(ipSpec, emailSpec), func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	makeReq := func(email string) *http.Response {
		body := fmt.Sprintf(`{"email":%q}`, email)
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, _ := app.Test(req, -1)
		return resp
	}

	// First: both specs allow.
	resp := makeReq("a@b.com")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("first: status = %d, want 200", resp.StatusCode)
	}
	closeBody(t, resp)

	// Second: email bucket (limit=1) exhausted.
	resp = makeReq("a@b.com")
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("second: status = %d, want 429 (email bucket exhausted)", resp.StatusCode)
	}
	closeBody(t, resp)

	// Different email address: has its own bucket — should be allowed.
	resp = makeReq("other@b.com")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("other email: status = %d, want 200 (separate bucket)", resp.StatusCode)
	}
	closeBody(t, resp)
}

func TestBuildCombined_FailClosedOnError(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	store.ErrOnAllow = errors.New("store unavailable")
	factory := ratelimit.NewFactory(store, discardLogger())

	spec := ratelimit.LimiterSpec{Group: "test", Limit: 1, Window: time.Minute, KeyFunc: ratelimit.IPKey(), FailClosed: true}
	app := fiber.New()
	app.Get("/ping", factory.BuildCombined(spec), func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	resp := doGet(app, "/ping")
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (fail closed combined)", resp.StatusCode)
	}
	closeBody(t, resp)
}

func TestBuildCombined_FailOpenByDefault(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	store.ErrOnAllow = errors.New("store unavailable")
	factory := ratelimit.NewFactory(store, discardLogger())

	spec := ratelimit.LimiterSpec{Group: "test", Limit: 1, Window: time.Minute, KeyFunc: ratelimit.IPKey()}
	app := fiber.New()
	app.Get("/ping", factory.BuildCombined(spec), func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	resp := doGet(app, "/ping")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 (fail open — default)", resp.StatusCode)
	}
	closeBody(t, resp)
}

// --- Existing format test ---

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

	if er.Error.Code != "RATE_LIMITED" || er.Error.Message != "rate limit exceeded" {
		t.Errorf("body = %+v, want code RATE_LIMITED message 'rate limit exceeded'", er)
	}
}

// Mirrors the scan/discovery split in server.go: two Factory.Build limiters
// for the same user must draw from separate buckets, so exhausting one
// doesn't block the other.
func TestFactoryBuild_DifferentGroupsHaveIndependentBuckets(t *testing.T) {
	store := ratelimit.NewMemoryStore()
	factory := ratelimit.NewFactory(store, discardLogger())
	sameUser := func(c *fiber.Ctx) string { return "user-1" }

	scanRL := factory.Build("scan", 1, time.Minute, sameUser, false)
	discoveryRL := factory.Build("discovery", 1, time.Minute, sameUser, false)

	app := fiber.New()
	app.Get("/scan", scanRL, func(c *fiber.Ctx) error { return c.SendString("ok") })
	app.Get("/discover", discoveryRL, func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp := doGet(app, "/scan")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("first scan request: status = %d, want 200", resp.StatusCode)
	}
	closeBody(t, resp)

	resp = doGet(app, "/scan")
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("second scan request: status = %d, want 429 (limit exhausted)", resp.StatusCode)
	}
	closeBody(t, resp)

	resp = doGet(app, "/discover")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("discovery request: status = %d, want 200 (separate bucket from scan)", resp.StatusCode)
	}
	closeBody(t, resp)
}
