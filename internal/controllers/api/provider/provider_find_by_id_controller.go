package provider

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
)

// ProviderFindByIDController finds one provider by ID.
type ProviderFindByIDController struct {
	app app.AppInterface
}

// NewProviderFindByIDController constructs the controller.
func NewProviderFindByIDController(app app.AppInterface) *ProviderFindByIDController {
	return &ProviderFindByIDController{app: app}
}

type providerFindByIDRequestPayload struct {
	ID string `json:"id"`
}

// Handler handles POST /api/provider-find-by-id.
func (c *ProviderFindByIDController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	payload := providerFindByIDRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}
	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("id is required").ToString()
	}

	p, err := c.app.GetAgentStore().ProviderFindByID(r.Context(), id)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to find provider").ToString()
	}
	if p == nil {
		return api.Error("provider not found").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"provider": providerToMap(p),
	}).ToString()
}
