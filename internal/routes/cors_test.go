package routes_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"project/internal/app"
	"project/internal/routes"
	"project/internal/testutils"
)

func corsApp(t *testing.T, origins ...string) app.AppInterface {
	t.Helper()
	app := testutils.Setup(
		testutils.WithCacheStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	app.GetConfig().SetCORSAllowedOrigins(origins)
	return app
}

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"success"}`))
	})
}

func TestCORS_AllowedOriginGetsHeader(t *testing.T) {
	t.Parallel()

	app := corsApp(t, "https://app.example.com")
	handler := routes.WithCORS(app, okHandler())

	req := httptest.NewRequest(http.MethodPost, "/api/provider-list", nil)
	req.Header.Set("Origin", "https://app.example.com")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
		t.Fatalf("expected ACAO https://app.example.com, got %q", got)
	}
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestCORS_DisallowedOriginGetsNoHeader(t *testing.T) {
	t.Parallel()

	app := corsApp(t, "https://app.example.com")
	handler := routes.WithCORS(app, okHandler())

	req := httptest.NewRequest(http.MethodPost, "/api/provider-list", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no ACAO header, got %q", got)
	}
	if rr.Code != http.StatusOK {
		t.Fatalf("expected request to still reach handler, got %d", rr.Code)
	}
}

func TestCORS_NoOriginPassesThrough(t *testing.T) {
	t.Parallel()

	app := corsApp(t, "*")
	handler := routes.WithCORS(app, okHandler())

	req := httptest.NewRequest(http.MethodGet, "/api/provider-list", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no ACAO header without Origin, got %q", got)
	}
}

func TestCORS_WildcardAllowsAnyOrigin(t *testing.T) {
	t.Parallel()

	app := corsApp(t, "*")
	handler := routes.WithCORS(app, okHandler())

	req := httptest.NewRequest(http.MethodGet, "/api/model-list", nil)
	req.Header.Set("Origin", "https://anything.example.org")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "https://anything.example.org" {
		t.Fatalf("expected echoed origin, got %q", got)
	}
}

func TestCORS_PreflightAllowedOrigin(t *testing.T) {
	t.Parallel()

	app := corsApp(t, "http://localhost:3000")
	handler := routes.WithCORS(app, okHandler())

	req := httptest.NewRequest(http.MethodOptions, "/api/auth/login", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204 preflight response, got %d", rr.Code)
	}
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("expected ACAO, got %q", got)
	}
	if got := rr.Header().Get("Access-Control-Allow-Methods"); got != "POST" {
		t.Fatalf("expected Allow-Methods POST, got %q", got)
	}
	if got := rr.Header().Get("Access-Control-Allow-Headers"); got != "authorization,content-type" {
		t.Fatalf("expected Allow-Headers echo, got %q", got)
	}
	// Security headers must still be present on the short-circuited response.
	if rr.Header().Get("X-Frame-Options") == "" {
		t.Fatal("expected security headers on preflight response")
	}
}

func TestCORS_PreflightDisallowedOrigin(t *testing.T) {
	t.Parallel()

	app := corsApp(t, "https://app.example.com")
	handler := routes.WithCORS(app, okHandler())

	req := httptest.NewRequest(http.MethodOptions, "/api/auth/login", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no ACAO for disallowed preflight, got %q", got)
	}
}

func TestCORS_NonAPIPathUnaffected(t *testing.T) {
	t.Parallel()

	app := corsApp(t, "*")
	handler := routes.WithCORS(app, okHandler())

	req := httptest.NewRequest(http.MethodGet, "/user", nil)
	req.Header.Set("Origin", "https://app.example.com")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no ACAO on non-API path, got %q", got)
	}
}

func TestCORS_EmptyConfigMeansSameOriginOnly(t *testing.T) {
	t.Parallel()

	app := corsApp(t)
	handler := routes.WithCORS(app, okHandler())

	req := httptest.NewRequest(http.MethodPost, "/api/provider-list", nil)
	req.Header.Set("Origin", "https://app.example.com")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no ACAO with empty config, got %q", got)
	}
}
