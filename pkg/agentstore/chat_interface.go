package agentstore

import "github.com/dromara/carbon/v2"

// ChatInterface defines the behavior of a chat conversation entity.
type ChatInterface interface {
	GetID() string
	SetID(id string)

	GetOwnerID() string
	SetOwnerID(v string)

	GetAgentID() string
	SetAgentID(v string)

	GetTitle() string
	SetTitle(v string)

	GetStatus() string
	SetStatus(v string)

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
