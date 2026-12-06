package auth

import (
	"time"

	"project/internal/app"
	"project/internal/middlewares"

	"github.com/dracory/auth/utils"
	"github.com/dracory/rtr"
)

// Routes registers the token authentication API. Login is public. Logout is
// also public because it validates and expires the presented token itself;
// putting it behind the API middleware would make logout of an expired token
// impossible without improving security. Registration completion requires a
// Bearer token but is deliberately exempt from the incomplete-registration
// hard gate.
func Routes(application app.AppInterface) []rtr.RouteInterface {
	// Endpoint-specific credential-facing limits complement the broad global
	// IP throttle. One limiter instance keeps cleanup centralized; per-route
	// endpoint names keep buckets independent.
	limiter := utils.NewInMemoryRateLimiter(10, 5*time.Minute, 15*time.Minute)
	limiter.SetEndpointLimit("/api/auth/logout", 30)

	loginRateLimit := []rtr.MiddlewareInterface{
		middlewares.NewAPIEndpointRateLimitMiddleware(limiter, "/api/auth/login"),
	}
	logoutRateLimit := []rtr.MiddlewareInterface{
		middlewares.NewAPIEndpointRateLimitMiddleware(limiter, "/api/auth/logout"),
	}
	completionMiddleware := []rtr.MiddlewareInterface{
		middlewares.NewAPIEndpointRateLimitMiddleware(limiter, "/api/auth/registration-complete"),
		middlewares.NewAPIAuthMiddlewareWithOptions(application, middlewares.APIAuthMiddlewareOptions{
			AllowIncompleteRegistration: true,
		}),
	}

	return []rtr.RouteInterface{
		rtr.PostJSON("/api/auth/login", NewLoginController(application).Handler).
			SetName("API > Auth > Login").
			AddBeforeMiddlewares(loginRateLimit),
		rtr.PostJSON("/api/auth/logout", NewLogoutController(application).Handler).
			SetName("API > Auth > Logout").
			AddBeforeMiddlewares(logoutRateLimit),
		rtr.PostJSON("/api/auth/registration-complete", NewRegistrationCompleteController(application).Handler).
			SetName("API > Auth > Registration Complete").
			AddBeforeMiddlewares(completionMiddleware),
	}
}
