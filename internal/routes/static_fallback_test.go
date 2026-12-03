package routes_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/routes"
	"project/internal/testutils"
)

// notFoundHandler mimics the dynamic router's catch-all 404 behavior.
var notFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("dynamic 404"))
})

func TestStaticFallback_ServesHomeIndexAtRoot(t *testing.T) {
	t.Parallel()

	handler := routes.WithStaticFallback(notFoundHandler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	if contentType := rr.Header().Get("Content-Type"); !strings.Contains(contentType, "text/html") {
		t.Fatalf("expected html content type, got %q", contentType)
	}

	if !strings.Contains(rr.Body.String(), "/website/home") {
		t.Fatalf("expected root index redirect page, got %q", rr.Body.String())
	}
}

func TestStaticFallback_ExtensionlessPathsResolveToIndexHtml(t *testing.T) {
	t.Parallel()

	handler := routes.WithStaticFallback(notFoundHandler)

	paths := []string{
		"/website/home",
		"/website/home/",
		"/dashboard/home",
		"/dashboard/chat",
		"/dashboard/chats",
		"/dashboard/mcps",
		"/dashboard/models",
		"/dashboard/personas",
		"/dashboard/prompts",
		"/dashboard/providers",
		"/auth/authknight/login",
		"/auth/authknight/logout",
		"/auth/authknight/login/",
		"/auth/authknight/auth/",
	}

	for _, path := range paths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("path %q: expected status %d, got %d", path, http.StatusOK, rr.Code)
			continue
		}

		if !strings.Contains(rr.Header().Get("Content-Type"), "text/html") {
			t.Errorf("path %q: expected html content type, got %q", path, rr.Header().Get("Content-Type"))
		}

		if !strings.Contains(rr.Body.String(), "<!doctype html>") && !strings.Contains(rr.Body.String(), "<!DOCTYPE html>") {
			t.Errorf("path %q: expected html document, got %.120q", path, rr.Body.String())
		}
	}
}

func TestStaticFallback_ServesSharedAssetsWithContentTypes(t *testing.T) {
	t.Parallel()

	handler := routes.WithStaticFallback(notFoundHandler)

	cases := []struct {
		path        string
		contentType string
	}{
		{"/shared/theme.js", "application/javascript"},
		{"/shared/styles/theme.css", "text/css"},
		{"/shared/favicon.svg", "image/svg+xml"},
		{"/dashboard/shared/api.js", "application/javascript"},
		{"/auth/shared/auth.js", "application/javascript"},
		{"/dashboard/shared/styles/theme.css", "text/css"},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("path %q: expected status %d, got %d", tc.path, http.StatusOK, rr.Code)
			continue
		}

		if got := rr.Header().Get("Content-Type"); !strings.HasPrefix(got, tc.contentType) {
			t.Errorf("path %q: expected content type %q, got %q", tc.path, tc.contentType, got)
		}
	}
}

func TestStaticFallback_PathTraversalIsImpossible(t *testing.T) {
	t.Parallel()

	handler := routes.WithStaticFallback(notFoundHandler)

	paths := []string{
		"/../main.go",
		"/..%2f..%2fmain.go",
		"/shared/../../../etc/passwd",
		"/dashboard/../../go.mod",
	}

	for _, path := range paths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if strings.Contains(rr.Body.String(), "module project") ||
			strings.Contains(rr.Body.String(), "root:x:") ||
			strings.Contains(rr.Body.String(), "package main") {
			t.Errorf("path %q: served a file outside public/: %.120q", path, rr.Body.String())
		}
	}
}

func TestStaticFallback_MissingPathFallsBackToDynamic404(t *testing.T) {
	t.Parallel()

	handler := routes.WithStaticFallback(notFoundHandler)

	req := httptest.NewRequest(http.MethodGet, "/does-not-exist-anywhere", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "dynamic 404") {
		t.Fatalf("expected original dynamic 404 body, got %q", rr.Body.String())
	}
}

func TestStaticFallback_DynamicNon404NeverShadowed(t *testing.T) {
	t.Parallel()

	dynamic := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"dynamic"}`))
	})

	handler := routes.WithStaticFallback(dynamic)

	// Even though a static file exists at /website/home, a dynamic 200 must win.
	req := httptest.NewRequest(http.MethodGet, "/website/home", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if !strings.Contains(rr.Body.String(), `"status":"dynamic"`) {
		t.Fatalf("expected dynamic response to win, got %q", rr.Body.String())
	}
}

func TestStaticFallback_Dynamic404HeadersPreservedWhenNoStaticFile(t *testing.T) {
	t.Parallel()

	dynamic := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Test-Header", "preserved")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("missing"))
	})

	handler := routes.WithStaticFallback(dynamic)

	req := httptest.NewRequest(http.MethodGet, "/no-static-here", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rr.Code)
	}

	if got := rr.Header().Get("X-Test-Header"); got != "preserved" {
		t.Fatalf("expected dynamic header preserved, got %q", got)
	}
}

func TestStaticFallback_StreamingResponsesPassThrough(t *testing.T) {
	t.Parallel()

	dynamic := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("event: ready\ndata: {}\n\n"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	})

	handler := routes.WithStaticFallback(dynamic)

	req := httptest.NewRequest(http.MethodGet, "/stream", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "event: ready") {
		t.Fatalf("expected streamed body, got %q", rr.Body.String())
	}

	if !rr.Flushed {
		t.Fatalf("expected response to be flushed")
	}
}

func TestStaticFallback_LargeResponsesPassThrough(t *testing.T) {
	t.Parallel()

	largeBody := strings.Repeat("x", 64*1024)
	dynamic := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(largeBody))
	})

	handler := routes.WithStaticFallback(dynamic)

	req := httptest.NewRequest(http.MethodGet, "/large", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	if rr.Body.Len() != len(largeBody) {
		t.Fatalf("expected %d bytes, got %d", len(largeBody), rr.Body.Len())
	}
}

func TestStaticFallback_PostRequestsBypassFallback(t *testing.T) {
	t.Parallel()

	handler := routes.WithStaticFallback(notFoundHandler)

	req := httptest.NewRequest(http.MethodPost, "/website/home", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected POST to bypass static fallback with status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestStaticFallback_NilNextUsesNotFound(t *testing.T) {
	t.Parallel()

	handler := routes.WithStaticFallback(nil)

	req := httptest.NewRequest(http.MethodGet, "/website/home", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestStaticFallback_DynamicApiRoutesNotShadowedWithRealRouter(t *testing.T) {
	t.Parallel()

	app := testutils.Setup(
		testutils.WithCacheStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	handler := routes.WithStaticFallback(routes.Router(app))

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"once":"invalid"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if !strings.Contains(rr.Body.String(), `"status":"error"`) {
		t.Fatalf("expected API login JSON error through fallback, got status %d body %q", rr.Code, rr.Body.String())
	}
}

func TestStaticFallback_StaticPagesServedWithRealRouter(t *testing.T) {
	t.Parallel()

	app := testutils.Setup(
		testutils.WithCacheStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	handler := routes.WithStaticFallback(routes.Router(app))

	paths := []string{
		"/website/home",
		"/dashboard/home",
		"/dashboard/personas",
		"/shared/theme.js",
	}

	for _, path := range paths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("path %q: expected status %d through real router, got %d (%.120q)", path, http.StatusOK, rr.Code, rr.Body.String())
		}
	}
}

func TestStaticFallback_DynamicHomeNotShadowedWithRealRouter(t *testing.T) {
	t.Parallel()

	app := testutils.Setup(
		testutils.WithCacheStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	handler := routes.WithStaticFallback(routes.Router(app))

	req := httptest.NewRequest(http.MethodGet, "/swagger/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	// The swagger route is dynamic; it must not be replaced by static content
	// regardless of the exact status it returns.
	if strings.Contains(rr.Body.String(), "/website/home") {
		t.Fatalf("expected dynamic swagger response, got static redirect page")
	}
}

func TestStaticFallback_StaticResponsesCarrySecurityHeaders(t *testing.T) {
	t.Parallel()

	app := testutils.Setup(
		testutils.WithCacheStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	handler := routes.WithStaticFallback(routes.Router(app))

	requiredHeaders := []string{
		"Content-Security-Policy",
		"X-Frame-Options",
		"X-Content-Type-Options",
		"Referrer-Policy",
		"Permissions-Policy",
	}

	paths := []string{
		"/website/home",
		"/dashboard/home",
		"/shared/theme.js",
	}

	for _, path := range paths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("path %q: expected status %d, got %d", path, http.StatusOK, rr.Code)
			continue
		}

		for _, header := range requiredHeaders {
			if rr.Header().Get(header) == "" {
				t.Errorf("path %q: expected security header %q on static response, missing", path, header)
			}
		}
	}
}

func TestStaticFallback_DynamicContentTypeNotLeakedIntoStaticResponse(t *testing.T) {
	t.Parallel()

	dynamic := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Test-Security", "present")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("not found"))
	})

	handler := routes.WithStaticFallback(dynamic)

	req := httptest.NewRequest(http.MethodGet, "/shared/theme.js", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	if got := rr.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/javascript") {
		t.Fatalf("expected static javascript content type, got dynamic-leaked %q", got)
	}

	if got := rr.Header().Get("X-Test-Security"); got != "present" {
		t.Fatalf("expected dynamic security headers preserved, got %q", got)
	}
}

func TestStaticFallback_GoSourceFilesNotServed(t *testing.T) {
	t.Parallel()

	handler := routes.WithStaticFallback(notFoundHandler)

	paths := []string{
		"/embed.go",
		"/embed_test.go",
		"/../embed.go",
	}

	for _, path := range paths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if strings.Contains(rr.Body.String(), "package public") {
			t.Errorf("path %q: go source file served through static fallback", path)
		}
	}
}

func TestStaticFallback_GoSourceFilesNotServedWithRealRouter(t *testing.T) {
	t.Parallel()

	app := testutils.Setup(
		testutils.WithCacheStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	handler := routes.WithStaticFallback(routes.Router(app))

	for _, path := range []string{"/embed.go", "/embed_test.go"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code == http.StatusOK || strings.Contains(rr.Body.String(), "package public") {
			t.Errorf("path %q: go source file accessible through real router, status %d", path, rr.Code)
		}
	}
}
