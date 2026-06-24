package wellknown_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/core/config"
	wellknownhandler "github.com/shobi/raydar-backend/internal/handler/wellknown"
)

func newApp(cfg config.ServerConfig) *fiber.App {
	app := fiber.New()
	wellknownhandler.NewHandler(cfg).RegisterRoutes(app)
	return app
}

func doGet(t *testing.T, app *fiber.App, path string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	return resp
}

func parseJSON(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("parse JSON: %v (body: %s)", err, b)
	}
	return out
}

func TestAppleAppSiteAssociation_StatusAndContentType(t *testing.T) {
	app := newApp(config.ServerConfig{
		AppleTeamID:    "TEAMABC",
		IOSAppBundleID: "com.example.app",
	})
	resp := doGet(t, app, "/.well-known/apple-app-site-association")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

func TestAppleAppSiteAssociation_AppIDFormat(t *testing.T) {
	app := newApp(config.ServerConfig{
		AppleTeamID:    "TEAMABC",
		IOSAppBundleID: "com.example.app",
	})
	resp := doGet(t, app, "/.well-known/apple-app-site-association")
	body := parseJSON(t, resp)

	applinks, ok := body["applinks"].(map[string]any)
	if !ok {
		t.Fatal("missing applinks key")
	}
	details, ok := applinks["details"].([]any)
	if !ok || len(details) == 0 {
		t.Fatal("missing or empty applinks.details")
	}
	detail, ok := details[0].(map[string]any)
	if !ok {
		t.Fatal("detail is not an object")
	}
	wantAppID := "TEAMABC.com.example.app"
	if detail["appID"] != wantAppID {
		t.Errorf("appID = %v, want %q", detail["appID"], wantAppID)
	}
}

func TestAppleAppSiteAssociation_CacheControl(t *testing.T) {
	app := newApp(config.ServerConfig{AppleTeamID: "T", IOSAppBundleID: "b"})
	resp := doGet(t, app, "/.well-known/apple-app-site-association")
	cc := resp.Header.Get("Cache-Control")
	if cc == "" {
		t.Error("Cache-Control header missing")
	}
}

func TestAssetLinks_StatusAndContentType(t *testing.T) {
	app := newApp(config.ServerConfig{
		AndroidPackageName:     "com.example.app",
		AndroidCertFingerprint: "AA:BB:CC",
	})
	resp := doGet(t, app, "/.well-known/assetlinks.json")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

func TestAssetLinks_PackageAndFingerprint(t *testing.T) {
	app := newApp(config.ServerConfig{
		AndroidPackageName:     "com.example.app",
		AndroidCertFingerprint: "AA:BB:CC",
	})
	resp := doGet(t, app, "/.well-known/assetlinks.json")
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var out []map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("parse JSON: %v (body: %s)", err, b)
	}
	if len(out) == 0 {
		t.Fatal("expected at least one assetlinks entry")
	}
	target, ok := out[0]["target"].(map[string]any)
	if !ok {
		t.Fatal("missing target")
	}
	if target["package_name"] != "com.example.app" {
		t.Errorf("package_name = %v, want com.example.app", target["package_name"])
	}
	fps, ok := target["sha256_cert_fingerprints"].([]any)
	if !ok || len(fps) == 0 {
		t.Fatal("missing sha256_cert_fingerprints")
	}
	if fps[0] != "AA:BB:CC" {
		t.Errorf("fingerprint = %v, want AA:BB:CC", fps[0])
	}
}

func TestAssetLinks_CacheControl(t *testing.T) {
	app := newApp(config.ServerConfig{AndroidPackageName: "b", AndroidCertFingerprint: "fp"})
	resp := doGet(t, app, "/.well-known/assetlinks.json")
	cc := resp.Header.Get("Cache-Control")
	if cc == "" {
		t.Error("Cache-Control header missing")
	}
}
