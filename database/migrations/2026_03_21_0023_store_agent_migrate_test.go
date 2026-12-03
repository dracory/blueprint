package migrations

import "testing"

func TestStoreAgentMigrate_InterfaceMethods(t *testing.T) {
	migration := &StoreAgentMigrate{}

	// The signature is a deployed compatibility identifier and must stay
	// byte-for-byte "2026_03_21_0023_store_persona_migrate" even though the
	// struct uses agent terminology.
	if migration.Signature() != "2026_03_21_0023_store_persona_migrate" {
		t.Errorf("Expected signature '2026_03_21_0023_store_persona_migrate', got '%s'", migration.Signature())
	}

	if migration.Description() != "Run agent (persona) store MigrateUp to create SwiftAI tables" {
		t.Errorf("Expected description 'Run agent (persona) store MigrateUp to create SwiftAI tables', got '%s'", migration.Description())
	}
}

func TestStoreAgentMigrate_UpWithNilApp(t *testing.T) {
	migration := &StoreAgentMigrate{}
	err := migration.Up()
	if err == nil {
		t.Fatal("Expected error when app is nil")
	}
	if err.Error() != "app is nil" {
		t.Errorf("Expected error 'app is nil', got '%s'", err.Error())
	}
}

func TestStoreAgentMigrate_DownWithNilApp(t *testing.T) {
	migration := &StoreAgentMigrate{}
	defer func() {
		if r := recover(); r != nil {
			// Expected panic due to nil app
		} else {
			t.Error("Expected panic when app is nil")
		}
	}()
	_ = migration.Down()
}
