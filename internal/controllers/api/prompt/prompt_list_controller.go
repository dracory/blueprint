package prompt

import (
	"net/http"

	"project/internal/app"

	"github.com/dracory/api"
)

// PromptListController lists active catalog prompts.
type PromptListController struct {
	app app.AppInterface
}

// NewPromptListController constructs the controller.
func NewPromptListController(app app.AppInterface) *PromptListController {
	return &PromptListController{app: app}
}

// Handler handles POST /api/prompt-list.
func (c *PromptListController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	user := authenticatedPromptUser(r)
	if user == nil {
		return api.Error("user is required").ToString()
	}

	items, err := c.app.GetAgentStore().PromptListVisible(r.Context(), userID(user))
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to list prompts").ToString()
	}

	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		out = append(out, promptToMap(it, user))
	}

	return api.SuccessWithData("success", map[string]any{
		"items":             out,
		"total":             len(out),
		"can_create_global": canCreateGlobalPrompt(user),
	}).ToString()
}
