package agentstore

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

// NewTestStore creates a new store with in-memory SQLite database for testing
func NewTestStore(t *testing.T, opts NewStoreOptions) StoreInterface {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}

	if opts.DB == nil {
		opts.DB = db
	}

	// Set default table names if not provided
	if opts.PersonaTableName == "" {
		opts.PersonaTableName = "personas"
	}
	if opts.ChatTableName == "" {
		opts.ChatTableName = "chats"
	}
	if opts.ChatMessageTableName == "" {
		opts.ChatMessageTableName = "chat_messages"
	}
	if opts.PromptTableName == "" {
		opts.PromptTableName = "prompts"
	}
	if opts.ModelTableName == "" {
		opts.ModelTableName = "models"
	}
	if opts.ProviderTableName == "" {
		opts.ProviderTableName = "providers"
	}
	if opts.McpTableName == "" {
		opts.McpTableName = "mcps"
	}
	if !opts.AutomigrateEnabled {
		opts.AutomigrateEnabled = true
	}

	st, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	return st
}
