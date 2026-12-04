package prompt

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
)

// PromptUpdateController updates a prompt and prepends the replaced content to
// its version history, matching the v1 editing contract.
type PromptUpdateController struct {
	app app.AppInterface
}

// NewPromptUpdateController constructs the controller.
func NewPromptUpdateController(app app.AppInterface) *PromptUpdateController {
	return &PromptUpdateController{app: app}
}

type promptUpdateRequest struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

// Handler handles POST /api/prompt-update.
func (c *PromptUpdateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	user := authenticatedPromptUser(r)
	if user == nil {
		return api.Error("user is required").ToString()
	}
	payload := promptUpdateRequest{}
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

	if name := strings.TrimSpace(payload.Name); name != "" {
		prompt.SetName(name)
	}

	newContent := strings.TrimSpace(payload.Content)
	oldContent := prompt.GetContent()
	if newContent != oldContent {
		version := agentstore.NewPromptVersion()
		version.SetContent(oldContent)
		version.SetCreatedAt(time.Now().UTC())
		history := append([]agentstore.PromptVersionInterface{version}, prompt.GetHistory()...)
		prompt.SetHistory(history)
	}

	prompt.SetContent(newContent)

	if err := c.app.GetAgentStore().PromptUpdate(r.Context(), prompt); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to update prompt").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"prompt": promptToMap(prompt, user),
	}).ToString()
}
