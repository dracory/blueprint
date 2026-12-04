package migrations_test

import (
	"context"
	"testing"

	"project/database/migrations"
	"project/internal/testutils"
)

// TestMigrateAllVaultEnabledIsIdempotent proves that with the vault store
// enabled the full migration chain — including the vault store migration and
// the blind-index migrations gated on user+vault — is additive and
// idempotent: running MigrateAll repeatedly over the same database succeeds
// and leaves the vault tables operational.
func TestMigrateAllVaultEnabledIsIdempotent(t *testing.T) {
	application := testutils.Setup(
		testutils.WithUserStore(true),
		testutils.WithVaultStore(true, "test-only-vault-key"),
	)
	defer application.Close()

	// testutils.Setup already ran MigrateAll once; two more runs must be
	// no-ops rather than errors for the migration chain to be safe to run on
	// every boot.
	for run := 1; run <= 2; run++ {
		if err := migrations.MigrateAll(application); err != nil {
			t.Fatalf("MigrateAll run %d with vault enabled: %v", run, err)
		}
	}

	// The vault store must be functional after repeated migration runs.
	token, err := application.GetVaultStore().TokenUpsert(
		context.Background(), "", "idempotency-probe", application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("vault TokenUpsert after repeated migrations: %v", err)
	}
	value, err := application.GetVaultStore().TokenRead(
		context.Background(), token, application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("vault TokenRead after repeated migrations: %v", err)
	}
	if value != "idempotency-probe" {
		t.Errorf("vault round-trip = %q, want %q", value, "idempotency-probe")
	}
}

// TestStoreMigrationsIncludeVault proves the vault store migration is
// registered when the vault store is enabled in config, so a production boot
// creates the vault tables automatically.
func TestStoreMigrationsIncludeVault(t *testing.T) {
	application := testutils.Setup(
		testutils.WithVaultStore(true, "test-only-vault-key"),
	)
	defer application.Close()

	if application.IsDisabledVaultStore() {
		t.Fatal("vault store must be initialized when enabled")
	}

	// If the vault migration had not run inside Setup, this read-write probe
	// would fail because the snv_vault_vault table would not exist.
	token, err := application.GetVaultStore().TokenUpsert(
		context.Background(), "", "registration-probe", application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("vault tables not migrated when store enabled: %v", err)
	}
	if token == "" {
		t.Error("expected non-empty vault token")
	}
}
