package prompt

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
)

// PromptSoftDeleteController soft-deletes a prompt.
type PromptSoftDeleteController struct {
	app app.AppInterface
}

// NewPromptSoftDeleteController constructs the controller.
func NewPromptSoftDeleteController(app app.AppInterface) *PromptSoftDeleteController {
	return &PromptSoftDeleteController{app: app}
}

type promptSoftDeleteRequest struct {
	ID string `json:"id"`
}

// Handler handles POST /api/prompt-soft-delete.
func (c *PromptSoftDeleteController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	user := authenticatedPromptUser(r)
	if user == nil {
		return api.Error("user is required").ToString()
	}
	payload := promptSoftDeleteRequest{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}

	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("prompt id is required").ToString()
	}

	prompt, err := c.app.GetAgentStore().PromptFindByID(r.Context(), id)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to load prompt").ToString()
	}
	if prompt == nil || !canUsePrompt(prompt, user) {
		return api.Error("prompt not found").ToString()
	}
	if !canMutatePrompt(prompt, user) {
		return api.Unauthorized("admin is required").ToString()
	}

	if err := c.app.GetAgentStore().PromptSoftDeleteByID(r.Context(), id); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to delete prompt").ToString()
	}

	return api.Success("success").ToString()
}
