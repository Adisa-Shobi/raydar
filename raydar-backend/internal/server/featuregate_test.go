package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/domain"
)

type fakeFlags struct{ on bool }

func (f fakeFlags) IsEnabled(context.Context, featureflags.Flag, featureflags.EvalContext) bool {
	return f.on
}

func (fakeFlags) Close() error { return nil }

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
