package model

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"project/internal/app"
	"project/internal/controllers/api/authz"
	"project/pkg/agentstore"

	"github.com/dracory/api"
	"github.com/spf13/cast"
)

// ModelCreateController creates a catalog model.
type ModelCreateController struct {
	app app.AppInterface
}

// NewModelCreateController constructs the controller.
func NewModelCreateController(app app.AppInterface) *ModelCreateController {
	return &ModelCreateController{app: app}
}

type modelCreateRequestPayload struct {
	Name             string          `json:"name"`
	Description      string          `json:"description"`
	ProviderID       string          `json:"provider_id"`
	ProviderModelKey string          `json:"provider_model_key"`
	InputModalities  *[]string       `json:"input_modalities"`
	OutputModalities *[]string       `json:"output_modalities"`
	InputPrice       any             `json:"input_price"`
	OutputPrice      any             `json:"output_price"`
	Context          any             `json:"context"`
	Status           string          `json:"status"`
	Metadata         *map[string]any `json:"metadata"`
	Source           string          `json:"source"`
}

// Handler handles POST /api/model-create.
func (c *ModelCreateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	if resp := authz.RequireAdministrator(r); resp != nil {
		return resp.ToString()
	}

	payload := modelCreateRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		return api.Error("name is required").ToString()
	}

	providerID := strings.TrimSpace(payload.ProviderID)
	if providerID == "" {
		return api.Error("provider_id is required").ToString()
	}

	providerModelKey := strings.TrimSpace(payload.ProviderModelKey)
	if providerModelKey == "" {
		return api.Error("provider_model_key is required").ToString()
	}

	store := c.app.GetAgentStore()
	if err := validateProviderReference(r.Context(), store, providerID); err != nil {
		if errors.Is(err, errProviderReferenceNotFound) {
			return api.Error("provider not found").ToString()
		}
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to validate provider").ToString()
	}

	m := agentstore.NewModel()
	m.SetName(name)
	m.SetDescription(strings.TrimSpace(payload.Description))
	m.SetProviderID(providerID)
	m.SetProviderModelKey(providerModelKey)

	if payload.InputModalities != nil {
		m.SetInputModalities(*payload.InputModalities)
	}
	if payload.OutputModalities != nil {
		m.SetOutputModalities(*payload.OutputModalities)
	}
	if payload.InputPrice != nil {
		m.SetInputPrice(cast.ToFloat64(payload.InputPrice))
	}
	if payload.OutputPrice != nil {
		m.SetOutputPrice(cast.ToFloat64(payload.OutputPrice))
	}
	if payload.Context != nil {
		m.SetContext(cast.ToInt64(payload.Context))
	}
	if payload.Metadata != nil {
		m.SetProviderMetadata(*payload.Metadata)
	}
	if v := strings.TrimSpace(payload.Source); v != "" {
		m.SetSource(v)
	}

	status := strings.TrimSpace(payload.Status)
	if status == "" {
		status = agentstore.STATUS_DRAFT
	}
	m.SetStatus(status)

	if err := store.ModelCreate(r.Context(), m); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to create model").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"model": modelToMap(m),
	}).ToString()
}
