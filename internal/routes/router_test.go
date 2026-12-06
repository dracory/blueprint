package routes_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/routes"
	"project/internal/testutils"
)

func TestRoutes_HTTPWorkflows_WebsiteHomeReturnsOk(t *testing.T) {
	t.Parallel()

	app := testutils.Setup(
		testutils.WithCacheStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	router := routes.WithStaticFallback(routes.Router(app))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	body := rr.Body.String()
	if !strings.Contains(strings.ToLower(body), "<!doctype html>") {
		t.Fatalf("expected response to contain html doctype, got %q", body)
	}

	// The home page is the embedded static site, which redirects to /website/home.
	if !strings.Contains(body, "/website/home") {
		t.Fatalf("expected embedded static home page, got %q", body)
	}
}

func TestRoutes_HTTPWorkflows_APIAuthLoginRegistered(t *testing.T) {
	t.Parallel()

	app := testutils.Setup(
		testutils.WithCacheStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	router := routes.Router(app)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"once":"invalid"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if !strings.Contains(rr.Body.String(), `"status":"error"`) ||
		!strings.Contains(rr.Body.String(), `"message":"once is invalid"`) {
		t.Fatalf("expected public API login JSON error, got status %d body %q", rr.Code, rr.Body.String())
	}
}

func TestRoutes_HTTPWorkflows_UserHomeIsPublicPortableShell(t *testing.T) {
	t.Parallel()

	app := testutils.Setup(
		testutils.WithCacheStore(true),
		testutils.WithGeoStore(true),
		testutils.WithSessionStore(true),
		testutils.WithShopStore(true),
		testutils.WithUserStore(true),
	)
	router := routes.Router(app)

	req := httptest.NewRequest(http.MethodGet, "/user", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
	if strings.Contains(rr.Body.String(), "__SWIFTAI_BOOTSTRAP__") {
		t.Fatal("portable static shell must not depend on server bootstrap injection")
	}
}

func TestRoutes_StaticAuthFlowPagesServedDespitePackageMux(t *testing.T) {
	t.Parallel()

	app := testutils.Setup(
		testutils.WithCacheStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	router := routes.WithStaticFallback(routes.Router(app))

	paths := []string{
		"/auth/authknight/login",
		"/auth/authknight/auth",
		"/auth/authknight/logout",
		"/auth/authknight/complete-registration",
	}
	for _, path := range paths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Errorf("%s status = %d, want static auth shell 200", path, rr.Code)
		}
		if !strings.Contains(strings.ToLower(rr.Body.String()), "<!doctype html>") {
			t.Errorf("%s did not serve static html", path)
		}
	}
}
