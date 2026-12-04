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

// PersonaCreateController creates a catalog persona.
type PersonaCreateController struct {
	app app.AppInterface
}

// NewPersonaCreateController constructs the controller.
func NewPersonaCreateController(app app.AppInterface) *PersonaCreateController {
	return &PersonaCreateController{app: app}
}

type personaCreateRequestPayload struct {
	Name           string   `json:"name"`
	Status         string   `json:"status"`
	Description    string   `json:"description"`
	OpeningMessage string   `json:"opening_message"`
	ModelID        string   `json:"model_id"`
	PromptID       string   `json:"prompt_id"`
	McpServerIDs   []string `json:"mcp_server_ids"`
	IsGlobal       bool     `json:"is_global"`
}

// Handler handles POST /api/persona-create.
func (c *PersonaCreateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	user := authenticatedPersonaUser(r)
	if user == nil {
		return api.Error("user is required").ToString()
	}

	payload := personaCreateRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		return api.Error("name is required").ToString()
	}

	store := c.app.GetAgentStore()
	modelID := strings.TrimSpace(payload.ModelID)
	if err := validateModelReference(r.Context(), store, modelID); err != nil {
		if errors.Is(err, errModelReferenceNotFound) {
			return api.Error("model not found").ToString()
		}
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to validate model").ToString()
	}

	if payload.IsGlobal && !canCreateGlobalPersona(user) {
		return api.Unauthorized("admin is required").ToString()
	}

	promptID := strings.TrimSpace(payload.PromptID)
	if err := validatePromptReference(r.Context(), store, promptID, user); err != nil {
		if errors.Is(err, errPromptReferenceNotFound) {
			return api.Error("prompt not found").ToString()
		}
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to validate prompt").ToString()
	}

	a := agentstore.NewPersona()
	a.SetName(name)
	a.SetDescription(strings.TrimSpace(payload.Description))
	a.SetOpeningMessage(strings.TrimSpace(payload.OpeningMessage))
	a.SetModelID(modelID)
	a.SetPromptID(promptID)
	a.SetMcpServerIDs(payload.McpServerIDs)
	a.SetOwnerID(personaUserID(user))
	a.SetIsGlobal(payload.IsGlobal)

	status := strings.TrimSpace(payload.Status)
	if status == "" {
		status = agentstore.STATUS_DRAFT
	}
	a.SetStatus(status)

	if err := store.PersonaCreate(r.Context(), a); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to create agent").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"agent": personaToMap(a, user),
	}).ToString()
}
