package routes

import (
	"net/http"
	"time"

	"github.com/dracory/rtr"
	rtrMiddleware "github.com/dracory/rtr/middlewares"

	"project/internal/app"
	"project/internal/middlewares"
	"project/internal/middlewares/httpsredirect"
)

// Rate limit constants
const (
	defaultVisitsPerSec  = 20    // Default rate limit per second
	defaultVisitsPerMin  = 120   // Default rate limit
	defaultVisitsPerHour = 12000 // Default rate limit per hour

	devVisitsPerSec  = 1000   // Development rate limit per second
	devVisitsPerMin  = 10000  // Development rate limit per minute
	devVisitsPerHour = 100000 // Development rate limit per hour
)

// getRateLimits returns appropriate rate limits based on environment
func getRateLimits(app app.AppInterface) (perSec, perMin, perHour int) {
	if app.GetConfig() != nil {
		isDevelopment := app.GetConfig().IsEnvDevelopment()
		isLocal := app.GetConfig().IsEnvLocal()

		if isDevelopment || isLocal {
			return devVisitsPerSec, devVisitsPerMin, devVisitsPerHour
		}
	}
	return defaultVisitsPerSec, defaultVisitsPerMin, defaultVisitsPerHour
}

// globalMiddlewares returns a list of middlewares to be applied to all routes
func globalMiddlewares(app app.AppInterface) []rtr.MiddlewareInterface {
	// Get rate limits based on environment
	perSec, perMin, perHour := getRateLimits(app)

	globalMiddlewares := []rtr.MiddlewareInterface{
		// Maintenance mode check first — blocks all processing if active
		middlewares.NewMaintenanceMiddleware(app),
		// Exclude generic patterns that could match legit routes like /user/news
		rtrMiddleware.JailBotsMiddleware(rtrMiddleware.JailBotsConfig{
			Exclude: []string{"/new"},
			ExcludePaths: []string{
				"/blog*",
				"/th*",
				"/liveflux*",
				"/admin/cms*",
				"/admin/*cms*",
				"/assets*",
				"*/assets/*",
				"/files/*",
			},
		}),
		rtrMiddleware.CompressMiddleware(5, "text/html", "text/css"),
		rtrMiddleware.GetHead(),
		rtrMiddleware.CleanPathMiddleware(),
		rtrMiddleware.RedirectSlashesMiddleware(),
		// router.NewNakedDomainToWwwMiddleware([]string{"localhost", "127.0.0.1", "http://sinevia.local"}),
		rtrMiddleware.TimeoutMiddleware(30 * time.Second),     // 30s timeout
		rtrMiddleware.RateLimitByIPMiddleware(perSec, 1),      // per second
		rtrMiddleware.RateLimitByIPMiddleware(perMin, 1*60),   // per minute
		rtrMiddleware.RateLimitByIPMiddleware(perHour, 60*60), // per hour
	}

	// Conditionally add logger and recovery when not running tests
	if app.GetConfig() != nil {
		isNotTesting := !app.GetConfig().IsEnvTesting()

		if isNotTesting {
			globalMiddlewares = append(globalMiddlewares,
				middlewares.RedactingLoggerMiddleware(),
				rtrMiddleware.RecoveryMiddleware(),
			)
		}
	}

	// Add HTTPS redirect middleware only in production (not in development, local, or testing)
	if app.GetConfig() != nil {
		isNotTesting := !app.GetConfig().IsEnvTesting()
		isNotDevelopment := !app.GetConfig().IsEnvDevelopment()
		isNotLocal := !app.GetConfig().IsEnvLocal()

		if isNotTesting && isNotDevelopment && isNotLocal {
			globalMiddlewares = append(globalMiddlewares,
				httpsredirect.NewHTTPSRedirectMiddlewareWithConfig(httpsredirect.Config{
					SkipFunc: func(r *http.Request) bool {
						return r.URL.Path == "/api/internal/webhook"
					},
				}),
			)
		}
	}

	globalMiddlewares = append(globalMiddlewares,
		middlewares.LogRequestMiddleware(app),
		middlewares.NewSecurityHeadersMiddleware(app),
		// Must run before AuthMiddleware: exchanges a valid remember cookie
		// for a fresh auth session so AuthMiddleware sees it on this request.
		middlewares.RememberMeMiddleware(app),
		middlewares.AuthMiddleware(app),
		middlewares.NewStatsMiddleware(app),
	)

	return globalMiddlewares
}
