package migrations

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"

	"project/internal/app"
	"project/internal/config"

	_ "modernc.org/sqlite"
)

var legacyTestDBCounter atomic.Int64

func TestSwiftaiLegacyTablesMigrate_InterfaceMethods(t *testing.T) {
	migration := &SwiftaiLegacyTablesMigrate{}

	// The signature is a deployed compatibility identifier and must not change.
	if migration.Signature() != "2026_09_18_0001_swiftai_legacy_tables_migrate" {
		t.Errorf("Expected signature '2026_09_18_0001_swiftai_legacy_tables_migrate', got '%s'", migration.Signature())
	}

	if migration.Description() != "Copy legacy snv_agents_*/snv_chat_* data into the snv_swiftai_* tables" {
		t.Errorf("Unexpected description: '%s'", migration.Description())
	}
}

func TestSwiftaiLegacyTablesMigrate_UpWithNilApp(t *testing.T) {
	migration := &SwiftaiLegacyTablesMigrate{}
	err := migration.Up()
	if err == nil {
		t.Fatal("Expected error when app is nil")
	}
	if err.Error() != "app is nil" {
		t.Errorf("Expected error 'app is nil', got '%s'", err.Error())
	}
}

func TestSwiftaiLegacyTablesMigrate_DownIsNoOp(t *testing.T) {
	migration := &SwiftaiLegacyTablesMigrate{}
	if err := migration.Down(); err != nil {
		t.Errorf("Expected Down to be a no-op, got error: %v", err)
	}
}

// newLegacyTestApp builds an app on a unique in-memory SQLite database with
// the agent store enabled, without running the migration framework.
func newLegacyTestApp(t *testing.T) app.AppInterface {
	t.Helper()

	cfg := config.New()
	cfg.SetAppEnv("testing")
	cfg.SetAppDebug(true)
	cfg.SetDatabaseDriver("sqlite")
	cfg.SetDatabaseHost("")
	cfg.SetDatabasePort("")
	cfg.SetDatabaseUsername("")
	cfg.SetDatabasePassword("")
	cfg.SetDatabaseName(fmt.Sprintf("file:legacy_test_%d?mode=memory&cache=shared", legacyTestDBCounter.Add(1)))
	cfg.SetAgentStoreUsed(true)

	a, err := app.New(cfg)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	return a
}

func legacyTablesCreate(t *testing.T, a app.AppInterface) {
	t.Helper()

	statements := []string{
		`CREATE TABLE snv_agents_provider (
			id TEXT PRIMARY KEY, name TEXT, description TEXT, api_url TEXT, api_key TEXT,
			status TEXT, created_at TEXT, updated_at TEXT, soft_deleted_at TEXT)`,
		`CREATE TABLE snv_agents_model (
			id TEXT PRIMARY KEY, name TEXT, description TEXT, provider_id TEXT, provider_model_key TEXT,
			input_modalities TEXT, output_modalities TEXT, input_price REAL, output_price REAL,
			context INTEGER, status TEXT, metadata TEXT, source TEXT,
			created_at TEXT, updated_at TEXT, soft_deleted_at TEXT)`,
		`CREATE TABLE snv_agents_agent (
			id TEXT PRIMARY KEY, name TEXT, status TEXT, description TEXT,
			system_prompt TEXT, user_prompt TEXT, model_id TEXT,
			created_at TEXT, updated_at TEXT, soft_deleted_at TEXT)`,
		`CREATE TABLE snv_chat_chats (
			id TEXT PRIMARY KEY, owner_id TEXT, agent_id TEXT, title TEXT, status TEXT,
			created_at TEXT, updated_at TEXT, soft_deleted_at TEXT)`,
		`CREATE TABLE snv_chat_messages (
			id TEXT PRIMARY KEY, chat_id TEXT, owner_id TEXT, role TEXT, content TEXT,
			status TEXT, created_at TEXT, updated_at TEXT, soft_deleted_at TEXT)`,
	}

	for _, stmt := range statements {
		if _, err := a.GetDatabase().Exec(stmt); err != nil {
			t.Fatalf("failed to create legacy table: %v", err)
		}
	}

	inserts := []string{
		`INSERT INTO snv_agents_provider (id, name, status) VALUES ('prov1', 'Provider One', 'active')`,
		`INSERT INTO snv_agents_model (id, name, provider_id, status) VALUES ('model1', 'Model One', 'prov1', 'active')`,
		`INSERT INTO snv_agents_agent (id, name, status, description, system_prompt, user_prompt, model_id)
			VALUES ('agent1', 'Agent One', 'active', 'desc', 'be helpful', 'hello user', 'model1')`,
		`INSERT INTO snv_chat_chats (id, owner_id, agent_id, title, status) VALUES ('chat1', 'user1', 'agent1', 'Chat One', 'active')`,
		`INSERT INTO snv_chat_messages (id, chat_id, owner_id, role, content, status) VALUES ('msg1', 'chat1', 'user1', 'user', 'hi', 'active')`,
	}

	for _, stmt := range inserts {
		if _, err := a.GetDatabase().Exec(stmt); err != nil {
			t.Fatalf("failed to insert legacy row: %v", err)
		}
	}
}

func countRows(t *testing.T, a app.AppInterface, table string) int {
	t.Helper()
	var count int
	if err := a.GetDatabase().QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil {
		t.Fatalf("failed to count rows in %s: %v", table, err)
	}
	return count
}

func TestSwiftaiLegacyTablesMigrate_CopiesAndIsIdempotent(t *testing.T) {
	a := newLegacyTestApp(t)

	// Create the target snv_swiftai_* tables via the store itself.
	if err := a.GetAgentStore().MigrateUp(context.Background()); err != nil {
		t.Fatalf("failed to migrate agent store: %v", err)
	}

	legacyTablesCreate(t, a)

	migration := &SwiftaiLegacyTablesMigrate{app: a}
	migration.SetSchema(a.GetNeatDatabase().Schema())

	if err := migration.Up(); err != nil {
		t.Fatalf("first Up() failed: %v", err)
	}

	// Verify the copy.
	if got := countRows(t, a, "snv_swiftai_provider"); got != 1 {
		t.Errorf("expected 1 provider row, got %d", got)
	}
	if got := countRows(t, a, "snv_swiftai_model"); got != 1 {
		t.Errorf("expected 1 model row, got %d", got)
	}
	if got := countRows(t, a, "snv_swiftai_prompt"); got != 1 {
		t.Errorf("expected 1 prompt row, got %d", got)
	}
	if got := countRows(t, a, "snv_swiftai_persona"); got != 1 {
		t.Errorf("expected 1 persona row, got %d", got)
	}
	if got := countRows(t, a, "snv_swiftai_chat"); got != 1 {
		t.Errorf("expected 1 chat row, got %d", got)
	}
	if got := countRows(t, a, "snv_swiftai_chat_message"); got != 1 {
		t.Errorf("expected 1 chat message row, got %d", got)
	}

	// Verify the agent -> prompt/persona mapping.
	var content, history string
	err := a.GetDatabase().QueryRow("SELECT content, history FROM snv_swiftai_prompt WHERE id = 'agent1'").
		Scan(&content, &history)
	if err != nil {
		t.Fatalf("failed to read copied prompt: %v", err)
	}
	if content != "be helpful" {
		t.Errorf("expected prompt content 'be helpful', got '%s'", content)
	}
	if history != "hello user" {
		t.Errorf("expected prompt history 'hello user', got '%s'", history)
	}

	var modelID, promptID string
	err = a.GetDatabase().QueryRow("SELECT model_id, prompt_id FROM snv_swiftai_persona WHERE id = 'agent1'").
		Scan(&modelID, &promptID)
	if err != nil {
		t.Fatalf("failed to read copied persona: %v", err)
	}
	if modelID != "model1" {
		t.Errorf("expected persona model_id 'model1', got '%s'", modelID)
	}
	if promptID != "agent1" {
		t.Errorf("expected persona prompt_id 'agent1', got '%s'", promptID)
	}

	// Second run must not duplicate existing IDs.
	if err := migration.Up(); err != nil {
		t.Fatalf("second Up() failed: %v", err)
	}

	for table, want := range map[string]int{
		"snv_swiftai_provider":     1,
		"snv_swiftai_model":        1,
		"snv_swiftai_prompt":       1,
		"snv_swiftai_persona":      1,
		"snv_swiftai_chat":         1,
		"snv_swiftai_chat_message": 1,
	} {
		if got := countRows(t, a, table); got != want {
			t.Errorf("after second run expected %d rows in %s, got %d", want, table, got)
		}
	}

	// Legacy tables must be preserved as backup.
	for _, legacy := range []string{
		"snv_agents_provider", "snv_agents_model", "snv_agents_agent",
		"snv_chat_chats", "snv_chat_messages",
	} {
		if !a.GetNeatDatabase().Schema().HasTable(legacy) {
			t.Errorf("expected legacy table %s to be preserved", legacy)
		}
	}
}

func TestSwiftaiLegacyTablesMigrate_NoLegacyTablesIsNoOp(t *testing.T) {
	a := newLegacyTestApp(t)

	if err := a.GetAgentStore().MigrateUp(context.Background()); err != nil {
		t.Fatalf("failed to migrate agent store: %v", err)
	}

	migration := &SwiftaiLegacyTablesMigrate{app: a}
	migration.SetSchema(a.GetNeatDatabase().Schema())

	// Fresh install: no legacy tables exist, so Up must succeed without copying.
	if err := migration.Up(); err != nil {
		t.Fatalf("expected no error without legacy tables, got: %v", err)
	}

	if got := countRows(t, a, "snv_swiftai_persona"); got != 0 {
		t.Errorf("expected 0 persona rows, got %d", got)
	}
}
