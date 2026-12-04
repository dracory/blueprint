package agentstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/dracory/neat"
	contractsschema "github.com/dracory/neat/contracts/database/schema"
)

// Interfaces are defined in interfaces.go

// store is the unexported implementation that hides the database layer from consumers.
type store struct {
	db                   *neat.Database
	personaTableName     string
	chatTableName        string
	chatMessageTableName string
	promptTableName      string
	providerTableName    string
	modelTableName       string
	mcpTableName         string
	automigrateEnabled   bool
	debugEnabled         bool
	sqlLogger            *slog.Logger
}

// Ensure store implements StoreInterface
var _ StoreInterface = (*store)(nil)

// NewStoreOptions define options for creating a new agent store.
type NewStoreOptions struct {
	PersonaTableName     string
	ChatTableName        string
	ChatMessageTableName string
	PromptTableName      string
	ProviderTableName    string
	ModelTableName       string
	McpTableName         string
	DB                   *sql.DB
	DbDriverName         string
	AutomigrateEnabled   bool
	DebugEnabled         bool
}

// NewStore constructs a StoreInterface that uses the provided *sql.DB.
// The database driver is detected by neat from the DB handle; DbDriverName
// is retained for backwards compatibility but is no longer required.
func NewStore(opts NewStoreOptions) (StoreInterface, error) {
	if opts.DB == nil {
		return nil, errors.New("agent store: DB is required")
	}

	// Validate required table names
	requiredTables := []struct {
		name  string
		value string
	}{
		{"ChatTableName", opts.ChatTableName},
		{"ChatMessageTableName", opts.ChatMessageTableName},
		{"ModelTableName", opts.ModelTableName},
		{"PromptTableName", opts.PromptTableName},
		{"PersonaTableName", opts.PersonaTableName},
		{"ProviderTableName", opts.ProviderTableName},
		{"McpTableName", opts.McpTableName},
	}

	for _, table := range requiredTables {
		if strings.TrimSpace(table.value) == "" {
			return nil, fmt.Errorf("agent store: %s is required", table.name)
		}
	}

	neatDB, err := neat.NewFromSQLDB(opts.DB)
	if err != nil {
		return nil, err
	}

	s := &store{
		db:                   neatDB,
		personaTableName:     opts.PersonaTableName,
		chatTableName:        opts.ChatTableName,
		chatMessageTableName: opts.ChatMessageTableName,
		promptTableName:      opts.PromptTableName,
		providerTableName:    opts.ProviderTableName,
		modelTableName:       opts.ModelTableName,
		mcpTableName:         opts.McpTableName,
		automigrateEnabled:   opts.AutomigrateEnabled,
		debugEnabled:         opts.DebugEnabled,
	}

	if strings.TrimSpace(s.personaTableName) == "" {
		s.personaTableName = "personas"
	}

	if strings.TrimSpace(s.providerTableName) == "" {
		s.providerTableName = "providers"
	}

	if strings.TrimSpace(s.promptTableName) == "" {
		s.promptTableName = "prompts"
	}

	if s.automigrateEnabled {
		if err := s.MigrateUp(context.Background()); err != nil {
			return nil, err
		}
	}

	return s, nil
}

// MigrateUp creates or updates database tables to match the current schema
func (s *store) MigrateUp(ctx context.Context, tx ...*sql.Tx) error {
	if err := s.personaTableCreate(); err != nil {
		return err
	}
	if err := s.chatTableCreate(); err != nil {
		return err
	}
	if err := s.chatMessageTableCreate(); err != nil {
		return err
	}
	if err := s.modelTableCreate(); err != nil {
		return err
	}
	if err := s.providerTableCreate(); err != nil {
		return err
	}
	if err := s.promptTableCreate(); err != nil {
		return err
	}
	if err := s.mcpTableCreate(); err != nil {
		return err
	}
	if err := s.migration001McpTableRenameTitleToName(); err != nil {
		return err
	}
	if err := s.migration002PromptPersonaOwnership(); err != nil {
		return err
	}
	return nil
}

// MigrateDown drops the agent store tables
func (s *store) MigrateDown(ctx context.Context, tx ...*sql.Tx) error {
	_ = s.db.Schema().DropIfExists(s.personaTableName)
	_ = s.db.Schema().DropIfExists(s.chatTableName)
	_ = s.db.Schema().DropIfExists(s.chatMessageTableName)
	_ = s.db.Schema().DropIfExists(s.modelTableName)
	_ = s.db.Schema().DropIfExists(s.providerTableName)
	_ = s.db.Schema().DropIfExists(s.promptTableName)
	_ = s.db.Schema().DropIfExists(s.mcpTableName)
	return nil
}

func (s *store) personaTableCreate() error {
	if s.db.Schema().HasTable(s.personaTableName) {
		return nil
	}
	return s.db.Schema().Create(s.personaTableName, func(table contractsschema.Blueprint) {
		table.String(FIELD_ID, 64)
		table.Primary(FIELD_ID)
		table.String(FIELD_NAME, 255).Nullable()
		table.String(FIELD_STATUS, 64).Nullable()
		table.Text(FIELD_DESCRIPTION).Nullable()
		table.String(FIELD_OWNER_ID, 64).Nullable()
		table.String(FIELD_IS_GLOBAL, 3).Nullable()
		table.Text("opening_message").Nullable()
		table.String("model_id", 64).Nullable()
		table.String("prompt_id", 64).Nullable()
		table.Text("mcp_server_ids").Nullable()
		table.DateTime(FIELD_CREATED_AT).Nullable()
		table.DateTime(FIELD_UPDATED_AT).Nullable()
		table.DateTime(FIELD_SOFT_DELETED_AT).Nullable()
	})
}

func (s *store) chatTableCreate() error {
	if s.db.Schema().HasTable(s.chatTableName) {
		return nil
	}
	return s.db.Schema().Create(s.chatTableName, func(table contractsschema.Blueprint) {
		table.String(FIELD_ID, 64)
		table.Primary(FIELD_ID)
		table.String("owner_id", 64).Nullable()
		table.String("agent_id", 64).Nullable()
		table.String("title", 255).Nullable()
		table.String(FIELD_STATUS, 64).Nullable()
		table.DateTime(FIELD_CREATED_AT).Nullable()
		table.DateTime(FIELD_UPDATED_AT).Nullable()
		table.DateTime(FIELD_SOFT_DELETED_AT).Nullable()
	})
}

func (s *store) chatMessageTableCreate() error {
	if s.db.Schema().HasTable(s.chatMessageTableName) {
		return nil
	}
	return s.db.Schema().Create(s.chatMessageTableName, func(table contractsschema.Blueprint) {
		table.String(FIELD_ID, 64)
		table.Primary(FIELD_ID)
		table.String("chat_id", 64).Nullable()
		table.String("owner_id", 64).Nullable()
		table.String("role", 32).Nullable()
		table.Text("content").Nullable()
		table.String(FIELD_STATUS, 64).Nullable()
		table.Text("metadata").Nullable()
		table.DateTime(FIELD_CREATED_AT).Nullable()
		table.DateTime(FIELD_UPDATED_AT).Nullable()
		table.DateTime(FIELD_SOFT_DELETED_AT).Nullable()
	})
}

func (s *store) modelTableCreate() error {
	if s.db.Schema().HasTable(s.modelTableName) {
		return nil
	}
	return s.db.Schema().Create(s.modelTableName, func(table contractsschema.Blueprint) {
		table.String(FIELD_ID, 64)
		table.Primary(FIELD_ID)
		table.String(FIELD_NAME, 255).Nullable()
		table.String(FIELD_DESCRIPTION, 1024).Nullable()
		table.String("provider_id", 128).Nullable()
		table.String(FIELD_PROVIDER_MODEL_KEY, 128).Nullable()
		table.Text("input_modalities").Nullable()
		table.Text("output_modalities").Nullable()
		table.Decimal("input_price").Nullable()
		table.Decimal("output_price").Nullable()
		table.BigInteger("context").Nullable()
		table.String(FIELD_STATUS, 64).Nullable()
		table.Text("metadata").Nullable()
		table.String("source", 128).Nullable()
		table.DateTime(FIELD_CREATED_AT).Nullable()
		table.DateTime(FIELD_UPDATED_AT).Nullable()
		table.DateTime(FIELD_SOFT_DELETED_AT).Nullable()
	})
}

func (s *store) providerTableCreate() error {
	if s.db.Schema().HasTable(s.providerTableName) {
		return nil
	}
	return s.db.Schema().Create(s.providerTableName, func(table contractsschema.Blueprint) {
		table.String(FIELD_ID, 64)
		table.Primary(FIELD_ID)
		table.String(FIELD_NAME, 255).Nullable()
		table.String(FIELD_DESCRIPTION, 1024).Nullable()
		table.String("api_url", 512).Nullable()
		table.String(FIELD_API_KEY, 512).Nullable()
		table.String(FIELD_STATUS, 64).Nullable()
		table.DateTime(FIELD_CREATED_AT).Nullable()
		table.DateTime(FIELD_UPDATED_AT).Nullable()
		table.DateTime(FIELD_SOFT_DELETED_AT).Nullable()
	})
}

func (s *store) promptTableCreate() error {
	if s.db.Schema().HasTable(s.promptTableName) {
		return nil
	}
	return s.db.Schema().Create(s.promptTableName, func(table contractsschema.Blueprint) {
		table.String(FIELD_ID, 64)
		table.Primary(FIELD_ID)
		table.String(FIELD_NAME, 255).Nullable()
		table.Text("content").Nullable()
		table.String(FIELD_OWNER_ID, 64).Nullable()
		table.String(FIELD_IS_GLOBAL, 3).Nullable()
		table.Text("history").Nullable()
		table.DateTime(FIELD_CREATED_AT).Nullable()
		table.DateTime(FIELD_UPDATED_AT).Nullable()
		table.DateTime(FIELD_SOFT_DELETED_AT).Nullable()
	})
}

func (s *store) mcpTableCreate() error {
	if s.db.Schema().HasTable(s.mcpTableName) {
		return nil
	}
	return s.db.Schema().Create(s.mcpTableName, func(table contractsschema.Blueprint) {
		table.String(FIELD_ID, 64)
		table.Primary(FIELD_ID)
		table.String("key", 128).Nullable()
		table.String(FIELD_NAME, 255).Nullable()
		table.Text(FIELD_DESCRIPTION).Nullable()
		table.String(FIELD_TRANSPORT, 64).Nullable()
		table.String("base_url", 1024).Nullable()
		table.String("headers_token", 255).Nullable()
		table.String("api_key_token", 255).Nullable()
		table.String("enabled", 3).Nullable()
		table.DateTime(FIELD_CREATED_AT).Nullable()
		table.DateTime(FIELD_UPDATED_AT).Nullable()
		table.DateTime(FIELD_SOFT_DELETED_AT).Nullable()
	})
}

// migration001McpTableRenameTitleToName renames the legacy "title" column to
// "name" on the MCP table for databases created before the rename.
func (s *store) migration001McpTableRenameTitleToName() error {
	if !s.db.Schema().HasTable(s.mcpTableName) {
		return nil
	}
	if s.db.Schema().HasColumn(s.mcpTableName, "title") &&
		!s.db.Schema().HasColumn(s.mcpTableName, FIELD_NAME) {
		return s.db.Schema().RenameColumn(s.mcpTableName, "title", FIELD_NAME)
	}
	return nil
}

// migration002PromptPersonaOwnership adds the additive ownership/global
// visibility columns to prompt and persona tables. Rows that predate the
// columns have no owner mapping in the deployed v1/shared data model, so the
// compatible classification is global; only rows explicitly marked no are
// private. The migration is idempotent and never reclassifies private rows.
func (s *store) migration002PromptPersonaOwnership() error {
	for _, tableName := range []string{s.personaTableName, s.promptTableName} {
		if !s.db.Schema().HasTable(tableName) {
			continue
		}
		if !s.db.Schema().HasColumn(tableName, FIELD_OWNER_ID) {
			if err := s.db.Schema().Table(tableName, func(table contractsschema.Blueprint) {
				table.String(FIELD_OWNER_ID, 64).Nullable()
			}); err != nil {
				return err
			}
		}
		if !s.db.Schema().HasColumn(tableName, FIELD_IS_GLOBAL) {
			if err := s.db.Schema().Table(tableName, func(table contractsschema.Blueprint) {
				table.String(FIELD_IS_GLOBAL, 3).Nullable()
			}); err != nil {
				return err
			}
		}

		if _, err := s.db.Query().Table(tableName).
			WhereNull(FIELD_IS_GLOBAL).
			Update(FIELD_IS_GLOBAL, YES); err != nil {
			return err
		}
		if _, err := s.db.Query().Table(tableName).
			Where(FIELD_IS_GLOBAL+" = ?", "").
			Update(FIELD_IS_GLOBAL, YES); err != nil {
			return err
		}
	}
	return nil
}

// EnableDebug enables or disables SQL debug logging
func (s *store) EnableDebug(debug bool) {
	s.debugEnabled = debug
	if s.debugEnabled {
		if s.sqlLogger == nil {
			s.sqlLogger = slog.Default()
		}
		s.db.EnableDebug()
	} else {
		s.db.DisableDebug()
	}
}

// DB returns the underlying *sql.DB
func (s *store) DB() *sql.DB {
	db, _ := s.db.DB()
	return db
}
