package chatcompletion

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"project/internal/app"
	"project/internal/mcpclient"
	"project/internal/testutils"
	"project/pkg/agentstore"

	"github.com/dracory/llm"
)

// fakeGenerator is a scripted TextGenerator. Each call consumes one output
// in order; when the script is exhausted the last output repeats. Generate
// failures are scripted with errors.
type fakeGenerator struct {
	outputs   []string
	errors    []error
	calls     int
	systemLog []string
	userLog   []string
	optionLog []llm.LlmOptions
}

func (f *fakeGenerator) GenerateText(systemPrompt string, userPrompt string, options ...llm.LlmOptions) (string, error) {
	index := f.calls
	f.calls++
	f.systemLog = append(f.systemLog, systemPrompt)
	f.userLog = append(f.userLog, userPrompt)
	if len(options) > 0 {
		f.optionLog = append(f.optionLog, options[0])
	} else {
		f.optionLog = append(f.optionLog, llm.LlmOptions{})
	}

	if index >= len(f.outputs) && len(f.outputs) > 0 {
		index = len(f.outputs) - 1
	}
	if index < len(f.errors) && f.errors[index] != nil {
		return "", f.errors[index]
	}
	if len(f.outputs) == 0 {
		return "", nil
	}
	return f.outputs[index], nil
}

// fakeLLMFactory returns scripted generators.
type fakeLLMFactory struct {
	generator *fakeGenerator
	err       error
	configs   []LLMConfig
}

func (f *fakeLLMFactory) NewTextGenerator(cfg LLMConfig) (TextGenerator, error) {
	f.configs = append(f.configs, cfg)
	if f.err != nil {
		return nil, f.err
	}
	return f.generator, nil
}

// fakeToolInvoker records invocations and returns scripted results.
type fakeToolInvoker struct {
	results   map[string]mcpclient.CallToolResult
	errors    map[string]error
	calls     []fakeToolCall
	serverIDs []string
}

type fakeToolCall struct {
	ServerID  string
	ToolName  string
	Arguments string
}

func (f *fakeToolInvoker) CallTool(
	ctx context.Context,
	server agentstore.McpServerInterface,
	toolName string,
	arguments json.RawMessage,
) (mcpclient.CallToolResult, error) {
	key := server.GetID() + "." + toolName
	f.calls = append(f.calls, fakeToolCall{ServerID: server.GetID(), ToolName: toolName, Arguments: string(arguments)})
	if f.errors != nil {
		if err, ok := f.errors[key]; ok {
			return mcpclient.CallToolResult{}, err
		}
	}
	if f.results != nil {
		if res, ok := f.results[key]; ok {
			return res, nil
		}
	}
	return mcpclient.CallToolResult{Content: []map[string]any{{"type": "text", "text": "tool output"}}}, nil
}

// testFixture is a fully seeded completion environment.
type testFixture struct {
	app      app.AppInterface
	store    agentstore.StoreInterface
	provider agentstore.ProviderInterface
	model    agentstore.ModelInterface
	prompt   agentstore.PromptInterface
	persona  agentstore.PersonaInterface
	chat     agentstore.ChatInterface
	ownerID  string
}

func newTestService(
	t *testing.T,
	generator *fakeGenerator,
	invoker ToolInvoker,
) (*Service, *testFixture) {
	t.Helper()
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	fixture := seedCompletionFixture(t, application, "user-1", nil)

	options := []ServiceOption{}
	if generator != nil {
		options = append(options, WithLLMFactory(&fakeLLMFactory{generator: generator}))
	}
	if invoker != nil {
		options = append(options, WithToolInvoker(invoker))
	}
	return NewService(application, options...), fixture
}

func seedCompletionFixture(
	t *testing.T,
	application app.AppInterface,
	ownerID string,
	mcpServerIDs []string,
) *testFixture {
	t.Helper()
	ctx := context.Background()
	store := application.GetAgentStore()

	provider := agentstore.NewProvider()
	provider.SetName("Test Provider")
	provider.SetAPIUrl("https://provider.example.com")
	provider.SetAPIKey("provider-secret-api-key")
	if err := store.ProviderCreate(ctx, provider); err != nil {
		t.Fatalf("create provider: %v", err)
	}

	model := agentstore.NewModel()
	model.SetName("Test Model")
	model.SetProviderID(provider.GetID())
	model.SetProviderModelKey("test-model-key")
	model.SetContext(100000)
	if err := store.ModelCreate(ctx, model); err != nil {
		t.Fatalf("create model: %v", err)
	}

	prompt := agentstore.NewPrompt()
	prompt.SetName("Test Prompt")
	prompt.SetContent("You are a test assistant.")
	prompt.SetOwnerID(ownerID)
	if err := store.PromptCreate(ctx, prompt); err != nil {
		t.Fatalf("create prompt: %v", err)
	}

	persona := agentstore.NewPersona()
	persona.SetName("Test Persona")
	persona.SetOwnerID(ownerID)
	persona.SetModelID(model.GetID())
	persona.SetPromptID(prompt.GetID())
	persona.SetMcpServerIDs(mcpServerIDs)
	if err := store.PersonaCreate(ctx, persona); err != nil {
		t.Fatalf("create persona: %v", err)
	}

	chat := agentstore.NewChat()
	chat.SetOwnerID(ownerID)
	chat.SetAgentID(persona.GetID())
	chat.SetTitle("Test Chat")
	chat.SetStatus(agentstore.STATUS_ACTIVE)
	if err := store.ChatCreate(ctx, chat); err != nil {
		t.Fatalf("create chat: %v", err)
	}

	return &testFixture{
		app:      application,
		store:    store,
		provider: provider,
		model:    model,
		prompt:   prompt,
		persona:  persona,
		chat:     chat,
		ownerID:  ownerID,
	}
}

func completionInput(fixture *testFixture, messages []Message) CompletionInput {
	return CompletionInput{
		OwnerID:  fixture.ownerID,
		ChatID:   fixture.chat.GetID(),
		Agent:    map[string]any{"id": fixture.persona.GetID()},
		Messages: messages,
	}
}

func listMessages(t *testing.T, fixture *testFixture) []agentstore.ChatMessageInterface {
	t.Helper()
	messages, _, err := fixture.store.ChatMessageList(context.Background(), agentstore.ChatMessageQuery{
		ChatID:  fixture.chat.GetID(),
		Limit:   1000,
		OrderBy: "created_at asc",
	})
	if err != nil {
		t.Fatalf("list messages: %v", err)
	}
	return messages
}

func TestCompleteSuccessCreatesUserAndAssistantMessagesInOrder(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"Hello there!"}}
	service, fixture := newTestService(t, generator, nil)

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hi"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "Hello there!" {
		t.Fatalf("unexpected content: %q", result.Content)
	}
	if result.Debug == nil {
		t.Fatalf("expected debug metadata")
	}

	messages := listMessages(t, fixture)
	if len(messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(messages))
	}
	if messages[0].GetRole() != "user" || messages[0].GetContent() != "hi" {
		t.Errorf("first message should be the user message, got %q %q", messages[0].GetRole(), messages[0].GetContent())
	}
	if messages[1].GetRole() != "assistant" || messages[1].GetContent() != "Hello there!" {
		t.Errorf("second message should be the assistant response, got %q %q", messages[1].GetRole(), messages[1].GetContent())
	}

	if len(generator.systemLog) != 1 {
		t.Fatalf("expected one LLM call, got %d", len(generator.systemLog))
	}
	if !strings.Contains(generator.systemLog[0], "You are a test assistant.") {
		t.Errorf("system prompt missing prompt content: %q", generator.systemLog[0])
	}
	if generator.userLog[0] != "user: hi" {
		t.Errorf("unexpected user prompt: %q", generator.userLog[0])
	}
}

func TestCompleteSkipsUserPersistenceWhenAlreadyStored(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	service, fixture := newTestService(t, generator, nil)

	// Simulate the v1 dashboard flow: the client persists the user message
	// before calling completion.
	existing := agentstore.NewChatMessage()
	existing.SetChatID(fixture.chat.GetID())
	existing.SetOwnerID(fixture.ownerID)
	existing.SetRole("user")
	existing.SetContent("hi")
	existing.SetStatus(agentstore.STATUS_ACTIVE)
	if err := fixture.store.ChatMessageCreate(context.Background(), existing); err != nil {
		t.Fatalf("create message: %v", err)
	}

	_, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hi"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}

	messages := listMessages(t, fixture)
	if len(messages) != 2 {
		t.Fatalf("expected no duplicated user message, got %d messages", len(messages))
	}
	userCount := 0
	for _, m := range messages {
		if m.GetRole() == "user" {
			userCount++
		}
	}
	if userCount != 1 {
		t.Errorf("expected exactly one user message, got %d", userCount)
	}
}

func TestCompleteValidationErrors(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	service, fixture := newTestService(t, generator, nil)

	cases := []struct {
		name     string
		mutate   func(*CompletionInput)
		expected string
	}{
		{"missing chat id", func(in *CompletionInput) { in.ChatID = "" }, "chat id is required"},
		{"missing chat", func(in *CompletionInput) { in.ChatID = "missing" }, "chat not found"},
		{"wrong owner", func(in *CompletionInput) { in.OwnerID = "someone-else" }, "chat not found"},
		{"missing owner", func(in *CompletionInput) { in.OwnerID = "" }, "user is required"},
		{"missing agent", func(in *CompletionInput) { in.Agent = nil }, "agent id is required"},
		{"unknown agent", func(in *CompletionInput) { in.Agent = "missing-agent" }, "agent not found"},
		{"empty messages", func(in *CompletionInput) { in.Messages = nil }, "messages are required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := completionInput(fixture, []Message{{Role: "user", Content: "hi"}})
			tc.mutate(&input)
			_, err := service.Complete(context.Background(), input)
			if err == nil {
				t.Fatalf("expected error %q", tc.expected)
			}
			if err.Error() != tc.expected {
				t.Fatalf("expected %q, got %q", tc.expected, err.Error())
			}
			var publicErr *PublicError
			if !errors.As(err, &publicErr) {
				t.Errorf("error should be a PublicError, got %T", err)
			}
		})
	}
}

func TestCompleteMissingReferences(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	service, fixture := newTestService(t, generator, nil)
	ctx := context.Background()

	// Break the prompt reference.
	personaNoPrompt := agentstore.NewPersona()
	personaNoPrompt.SetName("No Prompt")
	personaNoPrompt.SetOwnerID(fixture.ownerID)
	personaNoPrompt.SetModelID(fixture.model.GetID())
	personaNoPrompt.SetPromptID("missing-prompt")
	if err := fixture.store.PersonaCreate(ctx, personaNoPrompt); err != nil {
		t.Fatalf("create persona: %v", err)
	}

	input := completionInput(fixture, []Message{{Role: "user", Content: "hi"}})
	input.Agent = personaNoPrompt.GetID()
	if _, err := service.Complete(ctx, input); err == nil || err.Error() != "prompt not found" {
		t.Fatalf("expected prompt not found, got %v", err)
	}

	// Break the model reference.
	input = completionInput(fixture, []Message{{Role: "user", Content: "hi"}})
	input.ModelID = "missing-model"
	if _, err := service.Complete(ctx, input); err == nil || err.Error() != "model not found" {
		t.Fatalf("expected model not found, got %v", err)
	}

	// Break the provider reference.
	modelNoProvider := agentstore.NewModel()
	modelNoProvider.SetName("No Provider")
	modelNoProvider.SetProviderID("missing-provider")
	modelNoProvider.SetProviderModelKey("key")
	modelNoProvider.SetContext(100000)
	if err := fixture.store.ModelCreate(ctx, modelNoProvider); err != nil {
		t.Fatalf("create model: %v", err)
	}
	input = completionInput(fixture, []Message{{Role: "user", Content: "hi"}})
	input.ModelID = modelNoProvider.GetID()
	if _, err := service.Complete(ctx, input); err == nil || err.Error() != "provider not found" {
		t.Fatalf("expected provider not found, got %v", err)
	}

	// Model without a provider at all.
	modelEmptyProvider := agentstore.NewModel()
	modelEmptyProvider.SetName("Empty Provider")
	modelEmptyProvider.SetProviderModelKey("key")
	modelEmptyProvider.SetContext(100000)
	if err := fixture.store.ModelCreate(ctx, modelEmptyProvider); err != nil {
		t.Fatalf("create model: %v", err)
	}
	input = completionInput(fixture, []Message{{Role: "user", Content: "hi"}})
	input.ModelID = modelEmptyProvider.GetID()
	if _, err := service.Complete(ctx, input); err == nil || err.Error() != "model provider is required" {
		t.Fatalf("expected model provider is required, got %v", err)
	}
}

func TestCompleteLLMErrorReturnsFailureContentWithDebug(t *testing.T) {
	generator := &fakeGenerator{
		outputs: []string{""},
		errors:  []error{errors.New("upstream 401 invalid key provider-secret-api-key")},
	}
	service, fixture := newTestService(t, generator, nil)

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hi"},
	}))
	if err != nil {
		t.Fatalf("LLM failure must not be a Go error: %v", err)
	}
	if result.Content != "Failed to generate response" {
		t.Fatalf("unexpected content: %q", result.Content)
	}

	debugJSON, _ := json.Marshal(result.Debug)
	if strings.Contains(string(debugJSON), "provider-secret-api-key") {
		t.Errorf("debug metadata must not contain the provider API key: %s", debugJSON)
	}
	if !strings.Contains(string(debugJSON), "[redacted]") {
		t.Errorf("expected redacted error in debug metadata: %s", debugJSON)
	}
}

func TestCompleteContextOverflow(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	service, fixture := newTestService(t, generator, nil)

	// Shrink the context window below input + output budget.
	fixture.model.SetContext(10)
	if err := fixture.store.ModelUpdate(context.Background(), fixture.model); err != nil {
		t.Fatalf("update model: %v", err)
	}

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hello there"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "Failed to generate response (context length exceeded)" {
		t.Fatalf("unexpected content: %q", result.Content)
	}
	if generator.calls != 0 {
		t.Errorf("LLM must not be called when context validation fails")
	}
}

func TestCompleteMissingContextWindowIsConfigurationError(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	service, fixture := newTestService(t, generator, nil)

	fixture.model.SetContext(0)
	if err := fixture.store.ModelUpdate(context.Background(), fixture.model); err != nil {
		t.Fatalf("update model: %v", err)
	}

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hi"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "Failed to generate response (context length exceeded)" {
		t.Fatalf("unexpected content: %q", result.Content)
	}
	debugJSON, _ := json.Marshal(result.Debug)
	if !strings.Contains(string(debugJSON), "missing context window") {
		t.Errorf("expected actionable configuration error in debug: %s", debugJSON)
	}
}

func TestCompleteToolCallWithoutMcpServers(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{`{"type":"tool_call","tool":"srv1.echo","arguments":{}}`}}
	service, fixture := newTestService(t, generator, nil)

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hi"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "tool call requested but no mcp servers are enabled for this agent" {
		t.Fatalf("unexpected content: %q", result.Content)
	}
}

func TestCompleteMalformedToolCallIsPlainText(t *testing.T) {
	malformed := []string{
		`{"type":"tool_call","tool":"no-dot"}`,
		`{"type":"tool_call"}`,
		`{"type":"other","tool":"srv.tool"}`,
		`not json at all`,
		`{"type":"tool_call","tool":".tool"}`,
	}
	for _, out := range malformed {
		generator := &fakeGenerator{outputs: []string{out}}
		service, fixture := newTestService(t, generator, nil)

		result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
			{Role: "user", Content: "hi"},
		}))
		if err != nil {
			t.Fatalf("Complete: %v", err)
		}
		if result.Content != out {
			t.Errorf("malformed tool call %q should pass through as content, got %q", out, result.Content)
		}
		if generator.calls != 1 {
			t.Errorf("expected exactly one LLM call for %q, got %d", out, generator.calls)
		}
	}
}

func TestCompletionPassesRequestContextToLLM(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	service, fixture := newTestService(t, generator, nil)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_, err := service.Complete(ctx, completionInput(fixture, []Message{
		{Role: "user", Content: "hello"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if len(generator.optionLog) != 1 {
		t.Fatalf("expected one captured LLM option set, got %d", len(generator.optionLog))
	}
	if generator.optionLog[0].Context != ctx {
		t.Fatal("request context was not propagated to the LLM options")
	}
}

func TestCompleteRejectsPrivatePersonaOwnedByAnotherUser(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	service, fixture := newTestService(t, generator, nil)
	ctx := context.Background()

	otherPrompt := agentstore.NewPrompt()
	otherPrompt.SetName("Other prompt")
	otherPrompt.SetContent("secret")
	otherPrompt.SetOwnerID("other-user")
	if err := fixture.store.PromptCreate(ctx, otherPrompt); err != nil {
		t.Fatalf("create other prompt: %v", err)
	}
	otherPersona := agentstore.NewPersona()
	otherPersona.SetName("Other persona")
	otherPersona.SetOwnerID("other-user")
	otherPersona.SetPromptID(otherPrompt.GetID())
	otherPersona.SetModelID(fixture.model.GetID())
	if err := fixture.store.PersonaCreate(ctx, otherPersona); err != nil {
		t.Fatalf("create other persona: %v", err)
	}

	input := completionInput(fixture, []Message{{Role: "user", Content: "hi"}})
	input.Agent = otherPersona.GetID()
	if _, err := service.Complete(ctx, input); err == nil || err.Error() != "agent not found" {
		t.Fatalf("expected agent not found for cross-user private persona, got %v", err)
	}
}

func TestCompleteAllowsGlobalPersonaAndRejectsPrivatePrompt(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	service, fixture := newTestService(t, generator, nil)
	ctx := context.Background()

	globalPrompt := agentstore.NewPrompt()
	globalPrompt.SetName("Global prompt")
	globalPrompt.SetContent("shared")
	globalPrompt.SetOwnerID("admin-user")
	globalPrompt.SetIsGlobal(true)
	if err := fixture.store.PromptCreate(ctx, globalPrompt); err != nil {
		t.Fatalf("create global prompt: %v", err)
	}
	globalPersona := agentstore.NewPersona()
	globalPersona.SetName("Global persona")
	globalPersona.SetOwnerID("admin-user")
	globalPersona.SetIsGlobal(true)
	globalPersona.SetPromptID(globalPrompt.GetID())
	globalPersona.SetModelID(fixture.model.GetID())
	if err := fixture.store.PersonaCreate(ctx, globalPersona); err != nil {
		t.Fatalf("create global persona: %v", err)
	}

	input := completionInput(fixture, []Message{{Role: "user", Content: "hi"}})
	input.Agent = globalPersona.GetID()
	if _, err := service.Complete(ctx, input); err != nil {
		t.Fatalf("global persona completion failed: %v", err)
	}

	privatePrompt := agentstore.NewPrompt()
	privatePrompt.SetName("Other private prompt")
	privatePrompt.SetContent("secret")
	privatePrompt.SetOwnerID("other-user")
	if err := fixture.store.PromptCreate(ctx, privatePrompt); err != nil {
		t.Fatalf("create private prompt: %v", err)
	}
	globalPersona.SetPromptID(privatePrompt.GetID())
	if err := fixture.store.PersonaUpdate(ctx, globalPersona); err != nil {
		t.Fatalf("update global persona: %v", err)
	}
	if _, err := service.Complete(ctx, input); err == nil || err.Error() != "prompt not found" {
		t.Fatalf("expected prompt not found for cross-user private prompt, got %v", err)
	}
}
