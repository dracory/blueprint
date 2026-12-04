package mcptools

import (
	"context"
	"strings"
	"testing"

	"project/internal/testutils"
	"project/pkg/agentstore"
)

// TestLoadServerCredentialsWrongVaultKeyFailsClosed proves that when the
// configured vault key does not match the key a token was encrypted with,
// credential resolution fails closed with a safe public error and the error
// text never contains the secret value. AES-GCM decryption is authenticated,
// so a wrong key is a hard failure rather than silent garbage.
func TestLoadServerCredentialsWrongVaultKeyFailsClosed(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "correct-test-key"),
	)
	defer application.Close()

	ctx := context.Background()
	secretValue := "api-secret-never-leak-wrong-key"

	apiToken, err := application.GetVaultStore().TokenUpsert(
		ctx, "", secretValue, application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("store API key: %v", err)
	}

	server := agentstore.NewMcpServer()
	server.SetBaseURL("http://example.test/mcp")
	server.SetAPIKeyToken(apiToken)

	// Simulate the wrong-key operational scenario: the environment supplies a
	// key different from the one the tokens were written with.
	application.GetConfig().SetVaultStoreKey("wrong-test-key")

	credentials, err := LoadServerCredentials(ctx, application, server)
	if err == nil {
		t.Fatal("expected credential resolution to fail closed with the wrong vault key")
	}

	credentialError, ok := err.(*CredentialError)
	if !ok {
		t.Fatalf("error type = %T, want *CredentialError", err)
	}
	if credentialError.PublicMessage != "failed to read api key" {
		t.Errorf("PublicMessage = %q, want %q", credentialError.PublicMessage, "failed to read api key")
	}
	if strings.Contains(err.Error(), secretValue) || strings.Contains(credentialError.PublicMessage, secretValue) {
		t.Errorf("error must not contain the secret value: %q", err.Error())
	}
	for _, value := range credentials.Headers {
		if strings.Contains(value, secretValue) {
			t.Errorf("partial credentials must not contain the secret value: %#v", credentials.Headers)
		}
	}
}

// TestLoadServerCredentialsCorrectVaultKeyRoundTrip proves the happy path of
// the vault-enabled product configuration: a token written through the vault
// store resolves back to the exact secret with the configured key.
func TestLoadServerCredentialsCorrectVaultKeyRoundTrip(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "correct-test-key"),
	)
	defer application.Close()

	ctx := context.Background()
	secretValue := "roundtrip-api-secret"

	apiToken, err := application.GetVaultStore().TokenUpsert(
		ctx, "", secretValue, application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("store API key: %v", err)
	}

	server := agentstore.NewMcpServer()
	server.SetBaseURL("http://example.test/mcp")
	server.SetAPIKeyToken(apiToken)

	credentials, err := LoadServerCredentials(ctx, application, server)
	if err != nil {
		t.Fatalf("LoadServerCredentials with correct key: %v", err)
	}
	if credentials.Headers["Authorization"] != "Bearer "+secretValue {
		t.Errorf("Authorization header = %q, want bearer secret", credentials.Headers["Authorization"])
	}

	found := false
	for _, secret := range credentials.Secrets {
		if secret == secretValue {
			found = true
		}
	}
	if !found {
		t.Errorf("secret value must be tracked for redaction: %#v", credentials.Secrets)
	}
}

// TestLoadServerCredentialsMissingVaultKeyFailsClosed proves resolution fails
// closed with a safe public message when the vault store exists but no key is
// configured (for example a misconfigured test harness).
func TestLoadServerCredentialsMissingVaultKeyFailsClosed(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "correct-test-key"),
	)
	defer application.Close()

	application.GetConfig().SetVaultStoreKey("")

	server := agentstore.NewMcpServer()
	server.SetBaseURL("http://example.test/mcp")
	server.SetAPIKeyToken("some-token")

	_, err := LoadServerCredentials(context.Background(), application, server)
	credentialError, ok := err.(*CredentialError)
	if !ok || credentialError.PublicMessage != "vault store key is required" {
		t.Fatalf("error = %#v, want vault store key is required", err)
	}
}
