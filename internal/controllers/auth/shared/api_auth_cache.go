package shared

// apiAuthCacheKeyPrefix namespaces the short-lived session/user cache entries
// used by the API authentication middleware.
const apiAuthCacheKeyPrefix = "api-auth:"

// APIAuthCacheKey returns the memory-cache key for an API session token. The
// middleware writes this key and API logout removes it so an explicitly
// logged-out token cannot survive for the remainder of the cache TTL.
func APIAuthCacheKey(token string) string {
	return apiAuthCacheKeyPrefix + token
}
