package migrations

import (
	"testing"
)

func TestSwiftaiPromptPersonaVisibilityMigrate_InterfaceMethods(t *testing.T) {
	migration := &SwiftaiPromptPersonaVisibilityMigrate{}

	if migration.Signature() != "2026_12_04_0001_swiftai_prompt_persona_visibility_migrate" {
		t.Errorf("unexpected signature: %s", migration.Signature())
	}
	if migration.Description() != "Add owner/global visibility columns to SwiftAI prompts and personas" {
		t.Errorf("unexpected description: %s", migration.Description())
	}
	if err := migration.Down(); err != nil {
		t.Errorf("expected Down no-op, got %v", err)
	}
}

func TestSwiftaiPromptPersonaVisibilityMigrate_ClassifiesExistingRowsGlobalAndIsIdempotent(t *testing.T) {
	a := newLegacyTestApp(t)

	statements := []string{
		`CREATE TABLE snv_swiftai_persona (
			id TEXT PRIMARY KEY, name TEXT, status TEXT, description TEXT,
			opening_message TEXT, model_id TEXT, prompt_id TEXT, mcp_server_ids TEXT,
			created_at TEXT, updated_at TEXT, soft_deleted_at TEXT)`,
		`CREATE TABLE snv_swiftai_prompt (
			id TEXT PRIMARY KEY, name TEXT, content TEXT, history TEXT,
			created_at TEXT, updated_at TEXT, soft_deleted_at TEXT)`,
		`INSERT INTO snv_swiftai_persona (id, name) VALUES ('persona1', 'Existing Persona')`,
		`INSERT INTO snv_swiftai_prompt (id, name) VALUES ('prompt1', 'Existing Prompt')`,
	}
	for _, statement := range statements {
		if _, err := a.GetDatabase().Exec(statement); err != nil {
			t.Fatalf("setup failed: %v", err)
		}
	}

	migration := &SwiftaiPromptPersonaVisibilityMigrate{}
	migration.SetSchema(a.GetNeatDatabase().Schema())

	if err := migration.Up(); err != nil {
		t.Fatalf("first Up() failed: %v", err)
	}

	for _, table := range []string{"snv_swiftai_persona", "snv_swiftai_prompt"} {
		for _, column := range []string{"owner_id", "is_global"} {
			if !a.GetNeatDatabase().Schema().HasColumn(table, column) {
				t.Fatalf("expected %s.%s to exist", table, column)
			}
		}
		var isGlobal string
		id := "persona1"
		if table == "snv_swiftai_prompt" {
			id = "prompt1"
		}
		if err := a.GetDatabase().QueryRow(
			"SELECT is_global FROM "+table+" WHERE id = ?", id,
		).Scan(&isGlobal); err != nil {
			t.Fatalf("failed to read %s: %v", table, err)
		}
		if isGlobal != "yes" {
			t.Errorf("expected existing %s row to be global yes, got %q", table, isGlobal)
		}
	}

	// A private row must remain private when the additive migration is repeated.
	for _, table := range []string{"snv_swiftai_persona", "snv_swiftai_prompt"} {
		if _, err := a.GetDatabase().Exec(
			"UPDATE " + table + " SET is_global = 'no', owner_id = 'user1'",
		); err != nil {
			t.Fatalf("failed to mark rows private: %v", err)
		}
	}
	if err := migration.Up(); err != nil {
		t.Fatalf("second Up() failed: %v", err)
	}
	for _, table := range []string{"snv_swiftai_persona", "snv_swiftai_prompt"} {
		var isGlobal, ownerID string
		if err := a.GetDatabase().QueryRow(
			"SELECT is_global, owner_id FROM "+table,
		).Scan(&isGlobal, &ownerID); err != nil {
			t.Fatalf("failed to reread %s: %v", table, err)
		}
		if isGlobal != "no" || ownerID != "user1" {
			t.Errorf("private row reclassified in %s: is_global=%q owner_id=%q", table, isGlobal, ownerID)
		}
	}
}
