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

// ProviderCreateController creates a catalog provider.
type ProviderCreateController struct {
	app app.AppInterface
}

// NewProviderCreateController constructs the controller.
func NewProviderCreateController(app app.AppInterface) *ProviderCreateController {
	return &ProviderCreateController{app: app}
}

type providerCreateRequestPayload struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	BaseURL     string `json:"base_url"`
	APIKey      string `json:"api_key"`
	Status      string `json:"status"`
	Description string `json:"description"`
}

// Handler handles POST /api/provider-create.
func (c *ProviderCreateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	if resp := authz.RequireAdministrator(r); resp != nil {
		return resp.ToString()
	}

	payload := providerCreateRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		return api.Error("name is required").ToString()
	}

	p := agentstore.NewProvider()
	p.SetName(name)

	if v := strings.TrimSpace(payload.Description); v != "" {
		p.SetDescription(v)
	} else {
		p.SetDescription(strings.TrimSpace(payload.Type))
	}
	p.SetAPIUrl(strings.TrimSpace(payload.BaseURL))
	p.SetAPIKey(strings.TrimSpace(payload.APIKey))

	status := strings.TrimSpace(payload.Status)
	if status == "" {
		status = agentstore.PROVIDER_STATUS_DRAFT
	}
	p.SetStatus(status)

	if err := c.app.GetAgentStore().ProviderCreate(r.Context(), p); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to create provider").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"provider": providerToMap(p),
	}).ToString()
}
