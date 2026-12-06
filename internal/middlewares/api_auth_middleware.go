package middlewares

import (
	"context"
	"net/http"
	"time"

	"project/internal/app"
	"project/internal/config"
	"project/internal/controllers/auth/shared"

	"github.com/dracory/api"
	"github.com/dracory/auth/types"
	"github.com/dracory/rtr"
	"github.com/dracory/sessionstore"
	"github.com/dracory/userstore"
)

type apiAuthCacheItem struct {
	session sessionstore.SessionInterface
	user    userstore.UserInterface
}

// APIAuthMiddlewareOptions configures API authentication enforcement.
type APIAuthMiddlewareOptions struct {
	// AllowIncompleteRegistration exempts a route from the registration
	// hard gate. It is intended only for the registration-completion endpoint.
	AllowIncompleteRegistration bool
}

func NewAPIAuthMiddleware(app app.AppInterface) rtr.MiddlewareInterface {
	return NewAPIAuthMiddlewareWithOptions(app, APIAuthMiddlewareOptions{})
}

// NewAPIAuthMiddlewareWithOptions constructs the API Bearer-token middleware.
// In addition to token validity it enforces active users and completed
// registration on both fresh store loads and positive-cache hits.
func NewAPIAuthMiddlewareWithOptions(app app.AppInterface, options APIAuthMiddlewareOptions) rtr.MiddlewareInterface {
	memoryCache := app.GetMemoryCache()

	return rtr.NewMiddleware().
		SetName("API Auth Middleware").
		SetHandler(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// 1. Get token from Authorization header. v1 clients send the
				// raw session key, while standard HTTP clients commonly use
				// the optional Bearer scheme; both resolve to the same token.
				token := shared.NormalizeAPIAuthorizationToken(r.Header.Get("Authorization"))
				if token == "" {
					if _, err := w.Write([]byte(api.Error("Authorization token required").ToString())); err != nil {
						http.Error(w, err.Error(), http.StatusInternalServerError)
						return
					}
					return
				}

				// Disabled stores are a hard authentication failure, not a cache
				// hit: runtime store removal must never leave cached credentials
				// accepted for the remainder of the positive-cache TTL.
				if app.IsDisabledSessionStore() {
					_, _ = w.Write([]byte(api.Error("session store is required").ToString()))
					return
				}
				if app.IsDisabledUserStore() {
					_, _ = w.Write([]byte(api.Error("user store is required").ToString()))
					return
				}

				cacheKey := shared.APIAuthCacheKey(token)
				if memoryCache != nil {
					if item := memoryCache.Get(cacheKey); item != nil {
						if cacheData, ok := item.Value().(apiAuthCacheItem); ok {
							if !cacheData.session.IsExpired() {
								// User state is mutable authorization input. Re-load it even on
								// a positive session-cache hit so deactivation or registration
								// regression cannot survive for the cache TTL. The cache still
								// avoids the session lookup; it must never freeze user policy.
								user, err := app.GetUserStore().UserFindByID(r.Context(), cacheData.session.GetUserID())
								if err != nil {
									_, _ = w.Write([]byte(api.Error("Failed to load user").ToString()))
									return
								}
								if !apiAuthUserAllowed(w, user, options) {
									return
								}
								ctx := context.WithValue(r.Context(), config.APIAuthenticatedSessionContextKey{}, cacheData.session)
								ctx = context.WithValue(ctx, config.APIAuthenticatedUserContextKey{}, user)
								next.ServeHTTP(w, r.WithContext(ctx))
								return
							}
						}
					}
				}

				// 2. Validate session token
				session, err := app.GetSessionStore().SessionFindByKey(context.Background(), token)
				if err != nil {
					if _, writeErr := w.Write([]byte(api.Error("Failed to validate token").ToString())); writeErr != nil {
						return
					}
					return
				}

				// Remember sessions are only exchangeable by RememberMeMiddleware;
				// accepting them here would turn them into 30-day API tokens.
				if session == nil || session.IsExpired() || session.GetValue() == shared.RememberSessionValue {
					if _, err := w.Write([]byte(api.Error("Invalid or expired token").ToString())); err != nil {
						return
					}
					return
				}

				// 3. Load user and add session + user to request context
				userID := session.GetUserID()
				if userID == "" {
					if _, err := w.Write([]byte(api.Error("Session missing user").ToString())); err != nil {
						return
					}
					return
				}

				user, err := app.GetUserStore().UserFindByID(r.Context(), userID)
				if err != nil {
					if _, writeErr := w.Write([]byte(api.Error("Failed to load user").ToString())); writeErr != nil {
						return
					}
					return
				}

				if user == nil {
					if _, err := w.Write([]byte(api.Error("User not found").ToString())); err != nil {
						return
					}
					return
				}

				if !apiAuthUserAllowed(w, user, options) {
					return
				}

				// Cache the data for 1 minute when the application cache is available.
				if memoryCache != nil {
					cacheData := apiAuthCacheItem{session: session, user: user}
					memoryCache.Set(cacheKey, cacheData, 1*time.Minute)
				}

				ctx := context.WithValue(r.Context(), config.APIAuthenticatedSessionContextKey{}, session)
				ctx = context.WithValue(ctx, config.APIAuthenticatedUserContextKey{}, user)
				next.ServeHTTP(w, r.WithContext(ctx))
			})
		})
}

// apiAuthUserAllowed applies user-state policy shared by the fresh-load and
// positive-cache paths. Registration completion is enforced by default so a
// token issued to an incomplete user cannot reach protected data APIs.
func apiAuthUserAllowed(w http.ResponseWriter, user userstore.UserInterface, options APIAuthMiddlewareOptions) bool {
	if user == nil {
		_, _ = w.Write([]byte(api.Error("User not found").ToString()))
		return false
	}
	if user.GetStatus() != userstore.USER_STATUS_ACTIVE {
		_, _ = w.Write([]byte(api.Error(types.MsgUserInactive).ToString()))
		return false
	}
	if !options.AllowIncompleteRegistration && !user.IsRegistrationCompleted() {
		_, _ = w.Write([]byte(api.ErrorWithData("registration incomplete", map[string]any{
			"code":               "registration_incomplete",
			"needs_registration": true,
		}).ToString()))
		return false
	}
	return true
}
