package middlewares

import (
	"context"
	"net/http"
	"time"

	"project/internal/app"
	"project/internal/config"
	"project/internal/controllers/auth/shared"

	"github.com/dracory/api"
	"github.com/dracory/rtr"
	"github.com/dracory/sessionstore"
	"github.com/dracory/userstore"
)

type apiAuthCacheItem struct {
	session sessionstore.SessionInterface
	user    userstore.UserInterface
}

func NewAPIAuthMiddleware(app app.AppInterface) rtr.MiddlewareInterface {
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
								ctx := context.WithValue(r.Context(), config.APIAuthenticatedSessionContextKey{}, cacheData.session)
								ctx = context.WithValue(ctx, config.APIAuthenticatedUserContextKey{}, cacheData.user)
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
