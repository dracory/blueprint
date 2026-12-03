package mcptools

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"project/internal/testutils"
	"project/pkg/agentstore"
)

func TestLoadServerCredentialsCustomAuthorizationWinsAndSecretsTracked(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	server := agentstore.NewMcpServer()
	server.SetBaseURL("http://example.test/mcp")
	if err := application.GetAgentStore().McpCreate(context.Background(), server); err != nil {
		t.Fatalf("create server: %v", err)
	}

	headersJSON, _ := json.Marshal(map[string]string{"authorization": "custom-secret"})
	headersToken, err := application.GetVaultStore().TokenUpsert(
		context.Background(), "", string(headersJSON), application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("store headers: %v", err)
	}
	apiToken, err := application.GetVaultStore().TokenUpsert(
		context.Background(), "", "api-secret", application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("store API key: %v", err)
	}
	server.SetHeadersToken(headersToken)
	server.SetAPIKeyToken(apiToken)

	credentials, err := LoadServerCredentials(context.Background(), application, server)
	if err != nil {
		t.Fatalf("LoadServerCredentials: %v", err)
	}
	if credentials.Headers["authorization"] != "custom-secret" {
		t.Errorf("custom authorization missing or overwritten: %#v", credentials.Headers)
	}
	if _, exists := credentials.Headers["Authorization"]; exists {
		t.Errorf("API key must not override case-insensitive custom Authorization: %#v", credentials.Headers)
	}

	message := RedactSecretValues("custom-secret and api-secret", credentials)
	if message == "custom-secret and api-secret" || message != "[redacted] and [redacted]" {
		t.Errorf("unexpected redaction result: %q", message)
	}
}

func TestLoadServerCredentialsVaultErrorsAreSafePublicMessages(t *testing.T) {
	application := testutils.Setup(testutils.WithAgentStore(true))
	server := agentstore.NewMcpServer()
	server.SetHeadersToken("token-without-vault")

	_, err := LoadServerCredentials(context.Background(), application, server)
	credentialError, ok := err.(*CredentialError)
	if !ok || credentialError.PublicMessage != "vault store is required" {
		t.Fatalf("error = %#v, want vault store is required", err)
	}
}

func TestRedactedErrorPreservesCancellationCauseWithoutChangingMessage(t *testing.T) {
	err := &RedactedError{Message: "safe public timeout", Err: context.DeadlineExceeded}
	if err.Error() != "safe public timeout" {
		t.Errorf("Error() = %q, want sanitized message", err.Error())
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Error("RedactedError does not preserve context deadline cause")
	}
}

func TestLoadServerCredentialsPartialResolutionValidHeaderBrokenAPIKey(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	ctx := context.Background()
	vaultKey := application.GetConfig().GetVaultStoreKey()

	headersJSON, _ := json.Marshal(map[string]string{"X-Custom-Auth": "valid-header-secret"})
	headersToken, err := application.GetVaultStore().TokenUpsert(ctx, "", string(headersJSON), vaultKey)
	if err != nil {
		t.Fatalf("store headers: %v", err)
	}

	server := agentstore.NewMcpServer()
	server.SetBaseURL("http://example.test/mcp")
	server.SetHeadersToken(headersToken)
	server.SetAPIKeyToken("missing-api-key-token")

	credentials, err := LoadServerCredentials(ctx, application, server)

	// The error is the v1-safe public API-key failure, but the resolvable
	// header material must survive in the partial credentials.
	credentialError, ok := err.(*CredentialError)
	if !ok || credentialError.PublicMessage != "failed to read api key" {
		t.Fatalf("error = %#v, want failed to read api key", err)
	}
	if credentials.Headers["X-Custom-Auth"] != "valid-header-secret" {
		t.Fatalf("valid header secret discarded with sibling failure: %#v", credentials.Headers)
	}
	found := false
	for _, secret := range credentials.Secrets {
		if secret == "valid-header-secret" {
			found = true
		}
	}
	if !found {
		t.Fatalf("header secret missing from partial credentials secrets: %#v", credentials.Secrets)
	}
}

func TestLoadServerCredentialsPartialResolutionBrokenHeadersValidAPIKey(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	ctx := context.Background()
	vaultKey := application.GetConfig().GetVaultStoreKey()

	apiToken, err := application.GetVaultStore().TokenUpsert(ctx, "", "valid-api-key-secret", vaultKey)
	if err != nil {
		t.Fatalf("store api key: %v", err)
	}

	server := agentstore.NewMcpServer()
	server.SetBaseURL("http://example.test/mcp")
	server.SetHeadersToken("missing-headers-token")
	server.SetAPIKeyToken(apiToken)

	credentials, err := LoadServerCredentials(ctx, application, server)

	// The error is the v1-safe public headers failure (first in v1 order),
	// but the resolvable API key material must survive, including the
	// derived Bearer authorization header.
	credentialError, ok := err.(*CredentialError)
	if !ok || credentialError.PublicMessage != "failed to read headers" {
		t.Fatalf("error = %#v, want failed to read headers", err)
	}
	if credentials.Headers["Authorization"] != "Bearer valid-api-key-secret" {
		t.Fatalf("valid api key authorization discarded with sibling failure: %#v", credentials.Headers)
	}
	found := false
	for _, secret := range credentials.Secrets {
		if secret == "valid-api-key-secret" {
			found = true
		}
	}
	if !found {
		t.Fatalf("api key missing from partial credentials secrets: %#v", credentials.Secrets)
	}
}

func TestLoadServerCredentialsBothBrokenReportsHeadersFirst(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	server := agentstore.NewMcpServer()
	server.SetBaseURL("http://example.test/mcp")
	server.SetHeadersToken("missing-headers-token")
	server.SetAPIKeyToken("missing-api-key-token")

	_, err := LoadServerCredentials(context.Background(), application, server)
	credentialError, ok := err.(*CredentialError)
	if !ok || credentialError.PublicMessage != "failed to read headers" {
		t.Fatalf("error = %#v, want first failure in v1 order (headers)", err)
	}
}
