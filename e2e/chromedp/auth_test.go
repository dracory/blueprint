package chromedp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// Credentials of the users seeded by e2e/browser (seed.go).
const (
	seedAdminEmail      = "e2e-admin@blueprint.local"
	seedUserEmail       = "e2e-user@blueprint.local"
	seedIncompleteEmail = "e2e-incomplete@blueprint.local"
	seedPassword        = "password123"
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

func TestIncompleteUserCompletesRegistrationInStaticFlow(t *testing.T) {
	token, ok := sessionKeys(t)[seedIncompleteEmail]
	if !ok || token == "" {
		t.Fatalf("no seeded session key for %q", seedIncompleteEmail)
	}

	ctx := newTab(t)
	err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL+"/auth/authknight/login"),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Evaluate(fmt.Sprintf(
			"localStorage.setItem('swiftai.session.v1', JSON.stringify({auth_token: %q, email: %q, createdAt: new Date().toISOString(), needs_registration: true, is_admin: false}));",
			token, seedIncompleteEmail), nil),
	)
	if err != nil {
		t.Fatalf("injecting incomplete product session failed: %v", err)
	}

	apiReq, err := http.NewRequest(http.MethodPost, baseURL+"/api/persona-count", strings.NewReader("{}"))
	if err != nil {
		t.Fatalf("creating incomplete API check failed: %v", err)
	}
	apiReq.Header.Set("Authorization", "Bearer "+token)
	apiReq.Header.Set("Content-Type", "application/json")
	apiRes, err := http.DefaultClient.Do(apiReq)
	if err != nil {
		t.Fatalf("checking incomplete API block failed: %v", err)
	}
	defer apiRes.Body.Close()
	var blocked map[string]any
	if err := json.NewDecoder(apiRes.Body).Decode(&blocked); err != nil {
		t.Fatalf("decoding incomplete API block failed: %v", err)
	}
	data, _ := blocked["data"].(map[string]any)
	if blocked["message"] != "registration incomplete" || data["code"] != "registration_incomplete" {
		t.Fatalf("incomplete user was not hard-blocked before completion: %#v", blocked)
	}

	navigate(t, ctx, baseURL+"/user")
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(location(t, ctx), "/auth/authknight/complete-registration") {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if got := location(t, ctx); !strings.Contains(got, "/auth/authknight/complete-registration") {
		t.Fatalf("incomplete user did not reach completion page, on %s", got)
	}

	err = chromedp.Run(ctx,
		chromedp.WaitReady("input[name='first_name']", chromedp.ByQuery),
		chromedp.SendKeys("input[name='first_name']", "Complete", chromedp.ByQuery),
		chromedp.SendKeys("input[name='last_name']", "User", chromedp.ByQuery),
		chromedp.Click("button[type='submit']", chromedp.ByQuery),
	)
	if err != nil {
		t.Fatalf("submitting completion form failed: %v", err)
	}

	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(location(t, ctx), "/user") {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if got := location(t, ctx); !strings.Contains(got, "/user") {
		t.Fatalf("completed user did not return to /user, on %s", got)
	}
	mustExist(t, ctx, "dashboard-layout")

	var sessionJSON string
	err = chromedp.Run(ctx,
		chromedp.Evaluate("localStorage.getItem('swiftai.session.v1')", &sessionJSON),
	)
	if err != nil {
		t.Fatalf("reading completed session failed: %v", err)
	}
	if !strings.Contains(sessionJSON, "\"needs_registration\":false") {
		t.Fatalf("session did not record completed registration: %s", sessionJSON)
	}
}

func TestSeededUserCannotAccessAdmin(t *testing.T) {
	ctx := productSession(t, seedUserEmail)
	navigate(t, ctx, baseURL+"/user")
	waitForPath(t, ctx, "/user")

	// The public admin shell uses a client-side UX guard; admin API endpoints
	// remain the real authorization boundary.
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
