package persona

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
)

// PersonaUpdateController updates a catalog persona.
type PersonaUpdateController struct {
	app app.AppInterface
}

// NewPersonaUpdateController constructs the controller.
func NewPersonaUpdateController(app app.AppInterface) *PersonaUpdateController {
	return &PersonaUpdateController{app: app}
}

type personaUpdateRequestPayload struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Status         string   `json:"status"`
	Description    string   `json:"description"`
	PromptID       string   `json:"prompt_id"`
	OpeningMessage string   `json:"opening_message"`
	ModelID        string   `json:"model_id"`
	McpServerIDs   []string `json:"mcp_server_ids"`
}

// Handler handles POST /api/persona-update.
func (c *PersonaUpdateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	user := authenticatedPersonaUser(r)
	if user == nil {
		return api.Error("user is required").ToString()
	}

	payload := personaUpdateRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}

	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("id is required").ToString()
	}

	store := c.app.GetAgentStore()
	a, err := store.PersonaFindByID(r.Context(), id)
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

	if v := strings.TrimSpace(payload.Name); v != "" {
		a.SetName(v)
	}
	if v := strings.TrimSpace(payload.Description); v != "" {
		a.SetDescription(v)
	}
	if v := strings.TrimSpace(payload.PromptID); v != "" {
		if err := validatePromptReference(r.Context(), store, v, user); err != nil {
			if errors.Is(err, errPromptReferenceNotFound) {
				return api.Error("prompt not found").ToString()
			}
			c.app.GetLogger().Error(err.Error())
			return api.Error("failed to validate prompt").ToString()
		}
		a.SetPromptID(v)
	}
	a.SetOpeningMessage(strings.TrimSpace(payload.OpeningMessage))
	a.SetMcpServerIDs(payload.McpServerIDs)
	if v := strings.TrimSpace(payload.ModelID); v != "" {
		if err := validateModelReference(r.Context(), store, v); err != nil {
			if errors.Is(err, errModelReferenceNotFound) {
				return api.Error("model not found").ToString()
			}
			c.app.GetLogger().Error(err.Error())
			return api.Error("failed to validate model").ToString()
		}
		a.SetModelID(v)
	}
	if v := strings.TrimSpace(payload.Status); v != "" {
		a.SetStatus(v)
	} else if strings.TrimSpace(a.GetStatus()) == "" {
		a.SetStatus(agentstore.STATUS_DRAFT)
	}

	if err := store.PersonaUpdate(r.Context(), a); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to update agent").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"agent": personaToMap(a, user),
	}).ToString()
}
