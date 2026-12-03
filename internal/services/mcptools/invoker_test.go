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
