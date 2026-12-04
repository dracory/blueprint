package mcp

import (
	"context"
	"strings"
	"testing"

	"project/internal/testutils"
)

// TestMcpCreateStoresApiKeyAsVaultToken proves the vault-enabled write path:
// the plaintext API key is stored exclusively inside the vault as an
// encrypted token, the agent store row only carries the token reference, the
// secret round-trips with the configured key, and neither the API response
// nor the stored row contains the plaintext secret.
func TestMcpCreateStoresApiKeyAsVaultToken(t *testing.T) {
	application := setupMcpTestApp()
	defer application.Close()
	token := seedMcpAuthToken(t, application, true)

	apiSecret := "create-secret-never-leak"
	headerSecret := "create-header-secret-never-leak"
	body := `{
		"name":"vault proof server",
		"transport":"http",
		"base_url":"http://example.test/mcp",
		"headers":{"X-Custom-Auth":"` + headerSecret + `"},
		"api_key":"` + apiSecret + `"
	}`
	res := callMcpEndpoint(application, "/api/mcp-create", token, body)
	if strings.Contains(res.Body.String(), apiSecret) || strings.Contains(res.Body.String(), headerSecret) {
		t.Fatal("create response leaked plaintext secrets")
	}
	response := decodeMcpResponse(t, res.Body.String())
	if response.Status != "success" {
		t.Fatalf("create failed: %s", res.Body.String())
	}
	created := mcpFromResponse(t, response)
	serverID, _ := created["id"].(string)
	if serverID == "" {
		t.Fatal("created server ID is empty")
	}

	stored, err := application.GetAgentStore().McpFindByID(context.Background(), serverID)
	if err != nil || stored == nil {
		t.Fatalf("stored server lookup = (%v, %v)", stored, err)
	}
	if stored.GetAPIKeyToken() == "" || stored.GetHeadersToken() == "" {
		t.Fatal("expected vault token references to be stored")
	}
	if strings.Contains(stored.GetAPIKeyToken(), apiSecret) || strings.Contains(stored.GetHeadersToken(), headerSecret) {
		t.Error("stored tokens must be opaque references, not plaintext secrets")
	}

	// The vault round-trip must recover the exact secrets with the configured
	// key; this is what makes secret-bearing MCP tool invocation functional.
	apiValue, err := application.GetVaultStore().TokenRead(
		context.Background(), stored.GetAPIKeyToken(), application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("vault TokenRead for api key: %v", err)
	}
	if apiValue != apiSecret {
		t.Errorf("vault round-trip api key = %q, want the original secret", apiValue)
	}
	headersValue, err := application.GetVaultStore().TokenRead(
		context.Background(), stored.GetHeadersToken(), application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("vault TokenRead for headers: %v", err)
	}
	if !strings.Contains(headersValue, headerSecret) {
		t.Errorf("vault round-trip headers missing original secret: %q", headersValue)
	}
}

// TestMcpCreateFailsClosedWithoutVaultStore proves that when the vault store
// is absent the secret-bearing create path refuses the write with the safe
// public v1 error instead of persisting credentials anywhere, and the error
// never echoes the submitted secret.
func TestMcpCreateFailsClosedWithoutVaultStore(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	defer application.Close()
	token := seedMcpAuthToken(t, application, true)

	apiSecret := "novault-secret-never-leak"
	res := callMcpEndpoint(application, "/api/mcp-create", token,
		`{"name":"x","base_url":"http://example.test/mcp","api_key":"`+apiSecret+`"}`)
	if strings.Contains(res.Body.String(), apiSecret) {
		t.Fatal("error response leaked the submitted secret")
	}
	response := decodeMcpResponse(t, res.Body.String())
	if response.Status != "error" || response.Message != "vault store is required for api key" {
		t.Errorf("response = (%q, %q), want vault-required error", response.Status, response.Message)
	}
}

// TestMcpCreateFailsClosedWithoutVaultKey proves that a missing vault key
// fails closed even when the vault store itself is initialized.
func TestMcpCreateFailsClosedWithoutVaultKey(t *testing.T) {
	application := setupMcpTestApp()
	defer application.Close()
	application.GetConfig().SetVaultStoreKey("")
	token := seedMcpAuthToken(t, application, true)

	apiSecret := "nokey-secret-never-leak"
	res := callMcpEndpoint(application, "/api/mcp-create", token,
		`{"name":"x","base_url":"http://example.test/mcp","api_key":"`+apiSecret+`"}`)
	if strings.Contains(res.Body.String(), apiSecret) {
		t.Fatal("error response leaked the submitted secret")
	}
	response := decodeMcpResponse(t, res.Body.String())
	if response.Status != "error" || response.Message != "vault store key is required for api key" {
		t.Errorf("response = (%q, %q), want vault-key-required error", response.Status, response.Message)
	}
}

// TestMcpToolListFailsClosedWithWrongVaultKey proves tool invocation fails
// closed with a safe public error when the environment key does not match the
// key the credentials were written with, and that the error never contains
// the plaintext secret.
func TestMcpToolListFailsClosedWithWrongVaultKey(t *testing.T) {
	application := setupMcpTestApp()
	defer application.Close()
	token := seedMcpAuthToken(t, application, true)

	apiSecret := "wrongkey-secret-never-leak"
	server := createMcpServerRecord(t, application, "http://example.test/mcp", true)
	storeSecretForServer(t, application, server, apiSecret)

	// Simulate key loss/rotation: the configured key no longer matches the
	// key the token was encrypted with.
	application.GetConfig().SetVaultStoreKey("wrong-test-key")

	res := callMcpEndpoint(application, "/api/mcp-tool-list", token, `{}`)
	if strings.Contains(res.Body.String(), apiSecret) {
		t.Fatal("error response leaked the plaintext secret")
	}
	response := decodeMcpResponse(t, res.Body.String())
	if response.Status != "error" {
		t.Fatalf("expected fail-closed error, got: %s", res.Body.String())
	}
	if !strings.Contains(response.Message, "failed to read api key") {
		t.Errorf("message = %q, want safe public credential failure", response.Message)
	}
}
