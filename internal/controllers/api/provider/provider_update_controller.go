package provider

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"
	"project/internal/controllers/api/authz"
	"project/pkg/agentstore"

	"github.com/dracory/api"
)

// ProviderUpdateController updates a catalog provider.
type ProviderUpdateController struct {
	app app.AppInterface
}

// NewProviderUpdateController constructs the controller.
func NewProviderUpdateController(app app.AppInterface) *ProviderUpdateController {
	return &ProviderUpdateController{app: app}
}

type providerUpdateRequestPayload struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	BaseURL     string `json:"base_url"`
	APIKey      string `json:"api_key"`
	Status      string `json:"status"`
	Description string `json:"description"`
}

// Handler handles POST /api/provider-update.
func (c *ProviderUpdateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	if resp := authz.RequireAdministrator(r); resp != nil {
		return resp.ToString()
	}

	payload := providerUpdateRequestPayload{}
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

	if v := strings.TrimSpace(payload.Name); v != "" {
		p.SetName(v)
	}
	if v := strings.TrimSpace(payload.Description); v != "" {
		p.SetDescription(v)
	} else if v := strings.TrimSpace(payload.Type); v != "" {
		p.SetDescription(v)
	}
	if v := strings.TrimSpace(payload.BaseURL); v != "" {
		p.SetAPIUrl(v)
	}
	if v := strings.TrimSpace(payload.APIKey); v != "" {
		p.SetAPIKey(v)
	}
	if v := strings.TrimSpace(payload.Status); v != "" {
		p.SetStatus(v)
	} else if strings.TrimSpace(p.GetStatus()) == "" {
		p.SetStatus(agentstore.PROVIDER_STATUS_DRAFT)
	}

	if err := c.app.GetAgentStore().ProviderUpdate(r.Context(), p); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to update provider").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"provider": providerToMap(p),
	}).ToString()
}
