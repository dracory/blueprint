package product_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/app"
	"project/internal/config"
	productDir "project/internal/controllers/product"
	"project/internal/links"
	"project/internal/testutils"

	"github.com/dracory/rtr"
	"github.com/dracory/test"
	"github.com/dracory/userstore"
)

func newApp(t *testing.T) app.AppInterface {
	t.Helper()
	cfg := testutils.DefaultConf()
	cfg.SetCacheStoreUsed(true)
	cfg.SetSessionStoreUsed(true)
	cfg.SetUserStoreUsed(true)
	return testutils.Setup(testutils.WithCfg(cfg))
}

func serve(t *testing.T, app app.AppInterface, method, path string, opts *test.NewRequestOptions) *httptest.ResponseRecorder {
	t.Helper()

	options := test.NewRequestOptions{}
	if opts != nil {
		options = *opts
	}
	req, err := test.NewRequest(method, path, options)
	if err != nil {
		t.Fatalf("could not create request: %v", err)
	}

	rr := httptest.NewRecorder()
	r := rtr.NewRouter()
	r.AddRoutes(productDir.Routes(app))
	r.ServeHTTP(rr, req)
	return rr
}

func authOptions(app app.AppInterface, t *testing.T, userID string) *test.NewRequestOptions {
	t.Helper()

	user, session, err := testutils.SeedUserAndSession(app.GetUserStore(), app.GetSessionStore(), userID, httptest.NewRequest("GET", "/", nil), 1)
	if err != nil {
		t.Fatal(err)
	}

	user.SetStatus(userstore.USER_STATUS_ACTIVE)
	user.SetFirstName("Test")
	user.SetLastName("User")
	user.SetCountry("US")
	user.SetTimezone("America/New_York")
	if err := app.GetUserStore().UserUpdate(context.Background(), user); err != nil {
		t.Fatal(err)
	}

	return &test.NewRequestOptions{
		Context: map[any]any{
			config.AuthenticatedUserContextKey{}:    user,
			config.AuthenticatedSessionContextKey{}: session,
		},
	}
}

func TestProductRoutes_PathsRegistered(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	routes := productDir.Routes(app)

	expected := []string{
		links.USER_HOME,
		links.PRODUCT_USER_CHATS,
		links.PRODUCT_USER_CHAT,
		links.PRODUCT_USER_PERSONAS,
		links.PRODUCT_USER_PROMPTS,
		links.PRODUCT_ADMIN_HOME,
		links.PRODUCT_ADMIN_PROVIDERS,
		links.PRODUCT_ADMIN_MODELS,
		links.PRODUCT_ADMIN_MCPS,
		links.ADMIN_HOME,
		links.DASHBOARD_LEGACY,
		links.DASHBOARD_LEGACY + links.CATCHALL,
	}

	for _, path := range expected {
		found := false
		for _, rt := range routes {
			if rt.GetPath() == path {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected product route %q not registered", path)
		}
	}
}

func TestProductUserPage_UnauthenticatedRedirectsToLogin(t *testing.T) {
	t.Parallel()

	app := newApp(t)

	for _, path := range []string{
		links.USER_HOME,
		links.PRODUCT_USER_CHATS,
		links.PRODUCT_USER_CHAT,
		links.PRODUCT_USER_PERSONAS,
		links.PRODUCT_USER_PROMPTS,
	} {
		rr := serve(t, app, http.MethodGet, path, nil)
		if rr.Code != http.StatusSeeOther {
			t.Errorf("path %q: expected %d for unauthenticated user, got %d", path, http.StatusSeeOther, rr.Code)
		}
	}
}

func TestProductAdminPage_UnauthenticatedRedirectsToLogin(t *testing.T) {
	t.Parallel()

	app := newApp(t)

	for _, path := range []string{
		links.PRODUCT_ADMIN_HOME,
		links.PRODUCT_ADMIN_PROVIDERS,
		links.PRODUCT_ADMIN_MODELS,
		links.PRODUCT_ADMIN_MCPS,
	} {
		rr := serve(t, app, http.MethodGet, path, nil)
		if rr.Code != http.StatusSeeOther {
			t.Errorf("path %q: expected %d for unauthenticated user, got %d", path, http.StatusSeeOther, rr.Code)
		}
	}
}

func TestProductAdminPage_NonAdminRedirected(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	opts := authOptions(app, t, test.USER_01)

	for _, path := range []string{
		links.PRODUCT_ADMIN_HOME,
		links.PRODUCT_ADMIN_PROVIDERS,
		links.PRODUCT_ADMIN_MODELS,
		links.PRODUCT_ADMIN_MCPS,
	} {
		rr := serve(t, app, http.MethodGet, path, opts)
		if rr.Code != http.StatusSeeOther {
			t.Errorf("path %q: expected %d for non-admin user, got %d", path, http.StatusSeeOther, rr.Code)
		}
	}
}

func TestProductUserPage_ServesEmbeddedPage(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	opts := authOptions(app, t, test.USER_01)

	rr := serve(t, app, http.MethodGet, links.PRODUCT_USER_PERSONAS, opts)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d (%.200q)", http.StatusOK, rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "__SWIFTAI_BOOTSTRAP__") {
		t.Fatal("expected bootstrap snippet injected into user page")
	}
	if !strings.Contains(rr.Body.String(), `"admin":false`) {
		t.Fatal("expected admin flag false for regular user")
	}
	if !strings.Contains(rr.Body.String(), "/product/shared/") {
		t.Fatal("expected page content to reference shared product assets")
	}
}

func TestProductAdminPage_ServesEmbeddedPageWithAdminFlag(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	opts := authOptions(app, t, test.ADMIN_01)

	rr := serve(t, app, http.MethodGet, links.PRODUCT_ADMIN_HOME, opts)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d (%.200q)", http.StatusOK, rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"admin":true`) {
		t.Fatal("expected admin flag true for administrator")
	}
	if !strings.Contains(rr.Body.String(), "/admin/providers") {
		t.Fatal("expected admin home to link to admin providers page")
	}
}

func TestProductAdminRedirect(t *testing.T) {
	t.Parallel()

	app := newApp(t)

	for _, path := range []string{links.ADMIN_HOME, links.ADMIN_HOME + "/"} {
		rr := serve(t, app, http.MethodGet, path, nil)
		if rr.Code != http.StatusPermanentRedirect {
			t.Fatalf("path %q: expected %d, got %d", path, http.StatusPermanentRedirect, rr.Code)
		}
		if loc := rr.Header().Get("Location"); loc != links.PRODUCT_ADMIN_HOME {
			t.Fatalf("path %q: expected Location %q, got %q", path, links.PRODUCT_ADMIN_HOME, loc)
		}
	}
}

func TestDashboardRedirects(t *testing.T) {
	t.Parallel()

	app := newApp(t)

	cases := []struct {
		path     string
		expected string
	}{
		{"/dashboard", "/user"},
		{"/dashboard/", "/user"},
		{"/dashboard/home", "/user"},
		{"/dashboard/index.html", "/user"},
		{"/dashboard/chats", "/user/chats"},
		{"/dashboard/chat", "/user/chat"},
		{"/dashboard/personas", "/user/personas"},
		{"/dashboard/prompts", "/user/prompts"},
		{"/dashboard/providers", "/admin/providers"},
		{"/dashboard/models", "/admin/models"},
		{"/dashboard/mcps", "/admin/mcps"},
		{"/dashboard/shared/api.js", "/product/shared/api.js"},
		{"/dashboard/shared/styles/theme.css", "/product/shared/styles/theme.css"},
		{"/dashboard/unknown-thing", "/user"},
	}

	for _, tc := range cases {
		rr := serve(t, app, http.MethodGet, tc.path, nil)
		if rr.Code != http.StatusPermanentRedirect {
			t.Errorf("path %q: expected %d, got %d", tc.path, http.StatusPermanentRedirect, rr.Code)
			continue
		}
		if loc := rr.Header().Get("Location"); loc != tc.expected {
			t.Errorf("path %q: expected Location %q, got %q", tc.path, tc.expected, loc)
		}
	}
}

func TestProductFileRoutes_AuthAndContent(t *testing.T) {
	t.Parallel()

	app := newApp(t)

	// Unauthenticated requests to product files redirect to login instead of
	// falling through to the scaffold catch-alls.
	rr := serve(t, app, http.MethodGet, "/user/chat/script.js", nil)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("expected %d for unauthenticated asset request, got %d", http.StatusSeeOther, rr.Code)
	}

	rr = serve(t, app, http.MethodGet, "/admin/providers/index.html", nil)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("expected %d for unauthenticated admin file request, got %d", http.StatusSeeOther, rr.Code)
	}

	// An authenticated non-admin can fetch user-area assets but not
	// admin-area files.
	userOpts := authOptions(app, t, test.USER_01)

	rr = serve(t, app, http.MethodGet, "/user/chat/script.js", userOpts)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d for user asset, got %d", http.StatusOK, rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Fatalf("expected javascript content type, got %q", ct)
	}

	rr = serve(t, app, http.MethodGet, "/admin/providers/index.html", userOpts)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("expected %d for non-admin admin file request, got %d", http.StatusSeeOther, rr.Code)
	}

	// An administrator can fetch admin-area files.
	adminOpts := authOptions(app, t, test.ADMIN_01)

	rr = serve(t, app, http.MethodGet, "/admin/providers/index.html", adminOpts)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d for admin file, got %d", http.StatusOK, rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "__SWIFTAI_BOOTSTRAP__") {
		t.Fatal("expected bootstrap snippet injected into admin file page")
	}
}

func TestDashboardRedirect_PreservesQueryString(t *testing.T) {
	t.Parallel()

	app := newApp(t)

	rr := serve(t, app, http.MethodGet, "/dashboard/chat?id=abc123", nil)
	if rr.Code != http.StatusPermanentRedirect {
		t.Fatalf("expected %d, got %d", http.StatusPermanentRedirect, rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "/user/chat?id=abc123" {
		t.Fatalf("expected query preserved, got %q", loc)
	}
}
