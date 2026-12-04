package provider

import (
	"net/http"

	"project/internal/app"
	"project/internal/controllers/api/authz"

	"github.com/dracory/api"
)

// ProviderListController lists active catalog providers.
type ProviderListController struct {
	app app.AppInterface
}

// NewProviderListController constructs the controller.
func NewProviderListController(app app.AppInterface) *ProviderListController {
	return &ProviderListController{app: app}
}

// Handler handles POST /api/provider-list.
func (c *ProviderListController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	providers, err := c.app.GetAgentStore().ProviderList(r.Context())
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to list providers").ToString()
	}

	items := make([]map[string]any, 0, len(providers))
	for _, p := range providers {
		if p == nil {
			continue
		}
		items = append(items, providerToMap(p))
	}

	canManage := authz.IsAdministrator(authz.User(r))
	return api.SuccessWithData("success", map[string]any{
		"items":      items,
		"total":      len(items),
		"can_manage": canManage,
	}).ToString()
}
