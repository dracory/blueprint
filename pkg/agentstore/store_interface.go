package agentstore

import (
	"context"
	"database/sql"
)

// StoreInterface defines the public API of the agent store.
type StoreInterface interface {
	// Infrastructure
	MigrateUp(ctx context.Context, tx ...*sql.Tx) error
	MigrateDown(ctx context.Context, tx ...*sql.Tx) error
	EnableDebug(debug bool)
	DB() *sql.DB

	// Table names
	GetPersonaTableName() string
	GetPromptTableName() string
	GetModelTableName() string
	GetProviderTableName() string

	// Persona operations
	PersonaCreate(ctx context.Context, p PersonaInterface) error
	PersonaDeleteByID(ctx context.Context, id string) error
	PersonaFindByID(ctx context.Context, id string) (PersonaInterface, error)
	PersonaFindByName(ctx context.Context, name string) (PersonaInterface, error)
	PersonaCount(ctx context.Context, q PersonaQuery) (int64, error)
	PersonaList(ctx context.Context, q PersonaQuery) ([]PersonaInterface, int64, error)
	PersonaSoftDeleteByID(ctx context.Context, id string) error
	PersonaUpdate(ctx context.Context, p PersonaInterface) error
	PersonaUpsert(ctx context.Context, p PersonaInterface) error

	// Chat operations
	ChatCreate(ctx context.Context, c ChatInterface) error
	ChatFindByID(ctx context.Context, id string) (ChatInterface, error)
	ChatCount(ctx context.Context, q ChatQuery) (int64, error)
	ChatList(ctx context.Context, q ChatQuery) ([]ChatInterface, int64, error)
	ChatSoftDeleteByID(ctx context.Context, id string) error
	ChatUpdate(ctx context.Context, c ChatInterface) error

	// Model operations
	ModelCreate(ctx context.Context, m ModelInterface) error
	ModelDeleteByID(ctx context.Context, id string) error
	ModelFindByID(ctx context.Context, id string) (ModelInterface, error)
	ModelList(ctx context.Context) ([]ModelInterface, error)
	ModelSoftDeleteByID(ctx context.Context, id string) error
	ModelUpdate(ctx context.Context, m ModelInterface) error
	ModelUpsert(ctx context.Context, m ModelInterface) error

	// Provider operations
	ProviderCreate(ctx context.Context, p ProviderInterface) error
	ProviderDeleteByID(ctx context.Context, id string) error
	ProviderFindByID(ctx context.Context, id string) (ProviderInterface, error)
	ProviderList(ctx context.Context) ([]ProviderInterface, error)
	ProviderSoftDeleteByID(ctx context.Context, id string) error
	ProviderUpdate(ctx context.Context, p ProviderInterface) error
	ProviderUpsert(ctx context.Context, p ProviderInterface) error

	// Prompt operations
	PromptCreate(ctx context.Context, p PromptInterface) error
	PromptDeleteByID(ctx context.Context, id string) error
	PromptFindByID(ctx context.Context, id string) (PromptInterface, error)
	PromptFindVisibleByID(ctx context.Context, id string, userID string) (PromptInterface, error)
	PromptList(ctx context.Context) ([]PromptInterface, error)
	PromptListVisible(ctx context.Context, userID string) ([]PromptInterface, error)
	PromptSoftDeleteByID(ctx context.Context, id string) error
	PromptUpdate(ctx context.Context, p PromptInterface) error
	PromptUpsert(ctx context.Context, p PromptInterface) error

	// Chat message operations
	ChatMessageCreate(ctx context.Context, m ChatMessageInterface) error
	ChatMessageFindByID(ctx context.Context, id string) (ChatMessageInterface, error)
	ChatMessageList(ctx context.Context, q ChatMessageQuery) ([]ChatMessageInterface, int64, error)
	ChatMessageSoftDeleteByID(ctx context.Context, id string) error
	ChatMessageUpdate(ctx context.Context, m ChatMessageInterface) error

	// MCP operations
	McpCreate(ctx context.Context, mcp McpServerInterface) error
	McpFindByID(ctx context.Context, id string) (McpServerInterface, error)
	McpList(ctx context.Context) ([]McpServerInterface, error)
	McpSoftDeleteByID(ctx context.Context, id string) error
	McpUpdate(ctx context.Context, mcp McpServerInterface) error
	McpUpsert(ctx context.Context, mcp McpServerInterface) error
}
