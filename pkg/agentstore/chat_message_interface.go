package agentstore

import "github.com/dromara/carbon/v2"

// ChatMessageInterface defines the behavior of a single chat message entity.
type ChatMessageInterface interface {
	// GetID returns the ID of the chat message
	GetID() string

	// SetID sets the ID of the chat message
	SetID(id string)

	// GetChatID returns the ID of the chat associated with the message
	GetChatID() string

	// SetChatID sets the ID of the chat associated with the message
	SetChatID(v string)

	// GetOwnerID returns the ID of the owner of the chat message
	GetOwnerID() string

	// SetOwnerID sets the ID of the owner of the chat message
	SetOwnerID(v string)

	// GetRole returns the role of the message sender (e.g., "user", "assistant")
	GetRole() string

	// SetRole sets the role of the message sender (e.g., "user", "assistant")
	SetRole(v string)

	// GetContent returns the content of the chat message
	GetContent() string

	// SetContent sets the content of the chat message
	SetContent(v string)

	// GetStatus returns the status of the chat message (e.g., "active", "deleted")
	GetStatus() string

	// SetStatus sets the status of the chat message (e.g., "active", "deleted")
	SetStatus(v string)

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

	// GetMetadata returns the metadata associated with the chat message
	GetMetadata() map[string]interface{}

	// SetMetadata sets the metadata associated with the chat message
	SetMetadata(v map[string]interface{})

	// AddMetadata merges the supplied metadata into the existing metadata
	AddMetadata(v map[string]interface{})

	// IsSoftDeleted returns true if the message has been soft deleted
	IsSoftDeleted() bool
}
