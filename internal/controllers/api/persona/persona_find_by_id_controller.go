package persona

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
)

// PersonaFindByIDController finds one persona by ID.
type PersonaFindByIDController struct {
	app app.AppInterface
}

// NewPersonaFindByIDController constructs the controller.
func NewPersonaFindByIDController(app app.AppInterface) *PersonaFindByIDController {
	return &PersonaFindByIDController{app: app}
}

type personaFindByIDRequestPayload struct {
	ID string `json:"id"`
}

// Handler handles POST /api/persona-find-by-id.
func (c *PersonaFindByIDController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	user := authenticatedPersonaUser(r)
	if user == nil {
		return api.Error("user is required").ToString()
	}

	payload := personaFindByIDRequestPayload{}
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

	return api.SuccessWithData("success", map[string]any{
		"agent": personaToMap(a, user),
	}).ToString()
}
