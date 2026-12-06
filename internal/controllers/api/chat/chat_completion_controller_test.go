package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/app"
	"project/internal/config"
	"project/internal/mcpclient"
	"project/internal/services/chatcompletion"
	"project/internal/testutils"
	"project/pkg/agentstore"

	"github.com/dracory/llm"
)

// fakeGenerator is a scripted LLM text generator for controller tests.
type fakeGenerator struct {
	outputs []string
	calls   int
}

func (f *fakeGenerator) GenerateText(systemPrompt string, userPrompt string, options ...llm.LlmOptions) (string, error) {
	index := f.calls
	f.calls++
	if index >= len(f.outputs) {
		index = len(f.outputs) - 1
	}
	if len(f.outputs) == 0 {
		return "", nil
	}
	return f.outputs[index], nil
}

type fakeLLMFactory struct {
	generator *fakeGenerator
}

func (f *fakeLLMFactory) NewTextGenerator(cfg chatcompletion.LLMConfig) (chatcompletion.TextGenerator, error) {
	return f.generator, nil
}

type fakeToolInvoker struct {
	calls int
}

func (f *fakeToolInvoker) CallTool(
	ctx context.Context,
	server agentstore.McpServerInterface,
	toolName string,
	arguments json.RawMessage,
) (mcpclient.CallToolResult, error) {
	f.calls++
	return mcpclient.CallToolResult{Content: []map[string]any{{"type": "text", "text": "tool output"}}}, nil
}

type completionFixture struct {
	provider agentstore.ProviderInterface
	model    agentstore.ModelInterface
	prompt   agentstore.PromptInterface
	persona  agentstore.PersonaInterface
	chat     agentstore.ChatInterface
}

func seedCompletionFixture(t *testing.T, application app.AppInterface, ownerID string) completionFixture {
	t.Helper()
	ctx := context.Background()
	store := application.GetAgentStore()

	provider := agentstore.NewProvider()
	provider.SetName("Provider")
	provider.SetAPIUrl("https://provider.example.com")
	provider.SetAPIKey("controller-secret-key")
	if err := store.ProviderCreate(ctx, provider); err != nil {
		t.Fatalf("create provider: %v", err)
	}

	model := agentstore.NewModel()
	model.SetName("Model")
	model.SetProviderID(provider.GetID())
	model.SetProviderModelKey("model-key")
	model.SetContext(100000)
	if err := store.ModelCreate(ctx, model); err != nil {
		t.Fatalf("create model: %v", err)
	}

	prompt := agentstore.NewPrompt()
	prompt.SetName("Prompt")
	prompt.SetContent("You are helpful.")
	prompt.SetOwnerID(ownerID)
	if err := store.PromptCreate(ctx, prompt); err != nil {
		t.Fatalf("create prompt: %v", err)
	}

	persona := agentstore.NewPersona()
	persona.SetName("Persona")
	persona.SetOwnerID(ownerID)
	persona.SetModelID(model.GetID())
	persona.SetPromptID(prompt.GetID())
	if err := store.PersonaCreate(ctx, persona); err != nil {
		t.Fatalf("create persona: %v", err)
	}

	chat := agentstore.NewChat()
	chat.SetOwnerID(ownerID)
	chat.SetAgentID(persona.GetID())
	chat.SetTitle("Chat")
	chat.SetStatus(agentstore.STATUS_ACTIVE)
	if err := store.ChatCreate(ctx, chat); err != nil {
		t.Fatalf("create chat: %v", err)
	}

	return completionFixture{provider: provider, model: model, prompt: prompt, persona: persona, chat: chat}
}

func callCompletionController(
	t *testing.T,
	application app.AppInterface,
	controller *ChatCompletionController,
	userID string,
	body string,
) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/chat-completion", strings.NewReader(body))
	if userID != "" {
		user, err := testutils.SeedCompletedUser(application.GetUserStore(), userID)
		if err != nil {
			t.Fatalf("seed user: %v", err)
		}
		req = req.WithContext(context.WithValue(req.Context(), config.APIAuthenticatedUserContextKey{}, user))
	}
	res := httptest.NewRecorder()
	return controller.Handler(res, req)
}

func TestChatCompletionControllerRequiresUser(t *testing.T) {
	application := setupChatTestApp()
	controller := NewChatCompletionController(application)

	out := callCompletionController(t, application, controller, "", `{"chatId":"x"}`)
	if !strings.Contains(out, "user is required") {
		t.Fatalf("unexpected response: %s", out)
	}
}

func TestChatCompletionControllerInvalidPayload(t *testing.T) {
	application := setupChatTestApp()
	controller := NewChatCompletionController(application)

	for _, body := range []string{`{}`, `not json`, ``} {
		out := callCompletionController(t, application, controller, "compl-user-1", body)
		if !strings.Contains(out, "chat id is required") {
			t.Fatalf("body %q: unexpected response: %s", body, out)
		}
	}
}

func TestChatCompletionControllerSuccessEnvelopeAndPersistence(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	generator := &fakeGenerator{outputs: []string{"assistant says hi"}}
	controller := NewChatCompletionController(application,
		chatcompletion.WithLLMFactory(&fakeLLMFactory{generator: generator}))

	userID := "compl-user-2"
	if _, err := testutils.SeedCompletedUser(application.GetUserStore(), userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	fixture := seedCompletionFixture(t, application, userID)

	payload, _ := json.Marshal(map[string]any{
		"chatId":   fixture.chat.GetID(),
		"agent":    map[string]any{"id": fixture.persona.GetID()},
		"messages": []map[string]any{{"role": "user", "content": "hello"}},
	})

	out := callCompletionController(t, application, controller, userID, string(payload))

	var decoded chatAPIResponse
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if decoded.Status != "success" {
		t.Fatalf("expected success envelope: %s", out)
	}
	assistant, ok := decoded.Data["assistant"].(map[string]any)
	if !ok {
		t.Fatalf("missing data.assistant: %s", out)
	}
	if assistant["content"] != "assistant says hi" {
		t.Fatalf("unexpected assistant content: %v", assistant["content"])
	}
	if _, exists := decoded.Data["debug"]; !exists {
		t.Fatalf("missing data.debug: %s", out)
	}

	messages, _, err := application.GetAgentStore().ChatMessageList(context.Background(), agentstore.ChatMessageQuery{
		ChatID:  fixture.chat.GetID(),
		Limit:   100,
		OrderBy: "created_at asc",
	})
	if err != nil {
		t.Fatalf("list messages: %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("expected user and assistant messages, got %d", len(messages))
	}
	if messages[0].GetRole() != "user" || messages[1].GetRole() != "assistant" {
		t.Fatalf("wrong message order: %q then %q", messages[0].GetRole(), messages[1].GetRole())
	}

	// Persisted metadata must be valid JSON-compatible data and must never
	// contain the provider API key.
	metadataJSON, err := json.Marshal(messages[1].GetMetadata())
	if err != nil {
		t.Fatalf("assistant metadata is not JSON-serializable: %v", err)
	}
	if strings.Contains(string(metadataJSON), "controller-secret-key") {
		t.Fatalf("metadata leaks provider API key: %s", metadataJSON)
	}
	if len(metadataJSON) == 0 || string(metadataJSON) == "null" {
		t.Fatalf("expected debug metadata on assistant message")
	}
}

func TestChatCompletionControllerWrongOwnerGetsNotFound(t *testing.T) {
	application := setupChatTestApp()
	generator := &fakeGenerator{outputs: []string{"answer"}}
	controller := NewChatCompletionController(application,
		chatcompletion.WithLLMFactory(&fakeLLMFactory{generator: generator}))

	ownerID := "compl-owner"
	otherID := "compl-other"
	if _, err := testutils.SeedCompletedUser(application.GetUserStore(), ownerID); err != nil {
		t.Fatalf("seed owner: %v", err)
	}
	if _, err := testutils.SeedCompletedUser(application.GetUserStore(), otherID); err != nil {
		t.Fatalf("seed other: %v", err)
	}
	fixture := seedCompletionFixture(t, application, ownerID)

	payload, _ := json.Marshal(map[string]any{
		"chatId":   fixture.chat.GetID(),
		"agent":    fixture.persona.GetID(),
		"messages": []map[string]any{{"role": "user", "content": "hello"}},
	})
	out := callCompletionController(t, application, controller, otherID, string(payload))
	if !strings.Contains(out, "chat not found") {
		t.Fatalf("expected chat not found, got: %s", out)
	}
	if generator.calls != 0 {
		t.Fatalf("LLM must not be called for foreign chats")
	}
}

func TestChatCompletionControllerToolLoopThroughHTTP(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	userID := "compl-user-3"
	if _, err := testutils.SeedCompletedUser(application.GetUserStore(), userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	fixture := seedCompletionFixture(t, application, userID)

	server := agentstore.NewMcpServer()
	server.SetName("MCP")
	server.SetBaseURL("http://127.0.0.1:1/mcp")
	server.SetEnabled(true)
	if err := application.GetAgentStore().McpCreate(context.Background(), server); err != nil {
		t.Fatalf("create server: %v", err)
	}
	fixture.persona.SetMcpServerIDs([]string{server.GetID()})
	if err := application.GetAgentStore().PersonaUpdate(context.Background(), fixture.persona); err != nil {
		t.Fatalf("update persona: %v", err)
	}

	generator := &fakeGenerator{outputs: []string{
		`{"type":"tool_call","tool":"` + server.GetID() + `.echo","arguments":{"x":1}}`,
		"tool-informed answer",
	}}
	invoker := &fakeToolInvoker{}
	controller := NewChatCompletionController(application,
		chatcompletion.WithLLMFactory(&fakeLLMFactory{generator: generator}),
		chatcompletion.WithToolInvoker(invoker),
	)

	payload, _ := json.Marshal(map[string]any{
		"chatId":   fixture.chat.GetID(),
		"agent":    map[string]any{"id": fixture.persona.GetID()},
		"messages": []map[string]any{{"role": "user", "content": "use a tool"}},
	})
	out := callCompletionController(t, application, controller, userID, string(payload))

	var decoded chatAPIResponse
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if decoded.Status != "success" {
		t.Fatalf("expected success: %s", out)
	}
	assistant := decoded.Data["assistant"].(map[string]any)
	if assistant["content"] != "tool-informed answer" {
		t.Fatalf("unexpected content: %v", assistant["content"])
	}
	if invoker.calls != 1 {
		t.Fatalf("expected one MCP invocation, got %d", invoker.calls)
	}
	debugJSON, _ := json.Marshal(decoded.Data["debug"])
	if !strings.Contains(string(debugJSON), "mcp_calls") {
		t.Fatalf("debug missing tool call details: %s", debugJSON)
	}
}

func callRegenerateController(
	t *testing.T,
	application app.AppInterface,
	controller *ChatMessageRegenerateController,
	userID string,
	body string,
) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/chat-message-regenerate", strings.NewReader(body))
	if userID != "" {
		user, err := testutils.SeedCompletedUser(application.GetUserStore(), userID)
		if err != nil {
			t.Fatalf("seed user: %v", err)
		}
		req = req.WithContext(context.WithValue(req.Context(), config.APIAuthenticatedUserContextKey{}, user))
	}
	res := httptest.NewRecorder()
	return controller.Handler(res, req)
}

func TestChatMessageRegenerateControllerSuccess(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	generator := &fakeGenerator{outputs: []string{"regenerated content"}}
	controller := NewChatMessageRegenerateController(application,
		chatcompletion.WithLLMFactory(&fakeLLMFactory{generator: generator}))

	userID := "regen-user"
	if _, err := testutils.SeedCompletedUser(application.GetUserStore(), userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	fixture := seedCompletionFixture(t, application, userID)

	ctx := context.Background()
	userMsg := agentstore.NewChatMessage()
	userMsg.SetChatID(fixture.chat.GetID())
	userMsg.SetOwnerID(userID)
	userMsg.SetRole("user")
	userMsg.SetContent("question")
	userMsg.SetStatus(agentstore.STATUS_ACTIVE)
	if err := application.GetAgentStore().ChatMessageCreate(ctx, userMsg); err != nil {
		t.Fatalf("create user message: %v", err)
	}
	assistantMsg := agentstore.NewChatMessage()
	assistantMsg.SetChatID(fixture.chat.GetID())
	assistantMsg.SetOwnerID(userID)
	assistantMsg.SetRole("assistant")
	assistantMsg.SetContent("old answer")
	assistantMsg.SetStatus(agentstore.STATUS_ACTIVE)
	if err := application.GetAgentStore().ChatMessageCreate(ctx, assistantMsg); err != nil {
		t.Fatalf("create assistant message: %v", err)
	}

	out := callRegenerateController(t, application, controller, userID,
		`{"message_id":"`+assistantMsg.GetID()+`"}`)

	var decoded chatAPIResponse
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if decoded.Status != "success" {
		t.Fatalf("expected success: %s", out)
	}
	message, ok := decoded.Data["message"].(map[string]any)
	if !ok {
		t.Fatalf("missing data.message: %s", out)
	}
	if message["role"] != "assistant" || message["content"] != "regenerated content" {
		t.Fatalf("unexpected regenerated message: %v", message)
	}
	if message["chat_id"] != fixture.chat.GetID() {
		t.Fatalf("wrong chat id: %v", message["chat_id"])
	}
	metadata, _ := message["metadata"].(map[string]any)
	if metadata["regenerated_from"] != assistantMsg.GetID() {
		t.Fatalf("missing regenerated_from: %v", metadata)
	}

	reloaded, err := application.GetAgentStore().ChatMessageFindByID(ctx, assistantMsg.GetID())
	if err != nil || reloaded == nil {
		t.Fatalf("reload original: %v", err)
	}
	if !isSoftDeletedRecord(reloaded.GetSoftDeletedAt()) {
		t.Fatalf("original message must be soft-deleted")
	}
}

func TestChatMessageRegenerateControllerValidation(t *testing.T) {
	application := setupChatTestApp()
	controller := NewChatMessageRegenerateController(application)

	userID := "regen-user-2"
	if _, err := testutils.SeedCompletedUser(application.GetUserStore(), userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	out := callRegenerateController(t, application, controller, userID, `{}`)
	if !strings.Contains(out, "message_id is required") {
		t.Fatalf("expected message_id validation: %s", out)
	}

	out = callRegenerateController(t, application, controller, userID, `{"message_id":"missing"}`)
	if !strings.Contains(out, "message not found") {
		t.Fatalf("expected message not found: %s", out)
	}

	out = callRegenerateController(t, application, controller, "", `{"message_id":"x"}`)
	if !strings.Contains(out, "user is required") {
		t.Fatalf("expected user is required: %s", out)
	}
}

func TestCompletionRoutesRegisteredWithAuthMiddleware(t *testing.T) {
	application := setupChatTestApp()
	for _, path := range []string{"/api/chat-completion", "/api/chat-message-regenerate"} {
		res := callChatEndpoint(application, path, "", `{}`)
		if !strings.Contains(res.Body.String(), "Authorization token required") {
			t.Fatalf("%s must be protected by API auth middleware: %s", path, res.Body.String())
		}
	}
}
