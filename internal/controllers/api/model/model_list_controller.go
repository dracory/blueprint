package model

import (
	"net/http"

	"project/internal/app"
	"project/internal/controllers/api/authz"

	"github.com/dracory/api"
)

// ModelListController lists active catalog models.
type ModelListController struct {
	app app.AppInterface
}

// NewModelListController constructs the controller.
func NewModelListController(app app.AppInterface) *ModelListController {
	return &ModelListController{app: app}
}

// Handler handles POST /api/model-list.
func (c *ModelListController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	models, err := c.app.GetAgentStore().ModelList(r.Context())
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to list models").ToString()
	}

	items := make([]map[string]any, 0, len(models))
	for _, m := range models {
		if m == nil {
			continue
		}
		items = append(items, modelToMap(m))
	}

	canManage := authz.IsAdministrator(authz.User(r))
	return api.SuccessWithData("success", map[string]any{
		"items":      items,
		"total":      len(items),
		"can_manage": canManage,
	}).ToString()
}
