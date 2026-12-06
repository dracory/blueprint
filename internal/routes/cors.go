package routes

import (
	"net/http"
	"strings"

	"project/internal/app"
	"project/internal/middlewares"
)

// WithCORS wraps the application handler so the JSON API under /api/* can be
// called cross-origin by a separately hosted static frontend
// (decision 2026_12_05_static_frontend_api_decoupling).
//
// Business Logic:
//  1. Only /api/* paths are affected; every other path passes through
//     untouched, so same-origin page serving is unchanged.
//  2. Requests without an Origin header pass through unchanged — browsers do
//     not send Origin on same-origin GETs, and non-browser clients are
//     unaffected.
//  3. When the Origin is in the configured CORS_ALLOWED_ORIGINS list (or the
//     list contains "*"), responses echo that origin in
//     Access-Control-Allow-Origin. The origin is always echoed rather than
//     "*" so the API stays compatible with credentialed requests later.
//     Access-Control-Allow-Credentials is intentionally not set: the product
//     API authenticates with Bearer tokens, not cookies.
//  4. OPTIONS preflight requests to /api/* from an allowed origin are answered
//     directly with 204 and the allow headers, because the rtr router only
//     matches method-specific routes and would otherwise 404 the preflight.
//     The preflight response still carries the standard security headers.
//  5. Disallowed origins get no CORS headers; the request still reaches the
//     API normally, the browser simply refuses to expose the response.
//
// This wrapper must be the outermost handler (outside WithStaticFallback) so
// preflights short-circuit before rate limiting, auth, and routing.
//
// Parameters:
//   - app: application instance used to read CORS_ALLOWED_ORIGINS config
//   - next: the wrapped handler (typically WithStaticFallback(Router(app)))
//
// Returns:
//   - http.Handler: handler with cross-origin API support
func WithCORS(app app.AppInterface, next http.Handler) http.Handler {
	if next == nil {
		next = http.NotFoundHandler()
	}

	securityHeaders := middlewares.NewSecurityHeadersMiddleware(app)
	preflightHandler := securityHeaders.Execute(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isAPIPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		origin := strings.TrimSpace(r.Header.Get("Origin"))
		if origin == "" || !corsOriginAllowed(app, origin) {
			next.ServeHTTP(w, r)
			return
		}

		header := w.Header()
		header.Set("Access-Control-Allow-Origin", origin)
		header.Add("Vary", "Origin")

		if r.Method == http.MethodOptions {
			if v := r.Header.Get("Access-Control-Request-Method"); v != "" {
				header.Set("Access-Control-Allow-Methods", v)
			} else {
				header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			}
			if v := r.Header.Get("Access-Control-Request-Headers"); v != "" {
				header.Set("Access-Control-Allow-Headers", v)
			} else {
				header.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			}
			header.Set("Access-Control-Max-Age", "7200")
			preflightHandler.ServeHTTP(w, r)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// isAPIPath reports whether path belongs to the JSON API surface.
func isAPIPath(path string) bool {
	return path == "/api" || strings.HasPrefix(path, "/api/")
}

// corsOriginAllowed reports whether origin is permitted by the configured
// CORS_ALLOWED_ORIGINS list. An empty list allows no cross-origin requests.
func corsOriginAllowed(app app.AppInterface, origin string) bool {
	if app == nil || app.GetConfig() == nil {
		return false
	}
	for _, allowed := range app.GetConfig().GetCORSAllowedOrigins() {
		allowed = strings.TrimSpace(allowed)
		if allowed == "*" || strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}
