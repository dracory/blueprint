package model

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
)

// ModelFindByIDController finds one model by ID.
type ModelFindByIDController struct {
	app app.AppInterface
}

// NewModelFindByIDController constructs the controller.
func NewModelFindByIDController(app app.AppInterface) *ModelFindByIDController {
	return &ModelFindByIDController{app: app}
}

type modelFindByIDRequestPayload struct {
	ID string `json:"id"`
}

// Handler handles POST /api/model-find-by-id.
func (c *ModelFindByIDController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	payload := modelFindByIDRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}
	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("id is required").ToString()
	}

	m, err := c.app.GetAgentStore().ModelFindByID(r.Context(), id)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to find model").ToString()
	}
	if m == nil {
		return api.Error("model not found").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"model": modelToMap(m),
	}).ToString()
}
