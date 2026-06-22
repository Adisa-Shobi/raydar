package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/entitlement"
)

type fakeFlags struct{ on bool }

func (f fakeFlags) IsEnabled(context.Context, featureflags.Flag, featureflags.EvalContext) bool {
	return f.on
}

func (fakeFlags) Close() error { return nil }

// fakeResolver is a test double for entitlement.Resolver.
type fakeResolver struct{ hasPlus bool }

func (f *fakeResolver) ResolveEntitlement(_ context.Context, _ string) (domain.EntitlementState, error) {
	return domain.EntitlementState{HasPlus: f.hasPlus}, nil
}

// TestPlusFeatureGatesChain locks the two-axis chain ordering:
//   - flag OFF → 404 regardless of Plus status (don't reveal an unlaunched feature)
//   - flag ON + free → 402 PLUS_REQUIRED
//   - flag ON + Plus → 200
//
// This ordering must never be swapped; a free user should never see a 402 for an
// unlaunched feature.
func TestPlusFeatureGatesChain(t *testing.T) {
	cases := []struct {
		name     string
		flagOn   bool
		hasPlus  bool
		wantCode int
	}{
		{"flag off + free user → 404", false, false, http.StatusNotFound},
		{"flag off + plus user → 404", false, true, http.StatusNotFound},
		{"flag on + free user → 402", true, false, http.StatusPaymentRequired},
		{"flag on + plus user → 200", true, true, http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resolver := &fakeResolver{hasPlus: tc.hasPlus}
			feature := entitlement.PlusInsights

			app := fiber.New()
			// Inject auth user (RequireAuth would do this in prod).
			app.Use(func(c *fiber.Ctx) error {
				c.Locals("user", &domain.AuthUser{ID: "user-1"})
				return c.Next()
			})
			gates := plusFeatureGates(fakeFlags{on: tc.flagOn}, "secret", resolver, nil, feature)
			app.Get("/x", append(gates, func(c *fiber.Ctx) error {
				return c.SendStatus(http.StatusOK)
			})...)

			resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/x", nil), -1)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != tc.wantCode {
				t.Errorf("%s: got %d, want %d", tc.name, resp.StatusCode, tc.wantCode)
			}
		})
	}
}

func TestFeatureGate(t *testing.T) {
	cases := []struct {
		name string
		on   bool
		want int
	}{
		{"enabled passes through", true, http.StatusOK},
		{"disabled returns 404", false, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()
			app.Use(func(c *fiber.Ctx) error {
				c.Locals("user", &domain.AuthUser{ID: "user-1"})
				return c.Next()
			})
			app.Get(
				"/x",
				featureGate(fakeFlags{on: tc.on}, featureflags.FlagSubmitNewBank, "secret"),
				func(c *fiber.Ctx) error { return c.SendStatus(http.StatusOK) },
			)
			resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/x", nil), -1)
			if resp.StatusCode != tc.want {
				t.Fatalf("%s: got %d, want %d", tc.name, resp.StatusCode, tc.want)
			}
		})
	}
}
