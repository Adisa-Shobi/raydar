package originauth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/middleware/originauth"
)

const testSecret = "test-secret"

func newApp(secret string, skipPaths []string) *fiber.App {
	app := fiber.New()
	app.Use(originauth.New(originauth.Config{Secret: secret, SkipPaths: skipPaths}))
	app.Get("/*", func(c *fiber.Ctx) error { return c.SendStatus(http.StatusOK) })
	return app
}

func TestOriginAuth_CorrectToken_Passes(t *testing.T) {
	app := newApp(testSecret, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/foo", nil)
	req.Header.Set("X-Raydar-Origin-Token", testSecret)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("got %d, want 200", resp.StatusCode)
	}
}

func TestOriginAuth_WrongToken_Returns403(t *testing.T) {
	app := newApp(testSecret, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/foo", nil)
	req.Header.Set("X-Raydar-Origin-Token", "wrong")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("got %d, want 403", resp.StatusCode)
	}
}

func TestOriginAuth_MissingHeader_Returns403(t *testing.T) {
	app := newApp(testSecret, nil)
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/foo", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("got %d, want 403", resp.StatusCode)
	}
}

func TestOriginAuth_SkipPath_Passes(t *testing.T) {
	app := newApp(testSecret, []string{"/health"})
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/health", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("got %d, want 200", resp.StatusCode)
	}
}

func TestOriginAuth_WellKnown_Passes(t *testing.T) {
	app := newApp(testSecret, []string{
		"/.well-known/apple-app-site-association",
		"/.well-known/assetlinks.json",
	})
	for _, path := range []string{"/.well-known/apple-app-site-association", "/.well-known/assetlinks.json"} {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil), -1)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: got %d, want 200", path, resp.StatusCode)
		}
	}
}

func TestOriginAuth_EmptySecret_FailOpen(t *testing.T) {
	app := newApp("", nil)
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/foo", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("got %d, want 200 (fail-open when secret unset)", resp.StatusCode)
	}
}
