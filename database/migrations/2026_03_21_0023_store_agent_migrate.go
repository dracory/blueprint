package migrations

import (
	"context"
	"errors"

	"project/internal/app"

	"github.com/dracory/neat/database/migrator"
)

var _ migrator.MigrationInterface = (*StoreAgentMigrate)(nil)

// StoreAgentMigrate creates the SwiftAI agent store tables via the store's
// own MigrateUp. The signature intentionally keeps the deployed
// "store_persona_migrate" wording: migration signatures are compatibility
// identifiers recorded in migration_tracker and must never be renamed.
type StoreAgentMigrate struct {
	migrator.BaseMigration
	app app.AppInterface
}

func (m *StoreAgentMigrate) Signature() string {
	return "2026_03_21_0023_store_persona_migrate"
}

func (m *StoreAgentMigrate) Description() string {
	return "Run agent (persona) store MigrateUp to create SwiftAI tables"
}

func (m *StoreAgentMigrate) Up() error {
	if m.app == nil {
		return errors.New("app is nil")
	}

	store := m.app.GetAgentStore()
	if store == nil {
		return errors.New("agent store is not initialized")
	}

	return store.MigrateUp(context.Background())
}

func (m *StoreAgentMigrate) Down() error {
	store := m.app.GetAgentStore()
	if store == nil {
		return errors.New("agent store is not initialized")
	}
	return store.MigrateDown(context.Background())
}
