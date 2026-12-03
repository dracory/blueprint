package agentstore

import "github.com/dromara/carbon/v2"

// McpServerInterface defines the behavior of an MCP server entity.
type McpServerInterface interface {
	GetID() string
	SetID(id string)

	GetName() string
	SetName(v string)

	GetDescription() string
	SetDescription(v string)

	GetTransport() string
	SetTransport(v string)

	GetBaseURL() string
	SetBaseURL(v string)

	GetHeadersToken() string
	SetHeadersToken(v string)

	GetAPIKeyToken() string
	SetAPIKeyToken(v string)

	GetEnabled() bool
	SetEnabled(v bool)
	GetEnabledString() string
	SetEnabledString(v string)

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
