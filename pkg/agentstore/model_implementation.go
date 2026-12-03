package agentstore

import (
	"encoding/json"
	"strconv"

	"github.com/dracory/dataobject"
	"github.com/dracory/uid"
	"github.com/dromara/carbon/v2"
)

func NewModel() ModelInterface {
	id := uid.HumanUid()
	now := carbon.Now(carbon.UTC).ToDateTimeString()
	softDeletedAt := MAX_DATETIME

	model := modelImplementation{}
	model.SetID(id)
	model.SetName("")
	model.SetStatus("")
	model.SetDescription("")
	model.SetProviderID("")
	model.SetProviderModelKey("")
	model.SetInputPrice(0)
	model.SetOutputPrice(0)
	model.SetContext(0)
	model.SetSource(SOURCE_MANUAL)
	model.SetCreatedAt(now)
	model.SetUpdatedAt(now)
	model.SetSoftDeletedAt(softDeletedAt)

	return &model
}

type modelImplementation struct {
	dataobject.DataObject
}

// ============================================================================
// Helpers
// ============================================================================

// IsSoftDeleted returns true if the model has been soft deleted
// A model is considered soft deleted if its soft deletion timestamp is in the past
func (m *modelImplementation) IsSoftDeleted() bool {
	return m.GetSoftDeletedAtCarbon().IsPast()
}

// ============================================================================
// Getters and Setters
// ============================================================================

// GetID returns the unique identifier for the model
func (m *modelImplementation) GetID() string {
	return m.Get("id")
}

// SetID sets the unique identifier for the model
func (m *modelImplementation) SetID(id string) {
	m.Set("id", id)
}

// GetStatus returns the current status of the model
func (m *modelImplementation) GetStatus() string {
	return m.Get("status")
}

// SetStatus sets the current status of the model
func (m *modelImplementation) SetStatus(v string) {
	m.Set("status", v)
}

// GetName returns the human-readable name of the model
func (m *modelImplementation) GetName() string {
	return m.Get("name")
}

// SetName sets the human-readable name of the model
func (m *modelImplementation) SetName(v string) {
	m.Set("name", v)
}

// GetDescription returns the description of the model
func (m *modelImplementation) GetDescription() string {
	return m.Get("description")
}

// SetDescription sets the description of the model
func (m *modelImplementation) SetDescription(v string) {
	m.Set("description", v)
}

// GetProviderID returns the unique identifier of the provider
func (m *modelImplementation) GetProviderID() string {
	return m.Get("provider_id")
}

// SetProviderID sets the unique identifier of the provider
func (m *modelImplementation) SetProviderID(v string) {
	m.Set("provider_id", v)
}

// GetProviderModelKey returns the provider-specific model key
func (m *modelImplementation) GetProviderModelKey() string {
	return m.Get("provider_model_key")
}

// SetProviderModelKey sets the provider-specific model key for the model
func (m *modelImplementation) SetProviderModelKey(v string) {
	m.Set("provider_model_key", v)
}

// GetInputModalities returns the list of supported input modalities
// Parses JSON array from storage, returns empty slice if parsing fails
func (m *modelImplementation) GetInputModalities() []string {
	modalitiesStr := m.Get("input_modalities")
	if modalitiesStr == "" {
		return []string{}
	}

	var modalities []string
	if err := json.Unmarshal([]byte(modalitiesStr), &modalities); err != nil {
		return []string{}
	}

	return modalities
}

// SetInputModalities sets the list of supported input modalities
// Serializes to JSON array for storage
func (m *modelImplementation) SetInputModalities(v []string) {
	if len(v) == 0 {
		m.Set("input_modalities", "")
		return
	}

	if modalitiesBytes, err := json.Marshal(v); err != nil {
		m.Set("input_modalities", "")
	} else {
		m.Set("input_modalities", string(modalitiesBytes))
	}
}

// GetOutputModalities returns the list of supported output modalities
// Parses JSON array from storage, returns empty slice if parsing fails
func (m *modelImplementation) GetOutputModalities() []string {
	modalitiesStr := m.Get("output_modalities")
	if modalitiesStr == "" {
		return []string{}
	}

	var modalities []string
	if err := json.Unmarshal([]byte(modalitiesStr), &modalities); err != nil {
		return []string{}
	}

	return modalities
}

// SetOutputModalities sets the list of supported output modalities
// Serializes to JSON array for storage
func (m *modelImplementation) SetOutputModalities(v []string) {
	if len(v) == 0 {
		m.Set("output_modalities", "")
		return
	}

	if modalitiesBytes, err := json.Marshal(v); err != nil {
		m.Set("output_modalities", "")
	} else {
		m.Set("output_modalities", string(modalitiesBytes))
	}
}

// GetInputPrice returns the cost per million input tokens
// Returns 0 if the value cannot be parsed
func (m *modelImplementation) GetInputPrice() float64 {
	v := m.Get("input_price")
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0
	}
	return f
}

// SetInputPrice sets the cost per million input tokens
func (m *modelImplementation) SetInputPrice(v float64) {
	m.Set("input_price", strconv.FormatFloat(v, 'f', -1, 64))
}

// GetOutputPrice returns the cost per million output tokens
// Returns 0 if the value cannot be parsed
func (m *modelImplementation) GetOutputPrice() float64 {
	v := m.Get("output_price")
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0
	}
	return f
}

// SetOutputPrice sets the cost per million output tokens
func (m *modelImplementation) SetOutputPrice(v float64) {
	m.Set("output_price", strconv.FormatFloat(v, 'f', -1, 64))
}

// GetContext returns the context length (maximum number of tokens)
// Returns 0 if the value cannot be parsed
func (m *modelImplementation) GetContext() int64 {
	v := m.Get("context")
	i, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0
	}
	return i
}

// SetContext sets the context length (maximum number of tokens)
func (m *modelImplementation) SetContext(v int64) {
	m.Set("context", strconv.FormatInt(v, 10))
}

// ProviderMetadata methods
// GetProviderMetadata retrieves and deserializes provider metadata from JSON storage
// Returns an empty map if metadata cannot be parsed or is not found
func (m *modelImplementation) GetProviderMetadata() map[string]interface{} {
	metadataStr := m.Get("metadata")
	if metadataStr == "" {
		return make(map[string]interface{})
	}

	var metadata map[string]interface{}
	if err := json.Unmarshal([]byte(metadataStr), &metadata); err != nil {
		return make(map[string]interface{})
	}

	return metadata
}

// SetProviderMetadata serializes and stores provider metadata as JSON
// Clears metadata if nil is provided or if serialization fails
func (m *modelImplementation) SetProviderMetadata(v map[string]interface{}) {
	if v == nil {
		m.Set("metadata", "")
		return
	}

	if metadataBytes, err := json.Marshal(v); err != nil {
		m.Set("metadata", "")
	} else {
		m.Set("metadata", string(metadataBytes))
	}
}

// Source methods
// GetSource returns the source identifier for the model (e.g., "Manual", "OpenRouter API")
func (m *modelImplementation) GetSource() string {
	return m.Get("source")
}

// SetSource sets the source identifier for the model
func (m *modelImplementation) SetSource(v string) {
	m.Set("source", v)
}

// Timestamps as strings with carbon helpers
// GetCreatedAt returns the creation timestamp as a string
func (m *modelImplementation) GetCreatedAt() string {
	return m.Get("created_at")
}

// GetCreatedAtCarbon returns the creation timestamp as a Carbon instance
func (m *modelImplementation) GetCreatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(m.GetCreatedAt(), carbon.UTC)
}

// SetCreatedAt sets the creation timestamp as a string
func (m *modelImplementation) SetCreatedAt(t string) {
	m.Set("created_at", t)
}

// GetUpdatedAt returns the last updated timestamp as a string
func (m *modelImplementation) GetUpdatedAt() string {
	return m.Get("updated_at")
}

// GetUpdatedAtCarbon returns the last updated timestamp as a Carbon instance
func (m *modelImplementation) GetUpdatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(m.GetUpdatedAt(), carbon.UTC)
}

// SetUpdatedAt sets the last updated timestamp as a string
func (m *modelImplementation) SetUpdatedAt(t string) {
	m.Set("updated_at", t)
}

// GetSoftDeletedAt returns the soft deletion timestamp as a string
func (m *modelImplementation) GetSoftDeletedAt() string {
	return m.Get("soft_deleted_at")
}

// GetSoftDeletedAtCarbon returns the soft deletion timestamp as a Carbon instance
func (m *modelImplementation) GetSoftDeletedAtCarbon() *carbon.Carbon {
	return carbon.Parse(m.GetSoftDeletedAt(), carbon.UTC)
}

// SetSoftDeletedAt sets the soft deletion timestamp as a string
func (m *modelImplementation) SetSoftDeletedAt(t string) {
	m.Set("soft_deleted_at", t)
}
