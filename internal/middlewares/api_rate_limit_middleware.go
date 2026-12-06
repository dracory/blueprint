package middlewares

import (
	"net/http"

	authmiddlewares "github.com/dracory/auth/middlewares"
	"github.com/dracory/auth/utils"
	"github.com/dracory/rtr"
)

// NewAPIEndpointRateLimitMiddleware adapts the exported dracory/auth rate
// limiter middleware to the router middleware interface. The endpoint string
// is the stable per-IP bucket name.
func NewAPIEndpointRateLimitMiddleware(limiter *utils.InMemoryRateLimiter, endpoint string) rtr.MiddlewareInterface {
	return rtr.NewMiddleware().
		SetName("API Endpoint Rate Limit Middleware").
		SetHandler(func(next http.Handler) http.Handler {
			return authmiddlewares.RateLimitMiddleware(next, limiter, endpoint)
		})
}
