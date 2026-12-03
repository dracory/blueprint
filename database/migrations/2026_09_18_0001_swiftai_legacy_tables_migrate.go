package migrations

import (
	"fmt"
	"project/internal/app"

	neatdatabase "github.com/dracory/neat/database"
	"github.com/dracory/neat/database/migrator"
)

var _ migrator.MigrationInterface = (*SwiftaiLegacyTablesMigrate)(nil)

// SwiftaiLegacyTablesMigrate copies data from the legacy agent/chat table names
// (snv_agents_*, snv_chat_*) into the renamed snv_swiftai_* tables created by
// StoreAgentMigrate. It is idempotent: rows already present in the target
// table are skipped. Legacy tables are left in place as a backup; they can be
// dropped manually once the copy is verified.
//
// Column mapping notes:
//   - snv_agents_agent.system_prompt -> snv_swiftai_prompt.content (one prompt row
//     per agent, sharing the agent's ID)
//   - snv_agents_agent.user_prompt   -> snv_swiftai_prompt.history
//   - snv_agents_agent.model_id      -> snv_swiftai_persona.model_id and
//     snv_swiftai_persona.prompt_id points at the created prompt
//
// Rows are filtered to columns that exist in the target table, so legacy
// columns unknown to the current schema are skipped instead of failing.
type SwiftaiLegacyTablesMigrate struct {
	migrator.BaseMigration
	app app.AppInterface
}

func (m *SwiftaiLegacyTablesMigrate) Signature() string {
	return "2026_09_18_0001_swiftai_legacy_tables_migrate"
}

func (m *SwiftaiLegacyTablesMigrate) Description() string {
	return "Copy legacy snv_agents_*/snv_chat_* data into the snv_swiftai_* tables"
}

func (m *SwiftaiLegacyTablesMigrate) Up() error {
	if m.app == nil {
		return fmt.Errorf("app is nil")
	}

	neatDB := m.app.GetNeatDatabase()
	if neatDB == nil {
		return fmt.Errorf("neat database is nil")
	}

	// Providers: identical column layout, only the table name changed.
	err := m.copyRows(neatDB, "snv_agents_provider", "snv_swiftai_provider",
		func(row map[string]any) map[string]any { return row })
	if err != nil {
		return err
	}

	// Models: shared columns copied; columns unknown to the target are skipped.
	err = m.copyRows(neatDB, "snv_agents_model", "snv_swiftai_model",
		func(row map[string]any) map[string]any { return row })
	if err != nil {
		return err
	}

	// Agents: each legacy agent becomes a prompt row (system_prompt -> content,
	// user_prompt -> history) plus a persona referencing it.
	err = m.copyRows(neatDB, "snv_agents_agent", "snv_swiftai_prompt",
		func(row map[string]any) map[string]any {
			return map[string]any{
				"id":              row["id"],
				"name":            row["name"],
				"content":         row["system_prompt"],
				"history":         row["user_prompt"],
				"created_at":      row["created_at"],
				"updated_at":      row["updated_at"],
				"soft_deleted_at": row["soft_deleted_at"],
			}
		})
	if err != nil {
		return err
	}
	err = m.copyRows(neatDB, "snv_agents_agent", "snv_swiftai_persona",
		func(row map[string]any) map[string]any {
			return map[string]any{
				"id":              row["id"],
				"name":            row["name"],
				"status":          row["status"],
				"description":     row["description"],
				"model_id":        row["model_id"],
				"prompt_id":       row["id"],
				"created_at":      row["created_at"],
				"updated_at":      row["updated_at"],
				"soft_deleted_at": row["soft_deleted_at"],
			}
		})
	if err != nil {
		return err
	}

	// Chats and messages: column names unchanged.
	if err := m.copyRows(neatDB, "snv_chat_chats", "snv_swiftai_chat",
		func(row map[string]any) map[string]any { return row }); err != nil {
		return err
	}
	if err := m.copyRows(neatDB, "snv_chat_messages", "snv_swiftai_chat_message",
		func(row map[string]any) map[string]any { return row }); err != nil {
		return err
	}

	return nil
}

func (m *SwiftaiLegacyTablesMigrate) Down() error {
	// Intentionally a no-op: the copied rows in snv_swiftai_* are indistinguishable
	// from rows created later, and removing them could delete live data.
	return nil
}

// hasBothTables reports whether both the legacy source and the new target
// table exist. The copy is skipped for fresh installs where the legacy tables
// were never created.
func (m *SwiftaiLegacyTablesMigrate) hasBothTables(legacy, target string) bool {
	schema := m.GetSchema()
	return schema.HasTable(legacy) && schema.HasTable(target)
}

// filterToTargetColumns drops keys that do not exist as columns in the target
// table, so legacy-only columns are skipped rather than failing the insert.
func (m *SwiftaiLegacyTablesMigrate) filterToTargetColumns(target string, row map[string]any) map[string]any {
	schema := m.GetSchema()
	filtered := map[string]any{}
	for key, value := range row {
		if schema.HasColumn(target, key) {
			filtered[key] = value
		}
	}
	return filtered
}

// copyRows copies rows from the legacy table to the target table, mapping each
// row through mapRow and skipping rows whose id is already present in the
// target table.
func (m *SwiftaiLegacyTablesMigrate) copyRows(
	neatDB *neatdatabase.Database,
	legacy string,
	target string,
	mapRow func(map[string]any) map[string]any,
) error {
	if !m.hasBothTables(legacy, target) {
		return nil
	}

	var rows []map[string]any
	if err := neatDB.Query().Table(legacy).Get(&rows); err != nil {
		return fmt.Errorf("failed to read %s: %w", legacy, err)
	}

	for _, row := range rows {
		var existing []map[string]any
		if err := neatDB.Query().Table(target).
			Where("id = ?", row["id"]).
			Limit(1).
			Get(&existing); err != nil {
			return fmt.Errorf("failed to check %s: %w", target, err)
		}
		if len(existing) > 0 {
			continue
		}
		mapped := m.filterToTargetColumns(target, mapRow(row))
		if err := neatDB.Query().Table(target).Create(mapped); err != nil {
			return fmt.Errorf("failed to copy %s to %s (id=%v): %w",
				legacy, target, row["id"], err)
		}
	}

	return nil
}
