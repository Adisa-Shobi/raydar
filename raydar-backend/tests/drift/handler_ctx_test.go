// TestHandlerUserContextDrift guards against handlers using c.Context() (the
// raw fasthttp ctx) instead of c.UserContext(), which loses the principal the
// auth middleware stashed and makes any downstream rls.Do fail with
// rls.ErrNoPrincipal.
package drift

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// handlerFilesAllowedRawContext lists handler files permitted to call
// c.Context() because some or all of their routes run before the RLS tx
// exists (unauthenticated) or intentionally outside it (webhooks). Each is
// audited: files here either have no auth middleware in front of any route,
// or only the specific ungated routes within them use c.Context().
var handlerFilesAllowedRawContext = map[string]bool{
	"auth/handler.go":       true, // signup/login/refresh/etc. run before any user is known
	"auth/middleware.go":    true, // ValidateToken runs before the tx is opened
	"admin/auth/handler.go": true, // admin login, same reasoning as auth/handler.go
	"webhook/handler.go":    true, // provider webhooks, no user session
	"billing/handler.go":    true, // HandleWebhook: RevenueCat webhook, no user session
	"oauth/handler.go":      true, // Callback: OAuth redirect lands before requireAuth
}

var rawCtxCall = regexp.MustCompile(`\bc\.Context\(\)`)

func TestHandlerUserContextDrift(t *testing.T) {
	root := repoRoot(t)
	handlerDir := filepath.Join(root, "internal", "handler")

	err := filepath.Walk(handlerDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(handlerDir, path)
		if err != nil {
			return err
		}
		if handlerFilesAllowedRawContext[rel] {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, loc := range rawCtxCall.FindAllIndex(body, -1) {
			line := 1
			for _, b := range body[:loc[0]] {
				if b == '\n' {
					line++
				}
			}
			t.Errorf("%s:%d: uses c.Context() instead of c.UserContext() — this discards the caller "+
				"identity the auth middleware stashed for this route, so any downstream rls.Do call fails "+
				"with rls.ErrNoPrincipal. If this handler genuinely has no middleware-supplied principal "+
				"(e.g. an unauthenticated route), add it to handlerFilesAllowedRawContext.",
				filepath.Join("internal", "handler", rel), line)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", handlerDir, err)
	}
}
