package provider

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"
	"project/internal/controllers/api/authz"

	"github.com/dracory/api"
)

// ProviderSoftDeleteController soft-deletes a provider.
type ProviderSoftDeleteController struct {
	app app.AppInterface
}

// NewProviderSoftDeleteController constructs the controller.
func NewProviderSoftDeleteController(app app.AppInterface) *ProviderSoftDeleteController {
	return &ProviderSoftDeleteController{app: app}
}

type providerSoftDeleteRequestPayload struct {
	ID string `json:"id"`
}

// Handler handles POST /api/provider-soft-delete.
func (c *ProviderSoftDeleteController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	if resp := authz.RequireAdministrator(r); resp != nil {
		return resp.ToString()
	}

	payload := providerSoftDeleteRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}
	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("id is required").ToString()
	}

	if err := c.app.GetAgentStore().ProviderSoftDeleteByID(r.Context(), id); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to delete provider").ToString()
	}

	return api.Success("success").ToString()
}
