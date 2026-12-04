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
)

// ModelUpdateController updates a catalog model.
type ModelUpdateController struct {
	app app.AppInterface
}

// NewModelUpdateController constructs the controller.
func NewModelUpdateController(app app.AppInterface) *ModelUpdateController {
	return &ModelUpdateController{app: app}
}

type modelUpdateRequestPayload struct {
	ID               string          `json:"id"`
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

// Handler handles POST /api/model-update.
func (c *ModelUpdateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	if resp := authz.RequireAdministrator(r); resp != nil {
		return resp.ToString()
	}

	payload := modelUpdateRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}

	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("id is required").ToString()
	}

	store := c.app.GetAgentStore()
	m, err := store.ModelFindByID(r.Context(), id)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to find model").ToString()
	}
	if m == nil {
		return api.Error("model not found").ToString()
	}

	if v := strings.TrimSpace(payload.Name); v != "" {
		m.SetName(v)
	}
	if v := strings.TrimSpace(payload.Description); v != "" {
		m.SetDescription(v)
	}
	if v := strings.TrimSpace(payload.ProviderID); v != "" {
		if err := validateProviderReference(r.Context(), store, v); err != nil {
			if errors.Is(err, errProviderReferenceNotFound) {
				return api.Error("provider not found").ToString()
			}
			c.app.GetLogger().Error(err.Error())
			return api.Error("failed to validate provider").ToString()
		}
		m.SetProviderID(v)
	}
	if v := strings.TrimSpace(payload.ProviderModelKey); v != "" {
		m.SetProviderModelKey(v)
	}
	if payload.InputModalities != nil {
		m.SetInputModalities(*payload.InputModalities)
	}
	if payload.OutputModalities != nil {
		m.SetOutputModalities(*payload.OutputModalities)
	}
	if payload.InputPrice != nil {
		if f, err := toFloat64(payload.InputPrice); err == nil {
			m.SetInputPrice(f)
		}
	}
	if payload.OutputPrice != nil {
		if f, err := toFloat64(payload.OutputPrice); err == nil {
			m.SetOutputPrice(f)
		}
	}
	if payload.Context != nil {
		if i, err := toInt64(payload.Context); err == nil {
			m.SetContext(i)
		}
	}
	if payload.Metadata != nil {
		m.SetProviderMetadata(*payload.Metadata)
	}
	if v := strings.TrimSpace(payload.Source); v != "" {
		m.SetSource(v)
	}
	if v := strings.TrimSpace(payload.Status); v != "" {
		m.SetStatus(v)
	} else if strings.TrimSpace(m.GetStatus()) == "" {
		m.SetStatus(agentstore.STATUS_DRAFT)
	}

	if err := store.ModelUpdate(r.Context(), m); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to update model").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"model": modelToMap(m),
	}).ToString()
}
