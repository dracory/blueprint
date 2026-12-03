package agentstore

import "github.com/dromara/carbon/v2"

// ModelInterface defines the behavior of an LLM model entity.
type ModelInterface interface {
	// Identity
	// GetID returns the unique identifier for the model
	GetID() string

	// SetID sets the unique identifier for the model
	SetID(id string)

	// Status
	// GetStatus returns the current status of the model
	GetStatus() string

	// SetStatus sets the current status of the model
	SetStatus(v string)

	// Name
	// GetName returns the human-readable name of the model
	GetName() string

	// SetName sets the human-readable name of the model
	SetName(v string)

	// Description
	// GetDescription returns the description of the model
	GetDescription() string

	// SetDescription sets the description of the model
	SetDescription(v string)

	// Provider ID
	// GetProviderID returns the unique identifier of the provider
	GetProviderID() string

	// SetProviderID sets the unique identifier of the provider
	SetProviderID(v string)

	// Provider model key
	// GetProviderModelKey returns the provider-specific model key
	GetProviderModelKey() string

	// SetProviderModelKey sets the provider-specific model key
	SetProviderModelKey(v string)

	// Modalities
	// GetInputModalities returns the list of supported input modalities (e.g., ["text", "image"])
	GetInputModalities() []string

	// SetInputModalities sets the list of supported input modalities
	SetInputModalities(v []string)

	// GetOutputModalities returns the list of supported output modalities (e.g., ["text", "image"])
	GetOutputModalities() []string

	// SetOutputModalities sets the list of supported output modalities
	SetOutputModalities(v []string)

	// Pricing (per token)
	// GetInputPrice returns the cost per million input tokens
	GetInputPrice() float64

	// SetInputPrice sets the cost per million input tokens
	SetInputPrice(v float64)

	// GetOutputPrice returns the cost per million output tokens
	GetOutputPrice() float64

	// SetOutputPrice sets the cost per million output tokens
	SetOutputPrice(v float64)

	// GetContext returns the context length (max tokens)
	GetContext() int64

	// SetContext sets the context length (max tokens)
	SetContext(v int64)

	// GetProviderMetadata returns the provider metadata (e.g. OpenRouter model metadata)
	GetProviderMetadata() map[string]interface{}

	// SetProviderMetadata sets the provider metadata (e.g. OpenRouter model metadata)
	SetProviderMetadata(v map[string]interface{})

	// GetSource returns the source of the model (e.g. Manual, OpenRouter API)
	GetSource() string

	// SetSource sets the source of the model (e.g. Manual, OpenRouter API)
	SetSource(v string)

	// Timestamps (UTC)
	// GetCreatedAt returns the creation timestamp as a string
	GetCreatedAt() string

	// GetCreatedAtCarbon returns the creation timestamp as a Carbon instance
	GetCreatedAtCarbon() *carbon.Carbon

	// SetCreatedAt sets the creation timestamp
	SetCreatedAt(t string)

	// GetUpdatedAt returns the last updated timestamp as a string
	GetUpdatedAt() string

	// GetUpdatedAtCarbon returns the last updated timestamp as a Carbon instance
	GetUpdatedAtCarbon() *carbon.Carbon

	// SetUpdatedAt sets the last updated timestamp
	SetUpdatedAt(t string)

	// GetSoftDeletedAt returns the soft deletion timestamp as a string
	GetSoftDeletedAt() string

	// GetSoftDeletedAtCarbon returns the soft deletion timestamp as a Carbon instance
	GetSoftDeletedAtCarbon() *carbon.Carbon

	// SetSoftDeletedAt sets the soft deletion timestamp
	SetSoftDeletedAt(t string)

	// IsSoftDeleted returns true if the model has been soft deleted
	IsSoftDeleted() bool
}
