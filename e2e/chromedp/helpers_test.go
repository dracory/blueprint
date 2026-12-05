package chromedp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// navigate loads url in the tab and waits for the page body to be
// ready — the pages are server-rendered so the DOM is complete at
// that point.
func navigate(t *testing.T, ctx context.Context, url string) {
	t.Helper()
	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body", chromedp.ByQuery),
	)
	if err != nil {
		t.Fatalf("navigate %s failed: %v", url, err)
	}
}

// count returns the number of elements matching the CSS selector.
func count(t *testing.T, ctx context.Context, sel string) int {
	t.Helper()
	var n int
	err := chromedp.Run(ctx,
		chromedp.Evaluate(fmt.Sprintf(`document.querySelectorAll(%q).length`, sel), &n),
	)
	if err != nil {
		t.Fatalf("query %q failed: %v", sel, err)
	}
	return n
}

// mustExist asserts every selector matches at least one element.
func mustExist(t *testing.T, ctx context.Context, sels ...string) {
	t.Helper()
	for _, sel := range sels {
		if n := count(t, ctx, sel); n == 0 {
			t.Errorf("expected at least one element matching %q", sel)
		}
	}
}

// bodyText returns the rendered page text.
func bodyText(t *testing.T, ctx context.Context) string {
	t.Helper()
	var text string
	if err := chromedp.Run(ctx, chromedp.Evaluate(`document.body.innerText`, &text)); err != nil {
		t.Fatalf("reading body text failed: %v", err)
	}
	return text
}

// location returns the tab's current URL.
func location(t *testing.T, ctx context.Context) string {
	t.Helper()
	var loc string
	if err := chromedp.Run(ctx, chromedp.Location(&loc)); err != nil {
		t.Fatalf("reading location failed: %v", err)
	}
	return loc
}

// waitForPath polls the tab URL until it contains wantPath.
func waitForPath(t *testing.T, ctx context.Context, wantPath string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(location(t, ctx), wantPath) {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("expected redirect containing %q, still on %s", wantPath, location(t, ctx))
}

// waitForPathGone polls the tab URL until it no longer contains path.
func waitForPathGone(t *testing.T, ctx context.Context, path string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if !strings.Contains(location(t, ctx), path) {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("expected to leave %q, still on %s", path, location(t, ctx))
}

// sessionKeys returns the bearer tokens seeded by e2e/browser, keyed by
// fixture email. The product UI (/user/*, /admin/*) authenticates API calls
// with a localStorage token rather than the session cookie, so tests inject
// it directly instead of driving the AuthKnight OAuth flow.
func sessionKeys(t *testing.T) map[string]string {
	t.Helper()

	path := filepath.Join("..", "..", "tmp", "e2e-browser-session.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading seeded session keys failed: %v", err)
	}

	var keys map[string]string
	if err := json.Unmarshal(data, &keys); err != nil {
		t.Fatalf("parsing seeded session keys failed: %v", err)
	}
	return keys
}

// productSession opens a tab, injects the seeded product-UI session for the
// given fixture email into localStorage, and returns the tab context.
func productSession(t *testing.T, email string) context.Context {
	t.Helper()

	token, ok := sessionKeys(t)[email]
	if !ok || token == "" {
		t.Fatalf("no seeded session key for %q", email)
	}

	ctx := newTab(t)
	// The product pages need both credentials: the session cookie for the
	// server-side route middleware and the localStorage bearer token for
	// the /api/* calls the pages make.
	err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL+"/auth/login"),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Evaluate(fmt.Sprintf(
			`localStorage.setItem('swiftai.session.v1', JSON.stringify({auth_token: %q, email: %q, createdAt: new Date().toISOString()}));`+
				`document.cookie = 'authtoken=%s; path=/';`,
			token, email, token), nil),
	)
	if err != nil {
		t.Fatalf("injecting product session for %s failed: %v", email, err)
	}
	return ctx
}
