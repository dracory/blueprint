package auth

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"project/internal/app"
	"project/internal/authadapters"
	"project/internal/services/apiauth"

	"github.com/dracory/api"
	"github.com/dracory/auth/types"
	"github.com/dracory/req"
)

// LoginController handles the public API login endpoint.
type LoginController struct {
	application  app.AppInterface
	loginService *apiauth.LoginService
}

// NewLoginController constructs an API login controller using the production
// AuthKnight verifier and the shared application post-authentication policy.
func NewLoginController(application app.AppInterface) *LoginController {
	return &LoginController{
		application:  application,
		loginService: apiauth.NewLoginService(application, nil),
	}
}

// NewLoginControllerWithService constructs an API login controller with an
// explicit service. It is primarily useful for isolated tests.
func NewLoginControllerWithService(application app.AppInterface, loginService *apiauth.LoginService) *LoginController {
	return &LoginController{application: application, loginService: loginService}
}

type loginRequestPayload struct {
	Once string `json:"once"`
}

// Handler logs in with an AuthKnight once token and returns the v1-compatible
// token/email response shape.
func (c *LoginController) Handler(w http.ResponseWriter, r *http.Request) string {
	once := c.onceFromRequest(r)

	result, err := c.loginService.Login(r.Context(), once, types.UserAuthOptions{
		UserIp:    req.GetIP(r),
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		publicMessage := loginErrorMessage(err)
		if c.application != nil && c.application.GetLogger() != nil {
			// Log only the stable public category. Underlying provider/store
			// errors may contain request details and must never become a
			// credential-disclosure side channel.
			c.application.GetLogger().Error("api auth login failed", slog.String("error", publicMessage))
		}
		return api.Error(publicMessage).ToString()
	}

	if c.application != nil && c.application.GetLogger() != nil {
		c.application.GetLogger().InfoContext(
			r.Context(),
			"api user logged in successfully",
			slog.String("user_id", result.UserID),
		)
	}

	return api.SuccessWithData("success", map[string]any{
		"token":              result.Token,
		"email":              result.Email,
		"needs_registration": result.NeedsRegistration,
		"is_admin":           result.IsAdmin,
	}).ToString()
}

func (c *LoginController) onceFromRequest(r *http.Request) string {
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		var payload loginRequestPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err == nil {
			if strings.TrimSpace(payload.Once) != "" {
				return strings.TrimSpace(payload.Once)
			}
		}
	}

	if err := r.ParseForm(); err == nil {
		return strings.TrimSpace(r.FormValue("once"))
	}

	return ""
}

func loginErrorMessage(err error) string {
	var emailNotAllowed *authadapters.EmailNotAllowedError
	if errors.As(err, &emailNotAllowed) {
		return emailNotAllowed.Error()
	}

	switch {
	case errors.Is(err, authadapters.ErrUserStoreRequired):
		return "user store is required"
	case errors.Is(err, authadapters.ErrSessionStoreRequired):
		return "session store is required"
	case errors.Is(err, apiauth.ErrOnceRequired):
		return "once is required"
	case errors.Is(err, apiauth.ErrOnceInvalid):
		return "once is invalid"
	case errors.Is(err, authadapters.ErrUserFindOrCreateFailed):
		return "failed to create user"
	case errors.Is(err, authadapters.ErrSessionCreateFailed):
		return "failed to create session"
	case errors.Is(err, authadapters.ErrUserInactive):
		return authadapters.ErrUserInactive.Error()
	default:
		return "failed to process request"
	}
}
