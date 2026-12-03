package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"project/internal/app"
	"project/internal/authadapters"
	"project/internal/controllers/auth/shared"
	"project/internal/services/apiauth"

	"github.com/dracory/api"
)

// LogoutController handles token-oriented API logout. The route is public by
// design: it expires the presented token itself, so an already-expired or
// unknown token still receives the idempotent v1 success response.
type LogoutController struct {
	logoutService *apiauth.LogoutService
}

// NewLogoutController constructs an API logout controller.
func NewLogoutController(application app.AppInterface) *LogoutController {
	return NewLogoutControllerWithService(apiauth.NewLogoutService(application))
}

// NewLogoutControllerWithService constructs an API logout controller with an
// explicit service. It is primarily useful for isolated tests.
func NewLogoutControllerWithService(logoutService *apiauth.LogoutService) *LogoutController {
	return &LogoutController{logoutService: logoutService}
}

type logoutRequestPayload struct {
	Token string `json:"token"`
}

// Handler expires the session token supplied in the Authorization header or
// JSON body. Authorization values may be raw tokens or Bearer-prefixed tokens.
func (c *LogoutController) Handler(w http.ResponseWriter, r *http.Request) string {
	token := c.tokenFromRequest(r)
	if err := c.logoutService.Logout(r.Context(), token); err != nil {
		return api.Error(logoutErrorMessage(err)).ToString()
	}

	return api.Success("success").ToString()
}

func (c *LogoutController) tokenFromRequest(r *http.Request) string {
	token := shared.NormalizeAPIAuthorizationToken(r.Header.Get("Authorization"))
	if token != "" {
		return token
	}

	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		var payload logoutRequestPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err == nil {
			return shared.NormalizeAPIAuthorizationToken(payload.Token)
		}
	}

	return ""
}

func logoutErrorMessage(err error) string {
	switch {
	case errors.Is(err, authadapters.ErrSessionStoreRequired):
		return "session store is required"
	case errors.Is(err, apiauth.ErrAuthorizationTokenRequired):
		return "authorization token required"
	case errors.Is(err, apiauth.ErrTokenValidationFailed):
		return "failed to validate token"
	case errors.Is(err, apiauth.ErrLogoutFailed):
		return "failed to logout"
	default:
		return "failed to logout"
	}
}
