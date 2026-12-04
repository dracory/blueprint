package config

import (
	"strings"
	"testing"
)

// TestLoad_VaultStoreEnabledInProductConfig proves the SwiftAI product
// configuration enables the vault store (decision
// 2026_12_04_approve_swiftai_release_hardening_model): secret-bearing MCP
// operations must be functionally supported rather than fail-closed by
// default.
func TestLoad_VaultStoreEnabledInProductConfig(t *testing.T) {
	mustSetenv(t, KEY_APP_HOST, "localhost")
	mustSetenv(t, KEY_APP_PORT, "8080")
	mustSetenv(t, KEY_APP_ENVIRONMENT, "testing")
	mustSetenv(t, KEY_DB_DRIVER, "sqlite")
	mustSetenv(t, KEY_DB_DATABASE, ":memory:")
	mustSetenv(t, KEY_VAULT_STORE_KEY, "test-only-vault-key-not-production")
	defer cleanupEnv()

	cfg, err := NewFromEnv()
	if err != nil {
		t.Fatalf("NewFromEnv() failed: %v", err)
	}

	if !cfg.GetVaultStoreUsed() {
		t.Error("expected vault store to be enabled in the product configuration")
	}

	if cfg.GetVaultStoreKey() != "test-only-vault-key-not-production" {
		t.Errorf("expected vault store key to be loaded from env, got %q", cfg.GetVaultStoreKey())
	}
}

// TestLoad_VaultStoreKeyRequired proves startup fails closed when the vault
// store is enabled but VAULT_STORE_KEY is absent from the environment. The
// key must never be defaulted, because a default production credential would
// be committed to the repository.
func TestLoad_VaultStoreKeyRequired(t *testing.T) {
	mustSetenv(t, KEY_APP_HOST, "localhost")
	mustSetenv(t, KEY_APP_PORT, "8080")
	mustSetenv(t, KEY_APP_ENVIRONMENT, "testing")
	mustSetenv(t, KEY_DB_DRIVER, "sqlite")
	mustSetenv(t, KEY_DB_DATABASE, ":memory:")
	// Deliberately no KEY_VAULT_STORE_KEY.
	defer cleanupEnv()

	if !vaultStoreUsed {
		return // vault store disabled: nothing to require
	}

	_, err := NewFromEnv()
	if err == nil {
		t.Fatal("NewFromEnv() should fail when the vault store is enabled but VAULT_STORE_KEY is missing")
	}

	if !strings.Contains(err.Error(), KEY_VAULT_STORE_KEY) {
		t.Errorf("expected error to mention %s, got: %v", KEY_VAULT_STORE_KEY, err)
	}
}

// TestLoad_VaultStoreKeyRequiredWhenBlank proves a whitespace-only key does
// not satisfy the requirement; storesConfig trims the value before the
// RequireWhen check, so blank input must fail exactly like a missing key.
func TestLoad_VaultStoreKeyRequiredWhenBlank(t *testing.T) {
	mustSetenv(t, KEY_APP_HOST, "localhost")
	mustSetenv(t, KEY_APP_PORT, "8080")
	mustSetenv(t, KEY_APP_ENVIRONMENT, "testing")
	mustSetenv(t, KEY_DB_DRIVER, "sqlite")
	mustSetenv(t, KEY_DB_DATABASE, ":memory:")
	mustSetenv(t, KEY_VAULT_STORE_KEY, "")
	defer cleanupEnv()

	if !vaultStoreUsed {
		return // vault store disabled: nothing to require
	}

	_, err := NewFromEnv()
	if err == nil {
		t.Fatal("NewFromEnv() should fail when VAULT_STORE_KEY is blank")
	}

	if !strings.Contains(err.Error(), KEY_VAULT_STORE_KEY) {
		t.Errorf("expected error to mention %s, got: %v", KEY_VAULT_STORE_KEY, err)
	}
}
