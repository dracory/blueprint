package agentstore

import (
	"time"

	"github.com/dromara/carbon/v2"
)

// PromptInterface captures the prompt text and opening guidance used by an agent.
// It lets other packages consume the conversational configuration without depending
// on the entire AgentInterface.
type PromptInterface interface {
	// GetID returns the unique identifier for the prompt.
	GetID() string
	// SetID updates the unique identifier for the prompt.
	SetID(v string)

	// GetName returns a human-readable name for the prompt (e.g., "Code Review v2").
	GetName() string
	// SetName updates the human-readable name.
	SetName(v string)

	// GetContent returns the system instruction text.
	GetContent() string
	// SetContent updates the system instruction text.
	SetContent(v string)

	// OwnerID identifies the user who owns a private prompt. Global prompts
	// retain the creator's owner ID for auditability but are usable by everyone.
	GetOwnerID() string
	// SetOwnerID updates the owner user ID.
	SetOwnerID(v string)

	// IsGlobal reports whether the prompt is administrator-curated and visible
	// to all users. The stored representation is the portable yes/no string.
	IsGlobal() bool
	// GetIsGlobal returns the stored yes/no global marker.
	GetIsGlobal() string
	// SetIsGlobal updates the global marker.
	SetIsGlobal(v bool)

	// GetHistory returns the change history of the prompt text.
	GetHistory() []PromptVersionInterface
	// SetHistory updates the change history of the prompt text.
	SetHistory(v []PromptVersionInterface)

	// GetCreatedAt returns the creation timestamp as a string.
	GetCreatedAt() time.Time
	// GetCreatedAtCarbon returns the creation timestamp as a Carbon instance.
	GetCreatedAtCarbon() *carbon.Carbon
	// SetCreatedAt sets the creation timestamp as a string.
	SetCreatedAt(v time.Time)

	// GetUpdatedAt returns the update timestamp as a string.
	GetUpdatedAt() time.Time
	// GetUpdatedAtCarbon returns the update timestamp as a Carbon instance.
	GetUpdatedAtCarbon() *carbon.Carbon
	// SetUpdatedAt sets the update timestamp as a string.
	SetUpdatedAt(v time.Time)

	// GetSoftDeletedAt returns the soft deletion timestamp as a string.
	GetSoftDeletedAt() time.Time
	// GetSoftDeletedAtCarbon returns the soft deletion timestamp as a Carbon instance.
	GetSoftDeletedAtCarbon() *carbon.Carbon
	// SetSoftDeletedAt sets the soft deletion timestamp as a string.
	SetSoftDeletedAt(v time.Time)

	// IsSoftDeleted returns true if the prompt is soft deleted.
	IsSoftDeleted() bool
}

// PromptVersionInterface captures the change history of the prompt text.
// The version is defined by the creation timestamp.
// The versions are stored in the prompt's history field.
type PromptVersionInterface interface {
	// GetContent returns the system instruction text.
	GetContent() string
	// SetContent updates the system instruction text.
	SetContent(v string)

	// GetCreatedAt returns the creation timestamp as a string.
	GetCreatedAt() time.Time
	// GetCreatedAtCarbon returns the creation timestamp as a Carbon instance.
	GetCreatedAtCarbon() *carbon.Carbon
	// SetCreatedAt sets the creation timestamp as a string.
	SetCreatedAt(v time.Time)
}
