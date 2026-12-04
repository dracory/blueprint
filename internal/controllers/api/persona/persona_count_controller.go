package persona

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
)

// PersonaCountController counts personas with the v1 filter contract.
type PersonaCountController struct {
	app app.AppInterface
}

// NewPersonaCountController constructs the controller.
func NewPersonaCountController(app app.AppInterface) *PersonaCountController {
	return &PersonaCountController{app: app}
}

type personaCountRequestPayload struct {
	Query              string `json:"query"`
	IncludeSoftDeleted bool   `json:"include_soft_deleted"`
	Status             string `json:"status"`
	Name               string `json:"name"`
	ID                 string `json:"id"`
	CreatedFrom        string `json:"created_from"`
	CreatedTo          string `json:"created_to"`
	UpdatedFrom        string `json:"updated_from"`
	UpdatedTo          string `json:"updated_to"`
}

// Handler handles POST /api/persona-count.
func (c *PersonaCountController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	user := authenticatedPersonaUser(r)
	if user == nil {
		return api.Error("user is required").ToString()
	}

	payload := personaCountRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}

	q := agentstore.PersonaQuery{
		Query:              strings.TrimSpace(payload.Query),
		IncludeSoftDeleted: payload.IncludeSoftDeleted,
		Status:             strings.TrimSpace(payload.Status),
		Name:               strings.TrimSpace(payload.Name),
		ID:                 strings.TrimSpace(payload.ID),
		CreatedFrom:        strings.TrimSpace(payload.CreatedFrom),
		CreatedTo:          strings.TrimSpace(payload.CreatedTo),
		UpdatedFrom:        strings.TrimSpace(payload.UpdatedFrom),
		UpdatedTo:          strings.TrimSpace(payload.UpdatedTo),
		VisibleToUserID:    personaUserID(user),
	}

	total, err := c.app.GetAgentStore().PersonaCount(r.Context(), q)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to count agents").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"total": total,
	}).ToString()
}
