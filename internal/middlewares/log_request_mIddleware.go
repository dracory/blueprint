package middlewares

import (
	"net/http"
	"net/url"
	"project/internal/app"
	"project/internal/links"
	"slices"
	"strings"

	"log/slog"

	"github.com/dracory/req"
	"github.com/dracory/rtr"
)

// LogRequestMiddleware logs every request to the database using the LogStore logger
// ==================================================================
// This is userful so that we can identify where all the visits
// come from and keep the application protected - i.e. bots,
// malicious spiders, DDOS, etc
// ==================================================================
// it is useful to detect spamming bots
func LogRequestMiddleware(app app.AppInterface) rtr.MiddlewareInterface {
	return rtr.NewMiddleware().
		SetName("Log Request Middleware").
		SetHandler(func(next http.Handler) http.Handler {
			return logRequestHandler(app, next)
		})
}

func logRequestHandler(app app.AppInterface, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := req.GetIP(r)

		method := r.Method

		rawPath := r.URL.Path
		if shouldSkipLogForPath(rawPath) {
			next.ServeHTTP(w, r)
			return
		}

		sanitizedQuery := redactSensitiveQuery(r.URL.RawQuery)
		sanitizedRequestURI := rawPath
		if sanitizedQuery != "" {
			sanitizedRequestURI += "?" + sanitizedQuery
		}

		app.GetLogger().Info("["+method+" request by "+ip+"] "+sanitizedRequestURI,
			slog.String("host", r.Host),
			slog.String("path", rawPath),
			slog.String("query", sanitizedQuery),
			slog.String("scheme", r.URL.Scheme),
			slog.String("ip", ip),
			slog.String("method", method),
			slog.String("proto", r.Proto),
			slog.String("user_agent", r.Header.Get("User-Agent")),
			slog.String("accept_language", r.Header.Get("Accept-Language")),
			slog.String("referer", redactSensitiveReferer(r.Header.Get("Referer"))),
		)

		next.ServeHTTP(w, r)
	})
}

// redactSensitiveQuery removes credential material from a raw URL query while
// preserving key order and non-sensitive values for diagnostics. It handles
// the credential names used by the product authentication and provider flows
// plus common token/key suffixes. Malformed segments are still preserved in
// redacted form when their key is recognizable.
func redactSensitiveQuery(rawQuery string) string {
	if rawQuery == "" {
		return ""
	}

	parts := strings.Split(rawQuery, "&")
	for i, part := range parts {
		keyPart := part
		if idx := strings.IndexByte(part, '='); idx >= 0 {
			keyPart = part[:idx]
		}

		key, err := url.QueryUnescape(keyPart)
		if err != nil {
			key = keyPart
		}
		if !isSensitiveQueryKey(key) {
			continue
		}

		parts[i] = keyPart + "=[redacted]"
	}

	return strings.Join(parts, "&")
}

// isSensitiveQueryKey reports whether a query key is credential-like. The
// suffix rules intentionally err on the side of redaction for diagnostic logs.
func isSensitiveQueryKey(key string) bool {
	normalized := strings.ToLower(strings.TrimSpace(key))
	normalized = strings.ReplaceAll(normalized, "-", "_")
	if normalized == "" {
		return false
	}

	switch normalized {
	case "once", "token", "access_token", "refresh_token", "id_token", "session",
		"session_id", "authorization", "auth", "api_key", "apikey", "password", "secret":
		return true
	}

	return strings.HasSuffix(normalized, "_token") ||
		strings.HasSuffix(normalized, "_key") ||
		strings.HasSuffix(normalized, "_secret") ||
		strings.HasSuffix(normalized, "_password")
}

// redactSensitiveReferer redacts credential-like query values in a Referer
// header without disturbing the rest of the URL. If parsing fails, only the
// raw query component is treated; a completely opaque value is returned
// unchanged because it cannot be proven to contain structured credentials.
func redactSensitiveReferer(referer string) string {
	if referer == "" {
		return ""
	}
	parsed, err := url.Parse(referer)
	if err != nil {
		return referer
	}
	if parsed.RawQuery == "" {
		return referer
	}
	parsed.RawQuery = redactSensitiveQuery(parsed.RawQuery)
	return parsed.String()
}

func shouldSkipLogForPath(rawPath string) bool {
	path := strings.TrimLeft(rawPath, "/")

	skipPrefixes := []string{
		"mcp/", // MCP endpoints
		"th/",  // thumbnails
	}

	skipSuffixes := []string{
		".css",
		".js",
		".png",
		".jpg",
		".jpeg",
		".ico",
		".svg",
		".woff",
		".woff2",
	}

	skipExact := []string{
		"health",
		links.LIVEFLUX,
		"ping",
	}

	for _, prefix := range skipPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	for _, suffix := range skipSuffixes {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}

	return slices.Contains(skipExact, path)
}
