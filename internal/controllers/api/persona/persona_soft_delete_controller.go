package persona

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
)

// PersonaSoftDeleteController soft-deletes a persona.
type PersonaSoftDeleteController struct {
	app app.AppInterface
}

// NewPersonaSoftDeleteController constructs the controller.
func NewPersonaSoftDeleteController(app app.AppInterface) *PersonaSoftDeleteController {
	return &PersonaSoftDeleteController{app: app}
}

type personaSoftDeleteRequestPayload struct {
	ID string `json:"id"`
}

// Handler handles POST /api/persona-soft-delete.
func (c *PersonaSoftDeleteController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	user := authenticatedPersonaUser(r)
	if user == nil {
		return api.Error("user is required").ToString()
	}

	payload := personaSoftDeleteRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}
	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("id is required").ToString()
	}

	a, err := c.app.GetAgentStore().PersonaFindByID(r.Context(), id)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to find agent").ToString()
	}
	if a == nil || !canUsePersona(a, user) {
		return api.Error("agent not found").ToString()
	}
	if !canMutatePersona(a, user) {
		return api.Unauthorized("admin is required").ToString()
	}

	if err := c.app.GetAgentStore().PersonaSoftDeleteByID(r.Context(), id); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to delete agent").ToString()
	}

	return api.Success("success").ToString()
}
