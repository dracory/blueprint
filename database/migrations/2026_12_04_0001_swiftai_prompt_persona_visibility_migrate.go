package migrations

import (
	contractsschema "github.com/dracory/neat/contracts/database/schema"
	"github.com/dracory/neat/database/migrator"
)

var _ migrator.MigrationInterface = (*SwiftaiPromptPersonaVisibilityMigrate)(nil)

// SwiftaiPromptPersonaVisibilityMigrate adds prompt/persona ownership and
// global visibility metadata. Existing rows predate ownership and represent
// the deployed v1/shared catalog, so empty or NULL global markers are
// classified as global exactly once. Rows explicitly marked private ("no")
// are never reclassified, keeping the migration idempotent.
type SwiftaiPromptPersonaVisibilityMigrate struct {
	migrator.BaseMigration
}

func (m *SwiftaiPromptPersonaVisibilityMigrate) Signature() string {
	return "2026_12_04_0001_swiftai_prompt_persona_visibility_migrate"
}

func (m *SwiftaiPromptPersonaVisibilityMigrate) Description() string {
	return "Add owner/global visibility columns to SwiftAI prompts and personas"
}

func (m *SwiftaiPromptPersonaVisibilityMigrate) Up() error {
	for _, tableName := range []string{"snv_swiftai_persona", "snv_swiftai_prompt"} {
		if !m.GetSchema().HasTable(tableName) {
			continue
		}
		if !m.GetSchema().HasColumn(tableName, "owner_id") {
			if err := m.GetSchema().Table(tableName, func(table contractsschema.Blueprint) {
				table.String("owner_id", 64).Nullable()
			}); err != nil {
				return err
			}
		}
		if !m.GetSchema().HasColumn(tableName, "is_global") {
			if err := m.GetSchema().Table(tableName, func(table contractsschema.Blueprint) {
				table.String("is_global", 3).Nullable()
			}); err != nil {
				return err
			}
		}

		if _, err := m.GetSchema().Orm().Query().Table(tableName).
			WhereNull("is_global").
			Update("is_global", "yes"); err != nil {
			return err
		}
		if _, err := m.GetSchema().Orm().Query().Table(tableName).
			Where("is_global = ?", "").
			Update("is_global", "yes"); err != nil {
			return err
		}
	}
	return nil
}

func (m *SwiftaiPromptPersonaVisibilityMigrate) Down() error {
	// Intentionally a no-op. Dropping ownership columns after deployment could
	// destroy live authorization data; additive hardening migrations are not
	// rolled back automatically.
	return nil
}
