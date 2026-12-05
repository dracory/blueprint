package chromedp

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// Credentials of the users seeded by e2e/browser (seed.go).
const (
	seedAdminEmail = "e2e-admin@blueprint.local"
	seedUserEmail  = "e2e-user@blueprint.local"
	seedPassword   = "password123"
)

func TestLoginPageLoads(t *testing.T) {
	ctx := newTab(t)
	navigate(t, ctx, baseURL+"/auth/login")
	mustExist(t, ctx, `input[name="email"]`, `input[name="password"]`)
}

func TestHomePageLoads(t *testing.T) {
	ctx := newTab(t)
	navigate(t, ctx, baseURL+"/")

	// The product home page is the embedded static SwiftAI site.
	var h1 string
	err := chromedp.Run(ctx,
		chromedp.Evaluate(`document.querySelector('h1')?.innerText ?? ''`, &h1),
	)
	if err != nil {
		t.Fatalf("reading h1 failed: %v", err)
	}
	if !strings.Contains(strings.ToLower(h1), "swiftai") {
		t.Fatalf("expected heading to mention SwiftAI, got %q", h1)
	}
}

func TestSeededAdminLandsOnAdmin(t *testing.T) {
	ctx := productSession(t, seedAdminEmail)
	navigate(t, ctx, baseURL+"/admin")

	// /admin redirects to the product admin dashboard.
	waitForPath(t, ctx, "/admin/home")

	// The product page must actually render, not bounce to the AuthKnight
	// login: a valid localStorage token keeps apiPost calls authenticated.
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(location(t, ctx), "/admin/home") {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if got := location(t, ctx); !strings.Contains(got, "/admin/home") {
		t.Fatalf("admin product page did not stay loaded, on %s", got)
	}
}

func TestSeededUserLandsOnUser(t *testing.T) {
	ctx := productSession(t, seedUserEmail)
	navigate(t, ctx, baseURL+"/user")
	waitForPath(t, ctx, "/user")

	// The user product home renders the dashboard layout.
	mustExist(t, ctx, "dashboard-layout")
}

func TestSeededUserCannotAccessAdmin(t *testing.T) {
	ctx := productSession(t, seedUserEmail)
	navigate(t, ctx, baseURL+"/user")
	waitForPath(t, ctx, "/user")

	// AdminMiddleware redirects non-admins away from /admin.
	navigate(t, ctx, baseURL+"/admin")
	waitForPathGone(t, ctx, "/admin")
}

// login opens the login page, submits the seeded credentials, and
// returns the tab context for further assertions. The page script
// waits 2s on success before redirecting, so callers must poll the
// location (waitForPath) rather than assert immediately.
func login(t *testing.T, email string) context.Context {
	t.Helper()
	ctx := newTab(t)
	err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL+"/auth/login"),
		chromedp.WaitReady(`input[name="email"]`, chromedp.ByQuery),
		chromedp.SendKeys(`input[name="email"]`, email, chromedp.ByQuery),
		chromedp.SendKeys(`input[name="password"]`, seedPassword, chromedp.ByQuery),
		// The dracory/auth package submits via JS onclick, not a submit
		// button: <button class="ButtonLogin ...">.
		chromedp.Click(`button.ButtonLogin`, chromedp.ByQuery),
		chromedp.Sleep(500*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("login as %s failed: %v", email, err)
	}
	return ctx
}
