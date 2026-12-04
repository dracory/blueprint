package agentstore

import "github.com/dromara/carbon/v2"

// AgentInterface represents the agent entity via getters/setters only,
// keeping storage details hidden.
type PersonaInterface interface {
	// Identity
	GetID() string
	SetID(id string)

	// Name
	GetName() string
	SetName(v string)

	// Status
	GetStatus() string
	SetStatus(v string)

	// Description
	GetDescription() string
	SetDescription(v string)

	// OwnerID identifies the user who owns a private persona. Global personas
	// retain the creator's owner ID for auditability but are usable by everyone.
	GetOwnerID() string
	SetOwnerID(v string)

	// IsGlobal reports whether the persona is administrator-curated and visible
	// to all users. The stored representation is the portable yes/no string.
	IsGlobal() bool
	GetIsGlobal() string
	SetIsGlobal(v bool)

	// GetPromptID returns the ID of the Prompt used by this persona.
	GetPromptID() string
	// SetPromptID updates the Prompt ID.
	SetPromptID(v string)

	// GetModelID returns the ID of the Model this persona uses.
	GetModelID() string
	// SetModelID updates the Model ID.
	SetModelID(v string)

	// GetOpeningMessage returns the initial message shown when starting a conversation.
	GetOpeningMessage() string
	// SetOpeningMessage updates the opening message.
	SetOpeningMessage(v string)

	// GetMcpServerIDs returns a comma-separated list of MCP server IDs enabled for this persona.
	GetMcpServerIDs() []string
	// SetMcpServerIDs updates the MCP server IDs.
	SetMcpServerIDs(v []string)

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
