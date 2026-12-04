package model

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"
	"project/internal/controllers/api/authz"

	"github.com/dracory/api"
)

// ModelSoftDeleteController soft-deletes a model.
type ModelSoftDeleteController struct {
	app app.AppInterface
}

// NewModelSoftDeleteController constructs the controller.
func NewModelSoftDeleteController(app app.AppInterface) *ModelSoftDeleteController {
	return &ModelSoftDeleteController{app: app}
}

type modelSoftDeleteRequestPayload struct {
	ID string `json:"id"`
}

// Handler handles POST /api/model-soft-delete.
func (c *ModelSoftDeleteController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	if resp := authz.RequireAdministrator(r); resp != nil {
		return resp.ToString()
	}

	payload := modelSoftDeleteRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}
	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("id is required").ToString()
	}

	if err := c.app.GetAgentStore().ModelSoftDeleteByID(r.Context(), id); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to delete model").ToString()
	}

	return api.Success("success").ToString()
}
