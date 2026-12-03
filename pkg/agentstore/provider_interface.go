package agentstore

import "github.com/dromara/carbon/v2"

// ProviderInterface defines the behavior of an LLM provider entity.
type ProviderInterface interface {
	// Identity
	GetID() string
	SetID(id string)

	// Status
	GetStatus() string
	SetStatus(v string)

	// Name
	GetName() string
	SetName(v string)

	// Description
	GetDescription() string
	SetDescription(v string)

	// API Url
	GetAPIUrl() string
	SetAPIUrl(v string)

	// API Key
	GetAPIKey() string
	SetAPIKey(v string)

	// Timestamps (UTC)
	GetCreatedAt() string
	GetCreatedAtCarbon() *carbon.Carbon
	SetCreatedAt(t string)

	GetUpdatedAt() string
	GetUpdatedAtCarbon() *carbon.Carbon
	SetUpdatedAt(t string)

	GetSoftDeletedAt() string
	GetSoftDeletedAtCarbon() *carbon.Carbon
	SetSoftDeletedAt(t string)

	IsSoftDeleted() bool
}
