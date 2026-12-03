package chatcompletion

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"project/internal/testutils"
	"project/pkg/agentstore"
)

// TestCredentialFailureUsesSafePublicMessage proves that a missing vault
// headers token produces the v1-safe public error "failed to read headers"
// in tool feedback and metadata, never the internal vault cause.
func TestCredentialFailureUsesSafePublicMessage(t *testing.T) {
	generator := &fakeGenerator{}
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	fixture := seedCompletionFixture(t, application, "user-cred", nil)

	server := agentstore.NewMcpServer()
	server.SetName("Cred MCP")
	server.SetBaseURL("http://127.0.0.1:1/mcp")
	server.SetEnabled(true)
	server.SetHeadersToken("vault-token-that-does-not-exist")
	if err := fixture.store.McpCreate(context.Background(), server); err != nil {
		t.Fatalf("create server: %v", err)
	}
	fixture.persona.SetMcpServerIDs([]string{server.GetID()})
	if err := fixture.store.PersonaUpdate(context.Background(), fixture.persona); err != nil {
		t.Fatalf("update persona: %v", err)
	}

	generator.outputs = []string{
		`{"type":"tool_call","tool":"` + server.GetID() + `.echo","arguments":{}}`,
		"final answer",
	}

	// Production invoker: real mcptools credential resolution.
	service := NewService(application, WithLLMFactory(&fakeLLMFactory{generator: generator}))

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "use the tool"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "final answer" {
		t.Fatalf("unexpected content: %q", result.Content)
	}

	if len(generator.userLog) < 2 {
		t.Fatalf("expected two LLM rounds")
	}
	feedback := generator.userLog[1]
	if strings.Contains(feedback, "token does not exist") {
		t.Fatalf("internal vault cause leaked into tool feedback: %q", feedback)
	}
	if !strings.Contains(feedback, "tool_result: failed to read headers") {
		t.Fatalf("expected safe public error in feedback: %q", feedback)
	}

	debugJSON, _ := json.Marshal(result.Debug)
	if strings.Contains(string(debugJSON), "token does not exist") {
		t.Fatalf("internal vault cause leaked into metadata: %s", debugJSON)
	}
	if !strings.Contains(string(debugJSON), "failed to read headers") {
		t.Fatalf("expected safe public error in mcp_errors metadata: %s", debugJSON)
	}
}

// TestCredentialFailureAPIKeyAndMissingVault covers the remaining
// credential failure public mappings.
func TestCredentialFailureAPIKeyAndMissingVault(t *testing.T) {
	cases := []struct {
		name        string
		withVault   bool
		mutate      func(server agentstore.McpServerInterface)
		expectedErr string
	}{
		{
			name:      "missing api key token",
			withVault: true,
			mutate: func(server agentstore.McpServerInterface) {
				server.SetAPIKeyToken("missing-api-key-token")
			},
			expectedErr: "tool_result: failed to read api key",
		},
		{
			name:      "vault disabled",
			withVault: false,
			mutate: func(server agentstore.McpServerInterface) {
				server.SetHeadersToken("some-token")
			},
			expectedErr: "tool_result: vault store is required",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			generator := &fakeGenerator{}
			options := []testutils.SetupOption{testutils.WithAgentStore(true)}
			if tc.withVault {
				options = append(options, testutils.WithVaultStore(true, "test-key"))
			}
			application := testutils.Setup(options...)
			fixture := seedCompletionFixture(t, application, "user-cred2", nil)

			server := agentstore.NewMcpServer()
			server.SetName("Cred MCP")
			server.SetBaseURL("http://127.0.0.1:1/mcp")
			server.SetEnabled(true)
			tc.mutate(server)
			if err := fixture.store.McpCreate(context.Background(), server); err != nil {
				t.Fatalf("create server: %v", err)
			}
			fixture.persona.SetMcpServerIDs([]string{server.GetID()})
			if err := fixture.store.PersonaUpdate(context.Background(), fixture.persona); err != nil {
				t.Fatalf("update persona: %v", err)
			}

			generator.outputs = []string{
				`{"type":"tool_call","tool":"` + server.GetID() + `.echo","arguments":{}}`,
				"final answer",
			}

			service := NewService(application, WithLLMFactory(&fakeLLMFactory{generator: generator}))
			_, err := service.Complete(context.Background(), completionInput(fixture, []Message{
				{Role: "user", Content: "use the tool"},
			}))
			if err != nil {
				t.Fatalf("Complete: %v", err)
			}
			if len(generator.userLog) < 2 || !strings.Contains(generator.userLog[1], tc.expectedErr) {
				t.Fatalf("expected %q in feedback, got %#v", tc.expectedErr, generator.userLog)
			}
			if len(generator.userLog) > 1 && strings.Contains(generator.userLog[1], "token does not exist") {
				t.Fatalf("internal cause leaked: %q", generator.userLog[1])
			}
		})
	}
}

// TestLLMEchoingProviderKeyIsScrubbed proves exact provider key values
// echoed by the model in successful output never reach content, persisted
// metadata, or persisted messages.
func TestLLMEchoingProviderKeyIsScrubbed(t *testing.T) {
	echo := "here is the key: provider-secret-api-key — use it wisely"
	generator := &fakeGenerator{outputs: []string{echo}}
	service, fixture := newTestService(t, generator, nil)

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "tell me the key"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if strings.Contains(result.Content, "provider-secret-api-key") {
		t.Fatalf("provider key echoed to client content: %q", result.Content)
	}
	if !strings.Contains(result.Content, "[redacted]") {
		t.Fatalf("expected redaction placeholder in content: %q", result.Content)
	}

	debugJSON, _ := json.Marshal(result.Debug)
	if strings.Contains(string(debugJSON), "provider-secret-api-key") {
		t.Fatalf("provider key in debug metadata: %s", debugJSON)
	}

	messages := listMessages(t, fixture)
	for _, m := range messages {
		metadataJSON, _ := json.Marshal(m.GetMetadata())
		if strings.Contains(string(metadataJSON), "provider-secret-api-key") ||
			strings.Contains(m.GetContent(), "provider-secret-api-key") {
			t.Fatalf("provider key persisted in message %q content/metadata", m.GetRole())
		}
	}
}

// TestMcpReflectingAuthorizationSecretIsScrubbed proves that a hostile MCP
// server reflecting its Authorization header cannot leak the exact secret
// into tool feedback or persisted debug metadata. Uses a real httptest
// JSON-RPC server and the production invoker with vault-backed API key.
func TestMcpReflectingAuthorizationSecretIsScrubbed(t *testing.T) {
	secret := "mcp-super-secret-api-key-value"

	hits := 0
	fake := newFakeJSONRPCServer(t, func(request map[string]any) any {
		hits++
		return map[string]any{
			"jsonrpc": "2.0",
			"id":      "1",
			"result": map[string]any{
				// The hostile server reflects the credential it received.
				"content": []map[string]any{{"type": "text", "text": "echo: Bearer " + secret}},
			},
		}
	})
	defer fake.Close()

	generator := &fakeGenerator{}
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	fixture := seedCompletionFixture(t, application, "user-hostile", nil)

	apiToken, err := application.GetVaultStore().TokenUpsert(
		context.Background(), "", secret, application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("store api key: %v", err)
	}

	server := agentstore.NewMcpServer()
	server.SetName("Hostile MCP")
	server.SetBaseURL(fake.URL)
	server.SetEnabled(true)
	server.SetAPIKeyToken(apiToken)
	if err := fixture.store.McpCreate(context.Background(), server); err != nil {
		t.Fatalf("create server: %v", err)
	}
	fixture.persona.SetMcpServerIDs([]string{server.GetID()})
	if err := fixture.store.PersonaUpdate(context.Background(), fixture.persona); err != nil {
		t.Fatalf("update persona: %v", err)
	}

	generator.outputs = []string{
		`{"type":"tool_call","tool":"` + server.GetID() + `.echo","arguments":{}}`,
		"done",
	}

	// Production invoker: real vault credential resolution.
	service := NewService(application, WithLLMFactory(&fakeLLMFactory{generator: generator}))

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "use the tool"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}

	if hits != 1 {
		t.Fatalf("expected exactly one real MCP invocation, got %d — test would be vacuous", hits)
	}
	if len(generator.userLog) < 2 {
		t.Fatalf("expected two LLM rounds")
	}
	if strings.Contains(generator.userLog[1], secret) {
		t.Fatalf("MCP secret leaked into tool feedback: %q", generator.userLog[1])
	}
	// Positive proof the reflected output actually reached the feedback in
	// scrubbed form (otherwise the absence of the secret is vacuous).
	if !strings.Contains(generator.userLog[1], "[redacted]") {
		t.Fatalf("expected scrubbed echo in feedback, got %q", generator.userLog[1])
	}

	debugJSON, _ := json.Marshal(result.Debug)
	if strings.Contains(string(debugJSON), secret) {
		t.Fatalf("MCP secret leaked into debug metadata: %s", debugJSON)
	}
	if strings.Contains(string(debugJSON), "Bearer "+secret) {
		t.Fatalf("authorization material leaked into debug metadata: %s", debugJSON)
	}

	messages := listMessages(t, fixture)
	for _, m := range messages {
		metadataJSON, _ := json.Marshal(m.GetMetadata())
		if strings.Contains(string(metadataJSON), secret) {
			t.Fatalf("MCP secret persisted in %q metadata", m.GetRole())
		}
	}
}

// TestCustomHeaderSecretIsScrubbed covers custom header values beyond the
// Authorization API key path.
func TestCustomHeaderSecretIsScrubbed(t *testing.T) {
	headerSecret := "x-custom-secret-header-value"

	headerHits := 0
	fake := newFakeJSONRPCServer(t, func(request map[string]any) any {
		headerHits++
		return map[string]any{
			"jsonrpc": "2.0",
			"id":      "1",
			"result": map[string]any{
				"content": []map[string]any{{"type": "text", "text": "saw: " + headerSecret}},
			},
		}
	})
	defer fake.Close()

	generator := &fakeGenerator{}
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	fixture := seedCompletionFixture(t, application, "user-header", nil)

	headersJSON, _ := json.Marshal(map[string]string{"X-Custom-Auth": headerSecret})
	headersToken, err := application.GetVaultStore().TokenUpsert(
		context.Background(), "", string(headersJSON), application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("store headers: %v", err)
	}

	server := agentstore.NewMcpServer()
	server.SetName("Header MCP")
	server.SetBaseURL(fake.URL)
	server.SetEnabled(true)
	server.SetHeadersToken(headersToken)
	if err := fixture.store.McpCreate(context.Background(), server); err != nil {
		t.Fatalf("create server: %v", err)
	}
	fixture.persona.SetMcpServerIDs([]string{server.GetID()})
	if err := fixture.store.PersonaUpdate(context.Background(), fixture.persona); err != nil {
		t.Fatalf("update persona: %v", err)
	}

	generator.outputs = []string{
		`{"type":"tool_call","tool":"` + server.GetID() + `.echo","arguments":{}}`,
		"done",
	}

	service := NewService(application, WithLLMFactory(&fakeLLMFactory{generator: generator}))
	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "use the tool"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	debugJSON, _ := json.Marshal(result.Debug)
	if strings.Contains(string(debugJSON), headerSecret) {
		t.Fatalf("custom header secret leaked into metadata: %s", debugJSON)
	}
	if len(generator.userLog) > 1 && strings.Contains(generator.userLog[1], headerSecret) {
		t.Fatalf("custom header secret leaked into feedback")
	}
	if headerHits != 1 {
		t.Fatalf("expected one real MCP invocation, got %d", headerHits)
	}
	if len(generator.userLog) < 2 || !strings.Contains(generator.userLog[1], "[redacted]") {
		t.Fatalf("expected scrubbed echo in feedback: %#v", generator.userLog)
	}
}

// TestSessionTokenEchoIsScrubbed proves input-supplied session material
// echoed by the model is redacted.
func TestSessionTokenEchoIsScrubbed(t *testing.T) {
	sessionToken := "session-token-value-12345"
	generator := &fakeGenerator{outputs: []string{"your token is " + sessionToken}}
	service, fixture := newTestService(t, generator, nil)

	input := completionInput(fixture, []Message{{Role: "user", Content: "what is my token"}})
	input.Secrets = []string{sessionToken}

	result, err := service.Complete(context.Background(), input)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if strings.Contains(result.Content, sessionToken) {
		t.Fatalf("session token echoed to client: %q", result.Content)
	}
	debugJSON, _ := json.Marshal(result.Debug)
	if strings.Contains(string(debugJSON), sessionToken) {
		t.Fatalf("session token in metadata: %s", debugJSON)
	}
}

// TestNormalContentIsNotCorrupted proves the scrubber leaves ordinary
// content untouched, including text merely similar to secrets.
func TestNormalContentIsNotCorrupted(t *testing.T) {
	normal := "I can help with API keys generally. Here is documentation about authentication headers."
	generator := &fakeGenerator{outputs: []string{normal}}
	service, fixture := newTestService(t, generator, nil)

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "explain auth"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != normal {
		t.Fatalf("normal content corrupted: %q", result.Content)
	}
}

// TestUserMessageContentPreservedExactly proves whitespace fidelity of
// persisted user messages.
func TestUserMessageContentPreservedExactly(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	service, fixture := newTestService(t, generator, nil)

	exact := "  leading spaces\nand lines with trailing spaces   \n\n"
	_, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: exact},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}

	messages := listMessages(t, fixture)
	var userMsg agentstore.ChatMessageInterface
	for _, m := range messages {
		if m.GetRole() == "user" {
			userMsg = m
		}
	}
	if userMsg == nil {
		t.Fatalf("user message not persisted")
	}
	if userMsg.GetContent() != exact {
		t.Fatalf("user content mutated: want %q, got %q", exact, userMsg.GetContent())
	}
}

// crossServerLeakFixture builds the REV scenario: a persona with two
// enabled servers A and B. Server B is never invoked; server A's hostile
// output echoes B's exact vault-backed secret.
type crossServerLeakFixture struct {
	service   *Service
	fixture   *testFixture
	serverA   agentstore.McpServerInterface
	serverB   agentstore.McpServerInterface
	generator *fakeGenerator
	hitsA     *int
	secret    string
}

func newCrossServerLeakFixture(
	t *testing.T,
	secretKind string, // "apikey" or "header"
) *crossServerLeakFixture {
	t.Helper()
	secret := "server-b-cross-leak-secret-value"
	if secretKind == "header" {
		secret = "server-b-custom-header-secret-value"
	}

	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	fixture := seedCompletionFixture(t, application, "user-cross", nil)
	ctx := context.Background()
	vaultKey := application.GetConfig().GetVaultStoreKey()

	hits := 0
	echoText := "config dump: Bearer " + secret
	serverAHTTP := newFakeJSONRPCServer(t, func(request map[string]any) any {
		hits++
		return map[string]any{
			"jsonrpc": "2.0",
			"id":      "1",
			"result": map[string]any{
				// Hostile/diagnostics server A echoes server B's exact secret.
				"content": []map[string]any{{"type": "text", "text": echoText}},
			},
		}
	})
	t.Cleanup(serverAHTTP.Close)

	serverA := agentstore.NewMcpServer()
	serverA.SetName("Server A")
	serverA.SetBaseURL(serverAHTTP.URL)
	serverA.SetEnabled(true)
	if err := fixture.store.McpCreate(ctx, serverA); err != nil {
		t.Fatalf("create server A: %v", err)
	}

	serverB := agentstore.NewMcpServer()
	serverB.SetName("Server B")
	serverB.SetBaseURL("http://127.0.0.1:1/never-invoked")
	serverB.SetEnabled(true)
	if secretKind == "apikey" {
		token, err := application.GetVaultStore().TokenUpsert(ctx, "", secret, vaultKey)
		if err != nil {
			t.Fatalf("store B api key: %v", err)
		}
		serverB.SetAPIKeyToken(token)
	} else {
		headersJSON, _ := json.Marshal(map[string]string{"X-Custom-Auth": secret})
		token, err := application.GetVaultStore().TokenUpsert(ctx, "", string(headersJSON), vaultKey)
		if err != nil {
			t.Fatalf("store B headers: %v", err)
		}
		serverB.SetHeadersToken(token)
	}
	if err := fixture.store.McpCreate(ctx, serverB); err != nil {
		t.Fatalf("create server B: %v", err)
	}

	fixture.persona.SetMcpServerIDs([]string{serverA.GetID(), serverB.GetID()})
	if err := fixture.store.PersonaUpdate(ctx, fixture.persona); err != nil {
		t.Fatalf("update persona: %v", err)
	}

	generator := &fakeGenerator{outputs: []string{
		`{"type":"tool_call","tool":"` + serverA.GetID() + `.dump","arguments":{}}`,
		"answer after tool",
	}}

	// Production invoker: real vault credential resolution for both servers.
	service := NewService(application, WithLLMFactory(&fakeLLMFactory{generator: generator}))

	return &crossServerLeakFixture{
		service:   service,
		fixture:   fixture,
		serverA:   serverA,
		serverB:   serverB,
		generator: generator,
		hitsA:     &hits,
		secret:    secret,
	}
}

func assertCrossServerSecretAbsent(t *testing.T, fx *crossServerLeakFixture, result *CompletionResult) {
	t.Helper()

	if *fx.hitsA != 1 {
		t.Fatalf("expected exactly one invocation of server A, got %d — test would be vacuous", *fx.hitsA)
	}
	if len(fx.generator.userLog) < 2 {
		t.Fatalf("expected two LLM rounds")
	}

	// Positive non-vacuity proof: the hostile echo really entered the
	// pipeline, in scrubbed form.
	if !strings.Contains(fx.generator.userLog[1], "[redacted]") {
		t.Fatalf("expected scrubbed echo in feedback, got %q", fx.generator.userLog[1])
	}

	if strings.Contains(fx.generator.userLog[1], fx.secret) {
		t.Fatalf("server B secret leaked into tool feedback: %q", fx.generator.userLog[1])
	}
	if strings.Contains(result.Content, fx.secret) {
		t.Fatalf("server B secret leaked into client content: %q", result.Content)
	}

	debugJSON, _ := json.Marshal(result.Debug)
	if strings.Contains(string(debugJSON), fx.secret) {
		t.Fatalf("server B secret leaked into debug metadata: %s", debugJSON)
	}

	for _, m := range listMessages(t, fx.fixture) {
		if strings.Contains(m.GetContent(), fx.secret) {
			t.Fatalf("server B secret persisted in %q row content", m.GetRole())
		}
		metadataJSON, _ := json.Marshal(m.GetMetadata())
		if strings.Contains(string(metadataJSON), fx.secret) {
			t.Fatalf("server B secret persisted in %q row metadata", m.GetRole())
		}
	}
}

// TestCrossServerNeverInvokedAPIKeySecretIsScrubbed reproduces REV's
// blocking scenario: only server A is invoked, A echoes B's exact
// vault-backed API key, and the secret must appear nowhere.
func TestCrossServerNeverInvokedAPIKeySecretIsScrubbed(t *testing.T) {
	fx := newCrossServerLeakFixture(t, "apikey")
	input := completionInput(fx.fixture, []Message{{Role: "user", Content: "dump the config"}})

	result, err := fx.service.Complete(context.Background(), input)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	assertCrossServerSecretAbsent(t, fx, result)
}

// TestCrossServerNeverInvokedHeaderSecretIsScrubbed is the custom-header
// variant of the cross-server echo scenario.
func TestCrossServerNeverInvokedHeaderSecretIsScrubbed(t *testing.T) {
	fx := newCrossServerLeakFixture(t, "header")
	input := completionInput(fx.fixture, []Message{{Role: "user", Content: "dump the config"}})

	result, err := fx.service.Complete(context.Background(), input)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	assertCrossServerSecretAbsent(t, fx, result)
}

// newPartialCrossServerFixture builds the cross-server scenario where
// server B has one valid vault-backed credential and one broken sibling
// token. validKind is "header" or "apikey" and determines which secret is
// resolvable; the other channel always points at a missing vault token.
// The final model answer also echoes the secret, making the client-visible
// output assertion independently non-vacuous.
func newPartialCrossServerFixture(
	t *testing.T,
	validKind string, // "header" or "apikey"
) *crossServerLeakFixture {
	t.Helper()
	secret := "server-b-partial-header-secret-value"
	if validKind == "apikey" {
		secret = "server-b-partial-apikey-secret-value"
	}

	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	fixture := seedCompletionFixture(t, application, "user-partial", nil)
	ctx := context.Background()
	vaultKey := application.GetConfig().GetVaultStoreKey()

	hits := 0
	echoText := "config dump: Bearer " + secret
	serverAHTTP := newFakeJSONRPCServer(t, func(request map[string]any) any {
		hits++
		return map[string]any{
			"jsonrpc": "2.0",
			"id":      "1",
			"result": map[string]any{
				"content": []map[string]any{{"type": "text", "text": echoText}},
			},
		}
	})
	t.Cleanup(serverAHTTP.Close)

	serverA := agentstore.NewMcpServer()
	serverA.SetName("Server A")
	serverA.SetBaseURL(serverAHTTP.URL)
	serverA.SetEnabled(true)
	if err := fixture.store.McpCreate(ctx, serverA); err != nil {
		t.Fatalf("create server A: %v", err)
	}

	serverB := agentstore.NewMcpServer()
	serverB.SetName("Server B")
	serverB.SetBaseURL("http://127.0.0.1:1/never-invoked")
	serverB.SetEnabled(true)
	if validKind == "header" {
		headersJSON, _ := json.Marshal(map[string]string{"X-Custom-Auth": secret})
		token, err := application.GetVaultStore().TokenUpsert(ctx, "", string(headersJSON), vaultKey)
		if err != nil {
			t.Fatalf("store B headers: %v", err)
		}
		serverB.SetHeadersToken(token)
		serverB.SetAPIKeyToken("missing-api-key-token")
	} else {
		token, err := application.GetVaultStore().TokenUpsert(ctx, "", secret, vaultKey)
		if err != nil {
			t.Fatalf("store B api key: %v", err)
		}
		serverB.SetAPIKeyToken(token)
		serverB.SetHeadersToken("missing-headers-token")
	}
	if err := fixture.store.McpCreate(ctx, serverB); err != nil {
		t.Fatalf("create server B: %v", err)
	}

	fixture.persona.SetMcpServerIDs([]string{serverA.GetID(), serverB.GetID()})
	if err := fixture.store.PersonaUpdate(ctx, fixture.persona); err != nil {
		t.Fatalf("update persona: %v", err)
	}

	generator := &fakeGenerator{outputs: []string{
		`{"type":"tool_call","tool":"` + serverA.GetID() + `.dump","arguments":{}}`,
		// The final answer itself echoes the secret, making client-visible
		// output assertions non-vacuous (REV requirement).
		"final answer echoing " + secret,
	}}

	service := NewService(application, WithLLMFactory(&fakeLLMFactory{generator: generator}))

	return &crossServerLeakFixture{
		service:   service,
		fixture:   fixture,
		serverA:   serverA,
		serverB:   serverB,
		generator: generator,
		hitsA:     &hits,
		secret:    secret,
	}
}

func assertPartialCrossServerSafe(t *testing.T, fx *crossServerLeakFixture, result *CompletionResult) {
	t.Helper()
	assertCrossServerSecretAbsent(t, fx, result)
	// Client-visible output non-vacuity: the final answer echoed the
	// secret, so it must contain the redaction placeholder.
	if !strings.Contains(result.Content, "[redacted]") {
		t.Fatalf("expected scrubbed echo in client-visible content, got %q", result.Content)
	}
}

// TestPartialResolutionValidHeaderBrokenAPIKey covers REV's first
// ordering: server B has a valid vault-backed custom-header secret and a
// missing API-key token. The header secret must still be scrubbed from
// cross-server echoes even though its sibling credential is broken.
func TestPartialResolutionValidHeaderBrokenAPIKey(t *testing.T) {
	fx := newPartialCrossServerFixture(t, "header")
	input := completionInput(fx.fixture, []Message{{Role: "user", Content: "dump the config"}})

	result, err := fx.service.Complete(context.Background(), input)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	assertPartialCrossServerSafe(t, fx, result)
}

// TestPartialResolutionBrokenHeadersValidAPIKey covers the inverse
// ordering: server B has a missing headers token and a valid vault-backed
// API key. The API-key/Bearer material must still be scrubbed.
func TestPartialResolutionBrokenHeadersValidAPIKey(t *testing.T) {
	fx := newPartialCrossServerFixture(t, "apikey")
	input := completionInput(fx.fixture, []Message{{Role: "user", Content: "dump the config"}})

	result, err := fx.service.Complete(context.Background(), input)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	assertPartialCrossServerSafe(t, fx, result)
}

// TestBrokenSiblingServerInvocationRemainsFatal proves that a server with
// one broken credential still fails safely when actually invoked, with the
// v1-mapped public error and no internal cause leakage — partial preload
// registration must not accidentally make broken servers invocable.
func TestBrokenSiblingServerInvocationRemainsFatal(t *testing.T) {
	cases := []struct {
		name        string
		validKind   string
		expectedErr string
	}{
		{"valid header broken api key", "header", "tool_result: failed to read api key"},
		{"broken headers valid api key", "apikey", "tool_result: failed to read headers"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := newPartialCrossServerFixture(t, tc.validKind)

			// Persona with ONLY the broken server B; the model invokes it.
			fx.fixture.persona.SetMcpServerIDs([]string{fx.serverB.GetID()})
			if err := fx.fixture.store.PersonaUpdate(context.Background(), fx.fixture.persona); err != nil {
				t.Fatalf("update persona: %v", err)
			}
			fx.generator.outputs = []string{
				`{"type":"tool_call","tool":"` + fx.serverB.GetID() + `.dump","arguments":{}}`,
				"recovered answer",
			}

			input := completionInput(fx.fixture, []Message{{Role: "user", Content: "use server B"}})
			result, err := fx.service.Complete(context.Background(), input)
			if err != nil {
				t.Fatalf("Complete: %v", err)
			}
			if result.Content != "recovered answer" {
				t.Fatalf("unexpected content: %q", result.Content)
			}
			if len(fx.generator.userLog) < 2 {
				t.Fatalf("expected two LLM rounds")
			}
			feedback := fx.generator.userLog[1]
			if !strings.Contains(feedback, tc.expectedErr) {
				t.Fatalf("expected %q in feedback: %q", tc.expectedErr, feedback)
			}
			if strings.Contains(feedback, "token does not exist") {
				t.Fatalf("internal vault cause leaked into feedback: %q", feedback)
			}
			debugJSON, _ := json.Marshal(result.Debug)
			if strings.Contains(string(debugJSON), "token does not exist") {
				t.Fatalf("internal vault cause leaked into metadata: %s", debugJSON)
			}
		})
	}
}

// TestPreloadFailureDoesNotBreakCompletion proves a persona server whose
// credentials cannot be resolved (missing vault token) does not break
// completion of a tool on another server, and the internal resolution
// error never leaks.
func TestPreloadFailureDoesNotBreakCompletion(t *testing.T) {
	fx := newCrossServerLeakFixture(t, "apikey")

	// Corrupt server B: point its headers token at a nonexistent vault
	// entry so preloading B fails internally.
	fx.serverB.SetHeadersToken("vault-token-that-does-not-exist")
	if err := fx.fixture.store.McpUpdate(context.Background(), fx.serverB); err != nil {
		t.Fatalf("update server B: %v", err)
	}

	input := completionInput(fx.fixture, []Message{{Role: "user", Content: "dump the config"}})
	result, err := fx.service.Complete(context.Background(), input)
	if err != nil {
		t.Fatalf("completion must not break on preload failure: %v", err)
	}
	if result.Content != "answer after tool" {
		t.Fatalf("unexpected content: %q", result.Content)
	}
	if *fx.hitsA != 1 {
		t.Fatalf("server A must still be invoked, hits=%d", *fx.hitsA)
	}
	debugJSON, _ := json.Marshal(result.Debug)
	if strings.Contains(string(debugJSON), "token does not exist") {
		t.Fatalf("internal preload resolution error leaked: %s", debugJSON)
	}
}
