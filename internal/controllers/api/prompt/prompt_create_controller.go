package prompt

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
)

// PromptCreateController creates a catalog prompt.
type PromptCreateController struct {
	app app.AppInterface
}

// NewPromptCreateController constructs the controller.
func NewPromptCreateController(app app.AppInterface) *PromptCreateController {
	return &PromptCreateController{app: app}
}

type promptCreateRequest struct {
	Name     string `json:"name"`
	Content  string `json:"content"`
	IsGlobal bool   `json:"is_global"`
}

// Handler handles POST /api/prompt-create.
func (c *PromptCreateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	user := authenticatedPromptUser(r)
	if user == nil {
		return api.Error("user is required").ToString()
	}
	payload := promptCreateRequest{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		return api.Error("name is required").ToString()
	}

	if payload.IsGlobal && !canCreateGlobalPrompt(user) {
		return api.Unauthorized("admin is required").ToString()
	}

	p := agentstore.NewPrompt()
	p.SetName(name)
	p.SetContent(strings.TrimSpace(payload.Content))
	p.SetOwnerID(userID(user))
	p.SetIsGlobal(payload.IsGlobal)

	if err := c.app.GetAgentStore().PromptCreate(r.Context(), p); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to create prompt").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"prompt": promptToMap(p, user),
	}).ToString()
}
