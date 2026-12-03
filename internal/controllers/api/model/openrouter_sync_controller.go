package model

import (
	"net/http"
	"project/internal/app"
	"project/internal/tasks/openrouter_sync_models"

	"github.com/dracory/api"
	basesession "github.com/dracory/base/session"
)

// OpenRouterSyncController enqueues the OpenRouter model catalog
// synchronization task. It is a thin controller: the actual sync logic lives
// in internal/tasks/openrouter_sync_models and runs in the background.
type OpenRouterSyncController struct {
	app app.AppInterface
}

// NewOpenRouterSyncController constructs the controller.
func NewOpenRouterSyncController(app app.AppInterface) *OpenRouterSyncController {
	return &OpenRouterSyncController{app: app}
}

// Handler handles POST /api/openrouter-sync-models. The endpoint is reserved
// for administrators and superusers exactly as in v1.
func (c *OpenRouterSyncController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil {
		return api.Error("app is required").ToString()
	}

	user := basesession.GetAPIAuthUser(r)
	if user == nil {
		return api.Unauthorized("user is required").ToString()
	}
	if !user.IsAdministrator() && !user.IsSuperuser() {
		return api.Unauthorized("this action is reserved for Administrators only").ToString()
	}

	if c.app.IsDisabledTaskStore() {
		return api.Error("task store is required").ToString()
	}

	handler := openrouter_sync_models.NewOpenRouterSyncModelsTask(c.app)
	_, err := handler.Enqueue()
	if err != nil {
		c.app.GetLogger().Error("Failed to enqueue OpenRouter sync task: " + err.Error())
		return api.Error("failed to enqueue sync task").ToString()
	}

	return api.Success("OpenRouter model sync has been queued and will run in the background").ToString()
}
