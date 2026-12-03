package shared

import "strings"

// NormalizeAPIAuthorizationToken converts an Authorization header value or
// token field into the raw session key accepted by the v1 API. A single
// optional Bearer scheme prefix is removed and surrounding whitespace is
// ignored. HTTP authentication schemes are case-insensitive.
func NormalizeAPIAuthorizationToken(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= len("Bearer ") && strings.EqualFold(value[:len("Bearer ")], "Bearer ") {
		value = value[len("Bearer "):]
	}
	return strings.TrimSpace(value)
}
