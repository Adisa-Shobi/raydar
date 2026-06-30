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

func newApp(cfg config.ServerConfig, appleTeamID string) *fiber.App {
	app := fiber.New()
	wellknownhandler.NewHandler(cfg, appleTeamID).RegisterRoutes(app)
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
		IOSAppBundleIDs: []string{"com.example.app"},
	}, "TEAMABC")
	resp := doGet(t, app, "/.well-known/apple-app-site-association")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

func TestAppleAppSiteAssociation_AppIDs(t *testing.T) {
	app := newApp(config.ServerConfig{
		IOSAppBundleIDs: []string{"com.example.app", "com.example.app.staging"},
	}, "TEAMABC")
	resp := doGet(t, app, "/.well-known/apple-app-site-association")
	body := parseJSON(t, resp)

	applinks, ok := body["applinks"].(map[string]any)
	if !ok {
		t.Fatal("missing applinks key")
	}
	details, ok := applinks["details"].([]any)
	if !ok {
		t.Fatal("missing applinks.details")
	}
	if len(details) != 2 {
		t.Fatalf("expected 2 details entries, got %d", len(details))
	}
	for i, wantBundle := range []string{"com.example.app", "com.example.app.staging"} {
		detail, ok := details[i].(map[string]any)
		if !ok {
			t.Fatalf("entry %d: not an object", i)
		}
		wantAppID := "TEAMABC." + wantBundle
		if detail["appID"] != wantAppID {
			t.Errorf("entry %d: appID = %v, want %q", i, detail["appID"], wantAppID)
		}
		
		appIDs, ok := detail["appIDs"].([]any)
		if !ok || len(appIDs) != 1 || appIDs[0] != wantAppID {
			t.Errorf("entry %d: appIDs = %v, want [%q]", i, detail["appIDs"], wantAppID)
		}
		
		paths, ok := detail["paths"].([]any)
		if !ok || len(paths) != 1 || paths[0] != "*" {
			t.Errorf("entry %d: paths = %v, want [*]", i, detail["paths"])
		}
	}
}

func TestAppleAppSiteAssociation_CacheControl(t *testing.T) {
	app := newApp(config.ServerConfig{IOSAppBundleIDs: []string{"b"}}, "T")
	resp := doGet(t, app, "/.well-known/apple-app-site-association")
	cc := resp.Header.Get("Cache-Control")
	if cc == "" {
		t.Error("Cache-Control header missing")
	}
}

func TestAssetLinks_StatusAndContentType(t *testing.T) {
	app := newApp(config.ServerConfig{
		AndroidPackageNames:    []string{"com.example.app"},
		AndroidCertFingerprint: "AA:BB:CC",
	}, "")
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
		AndroidPackageNames:    []string{"com.example.app", "com.example.app.dev"},
		AndroidCertFingerprint: "AA:BB:CC",
	}, "")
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
	if len(out) != 2 {
		t.Fatalf("expected 2 assetlinks entries, got %d", len(out))
	}
	for i, pkg := range []string{"com.example.app", "com.example.app.dev"} {
		target, ok := out[i]["target"].(map[string]any)
		if !ok {
			t.Fatalf("entry %d: missing target", i)
		}
		if target["package_name"] != pkg {
			t.Errorf("entry %d: package_name = %v, want %s", i, target["package_name"], pkg)
		}
		fps, ok := target["sha256_cert_fingerprints"].([]any)
		if !ok || len(fps) == 0 {
			t.Fatalf("entry %d: missing sha256_cert_fingerprints", i)
		}
		if fps[0] != "AA:BB:CC" {
			t.Errorf("entry %d: fingerprint = %v, want AA:BB:CC", i, fps[0])
		}
	}
}

func TestAssetLinks_CacheControl(t *testing.T) {
	app := newApp(config.ServerConfig{AndroidPackageNames: []string{"b"}, AndroidCertFingerprint: "fp"}, "")
	resp := doGet(t, app, "/.well-known/assetlinks.json")
	cc := resp.Header.Get("Cache-Control")
	if cc == "" {
		t.Error("Cache-Control header missing")
	}
}
