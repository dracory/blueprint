package product_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/app"
	productDir "project/internal/controllers/product"
	"project/internal/links"
	"project/internal/testutils"

	"github.com/dracory/rtr"
	"github.com/dracory/test"
)

func newApp(t *testing.T) app.AppInterface {
	t.Helper()
	cfg := testutils.DefaultConf()
	cfg.SetCacheStoreUsed(true)
	cfg.SetSessionStoreUsed(true)
	cfg.SetUserStoreUsed(true)
	return testutils.Setup(testutils.WithCfg(cfg))
}

func serve(t *testing.T, app app.AppInterface, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req, err := test.NewRequest(method, path, test.NewRequestOptions{})
	if err != nil {
		t.Fatalf("could not create request: %v", err)
	}
	rr := httptest.NewRecorder()
	r := rtr.NewRouter()
	r.AddRoutes(productDir.Routes(app))
	r.ServeHTTP(rr, req)
	return rr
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

func TestProductPages_ArePublicPortableShells(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	paths := []string{
		links.USER_HOME,
		links.PRODUCT_USER_CHATS,
		links.PRODUCT_USER_CHAT,
		links.PRODUCT_USER_PERSONAS,
		links.PRODUCT_USER_PROMPTS,
		links.PRODUCT_ADMIN_HOME,
		links.PRODUCT_ADMIN_PROVIDERS,
		links.PRODUCT_ADMIN_MODELS,
		links.PRODUCT_ADMIN_MCPS,
	}
	for _, path := range paths {
		rr := serve(t, app, http.MethodGet, path)
		if rr.Code != http.StatusOK {
			t.Errorf("path %q: expected public shell status %d, got %d", path, http.StatusOK, rr.Code)
			continue
		}
		if strings.Contains(rr.Body.String(), "__SWIFTAI_BOOTSTRAP__") {
			t.Errorf("path %q: public portable shell must not depend on server bootstrap injection", path)
		}
	}
}

func TestProductPageContent(t *testing.T) {
	t.Parallel()
	app := newApp(t)

	rr := serve(t, app, http.MethodGet, links.PRODUCT_USER_PERSONAS)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d (%.200q)", http.StatusOK, rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "/shared/") {
		t.Fatal("expected page content to reference shared product assets")
	}

	rr = serve(t, app, http.MethodGet, links.PRODUCT_ADMIN_HOME)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d (%.200q)", http.StatusOK, rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "/admin/providers") {
		t.Fatal("expected admin home to link to admin providers page")
	}
}

func TestProductAdminRedirect(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	for _, path := range []string{links.ADMIN_HOME, links.ADMIN_HOME + "/"} {
		rr := serve(t, app, http.MethodGet, path)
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
		{"/dashboard/shared/api.js", "/shared/api.js"},
		{"/dashboard/shared/styles/theme.css", "/shared/styles/theme-product.css"},
		{"/dashboard/unknown-thing", "/user"},
	}
	for _, tc := range cases {
		rr := serve(t, app, http.MethodGet, tc.path)
		if rr.Code != http.StatusPermanentRedirect {
			t.Errorf("path %q: expected %d, got %d", tc.path, http.StatusPermanentRedirect, rr.Code)
			continue
		}
		if loc := rr.Header().Get("Location"); loc != tc.expected {
			t.Errorf("path %q: expected Location %q, got %q", tc.path, tc.expected, loc)
		}
	}
}

func TestProductFileRoutes_PublicAssetsAndContentTypes(t *testing.T) {
	t.Parallel()
	app := newApp(t)

	rr := serve(t, app, http.MethodGet, "/user/chat/script.js")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d for user asset, got %d", http.StatusOK, rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Fatalf("expected javascript content type, got %q", ct)
	}

	rr = serve(t, app, http.MethodGet, "/admin/providers/index.html")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d for admin shell file, got %d", http.StatusOK, rr.Code)
	}
	if strings.Contains(rr.Body.String(), "__SWIFTAI_BOOTSTRAP__") {
		t.Fatal("admin shell must not depend on server bootstrap injection")
	}
}

func TestDashboardRedirect_PreservesQueryString(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	rr := serve(t, app, http.MethodGet, "/dashboard/chat?id=abc123")
	if rr.Code != http.StatusPermanentRedirect {
		t.Fatalf("expected %d, got %d", http.StatusPermanentRedirect, rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "/user/chat?id=abc123" {
		t.Fatalf("expected query preserved, got %q", loc)
	}
}
