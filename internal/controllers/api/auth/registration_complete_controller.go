package auth

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"
	"project/internal/authadapters"
	"project/internal/controllers/api/authz"
	"project/internal/controllers/auth/shared"

	"github.com/dracory/api"
	"github.com/dracory/auth/types"
)

// RegistrationCompleteController completes the package/userstore registration
// contract for the Bearer-authenticated user: non-empty first and last name.
type RegistrationCompleteController struct {
	application app.AppInterface
}

// NewRegistrationCompleteController constructs the registration completion controller.
func NewRegistrationCompleteController(application app.AppInterface) *RegistrationCompleteController {
	return &RegistrationCompleteController{application: application}
}

type registrationCompletePayload struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Handler persists first/last names and invalidates the presenting token's
// positive auth cache entry so the same token passes the protected-API gate
// immediately after completion.
func (c *RegistrationCompleteController) Handler(w http.ResponseWriter, r *http.Request) string {
	payload := registrationCompletePayloadFromRequest(r)
	firstName := strings.TrimSpace(payload.FirstName)
	lastName := strings.TrimSpace(payload.LastName)
	if firstName == "" {
		return api.Error(types.MsgFirstNameRequired).ToString()
	}
	if lastName == "" {
		return api.Error(types.MsgLastNameRequired).ToString()
	}

	user := authz.User(r)
	if user == nil {
		return api.Error("user is required").ToString()
	}

	if err := authadapters.UpdateUserNames(c.application, r.Context(), user, firstName, lastName); err != nil {
		return api.Error("failed to complete registration").ToString()
	}

	if cache := c.application.GetMemoryCache(); cache != nil {
		if token := shared.NormalizeAPIAuthorizationToken(r.Header.Get("Authorization")); token != "" {
			cache.Delete(shared.APIAuthCacheKey(token))
		}
	}

	return api.SuccessWithData("success", map[string]any{
		"needs_registration": false,
	}).ToString()
}

func registrationCompletePayloadFromRequest(r *http.Request) registrationCompletePayload {
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		var payload registrationCompletePayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err == nil {
			return payload
		}
	}

	if err := r.ParseForm(); err == nil {
		return registrationCompletePayload{
			FirstName: r.FormValue("first_name"),
			LastName:  r.FormValue("last_name"),
		}
	}
	return registrationCompletePayload{}
}
