package entitlement_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/core/access"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/entitlement"
)

// fakeResolver is a test double for entitlement.Resolver.
type fakeResolver struct {
	state domain.EntitlementState
	err   error
}

func (f *fakeResolver) ResolveEntitlement(_ context.Context, _ string) (domain.EntitlementState, error) {
	return f.state, f.err
}

// seedUser injects a dummy AuthUser into c.Locals so the middleware can read it.
func seedUser(c *fiber.Ctx) error {
	c.Locals("user", &domain.AuthUser{ID: "user-1"})
	return c.Next()
}

// handlerCalled is a terminal handler that records whether it was reached.
func handlerCalled(reached *bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		*reached = true
		return c.SendStatus(http.StatusOK)
	}
}

func TestRequirePlus_FreeUser_Returns402(t *testing.T) {
	r := &fakeResolver{state: domain.FreeEntitlement()}

	reached := false
	app := fiber.New()
	app.Use(seedUser)
	app.Get("/x",
		entitlement.RequirePlus(r, access.PlusInsights, nil),
		handlerCalled(&reached),
	)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/x", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusPaymentRequired {
		t.Errorf("status: got %d, want 402", resp.StatusCode)
	}
	if reached {
		t.Error("handler should not have been called for a free user")
	}

	var body struct {
		Error struct {
			Code    string         `json:"code"`
			Details map[string]any `json:"details"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Code != "PLUS_REQUIRED" {
		t.Errorf("code: got %q, want PLUS_REQUIRED", body.Error.Code)
	}
	if got, ok := body.Error.Details["feature"].(string); !ok || got != "insights" {
		t.Errorf("details.feature: got %v, want \"insights\"", body.Error.Details["feature"])
	}
}

func TestRequirePlus_PlusUser_Passes(t *testing.T) {
	r := &fakeResolver{state: domain.EntitlementState{HasPlus: true}}

	reached := false
	var (
		gotState     domain.EntitlementState
		gotStateBool bool
		gotHasPlus   bool
		gotResolved  bool
	)

	app := fiber.New()
	app.Use(seedUser)
	app.Get("/x",
		entitlement.RequirePlus(r, access.PlusInsights, nil),
		func(c *fiber.Ctx) error {
			reached = true
			gotState, gotStateBool = entitlement.State(c)
			gotHasPlus = entitlement.HasPlus(c)
			gotResolved = entitlement.Resolved(c)
			return c.SendStatus(http.StatusOK)
		},
	)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/x", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status: got %d, want 200", resp.StatusCode)
	}
	if !reached {
		t.Error("handler should have been called for a Plus user")
	}
	if !gotStateBool {
		t.Error("State(c) should return true")
	}
	if !gotState.HasPlus {
		t.Error("State(c).HasPlus should be true")
	}
	if !gotHasPlus {
		t.Error("HasPlus(c) should be true")
	}
	if !gotResolved {
		t.Error("Resolved(c) should be true")
	}
}

func TestRequirePlus_ResolverError_Returns500(t *testing.T) {
	r := &fakeResolver{err: errors.New("db down")}

	reached := false
	app := fiber.New()
	app.Use(seedUser)
	app.Get("/x",
		entitlement.RequirePlus(r, access.PlusInsights, nil),
		handlerCalled(&reached),
	)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/x", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status: got %d, want 500", resp.StatusCode)
	}
	if reached {
		t.Error("handler should not have been called on resolver error")
	}
}

func TestLoad_NeverBlocks(t *testing.T) {
	cases := []struct {
		name     string
		resolver *fakeResolver
		wantPlus bool
		wantRes  bool
	}{
		{
			name:     "free user passes, resolved true",
			resolver: &fakeResolver{state: domain.FreeEntitlement()},
			wantPlus: false,
			wantRes:  true,
		},
		{
			name:     "plus user passes, resolved true",
			resolver: &fakeResolver{state: domain.EntitlementState{HasPlus: true}},
			wantPlus: true,
			wantRes:  true,
		},
		{
			name:     "resolver error: passes, defaults to free, resolved false",
			resolver: &fakeResolver{err: errors.New("db down")},
			wantPlus: false,
			wantRes:  false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reached := false
			var gotPlus, gotResolved bool

			app := fiber.New()
			app.Use(seedUser)
			app.Get("/x",
				entitlement.Load(tc.resolver, nil),
				func(c *fiber.Ctx) error {
					reached = true
					gotPlus = entitlement.HasPlus(c)
					gotResolved = entitlement.Resolved(c)
					return c.SendStatus(http.StatusOK)
				},
			)

			resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/x", nil), -1)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusOK {
				t.Errorf("Load blocked: status %d", resp.StatusCode)
			}
			if !reached {
				t.Error("handler was not called")
			}
			if gotPlus != tc.wantPlus {
				t.Errorf("HasPlus: got %v, want %v", gotPlus, tc.wantPlus)
			}
			if gotResolved != tc.wantRes {
				t.Errorf("Resolved: got %v, want %v", gotResolved, tc.wantRes)
			}
		})
	}
}

func TestMissingGate_Fails_Safe(t *testing.T) {
	// Neither RequirePlus nor Load ran; helpers should default to false (no accidental grant).
	app := fiber.New()
	app.Use(seedUser)

	var gotPlus, gotResolved bool
	var gotStateBool bool

	app.Get("/x", func(c *fiber.Ctx) error {
		_, gotStateBool = entitlement.State(c)
		gotPlus = entitlement.HasPlus(c)
		gotResolved = entitlement.Resolved(c)
		return c.SendStatus(http.StatusOK)
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/x", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status: got %d, want 200", resp.StatusCode)
	}
	if gotStateBool {
		t.Error("State(c) second return should be false when no gate ran")
	}
	if gotPlus {
		t.Error("HasPlus(c) should be false when no gate ran")
	}
	if gotResolved {
		t.Error("Resolved(c) should be false when no gate ran")
	}
}
