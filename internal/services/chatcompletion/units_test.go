package chatcompletion

import (
	"context"
	"errors"
	"testing"

	"project/internal/testutils"
	"project/pkg/agentstore"
)

func TestCompleteLLMFactoryReceivesProviderConfig(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	factory := &fakeLLMFactory{generator: generator}
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	fixture := seedCompletionFixture(t, application, "user-factory", nil)
	service := NewService(application, WithLLMFactory(factory))

	_, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hi"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if len(factory.configs) != 1 {
		t.Fatalf("expected one factory call, got %d", len(factory.configs))
	}
	cfg := factory.configs[0]
	if cfg.APIKey != "provider-secret-api-key" {
		t.Errorf("factory did not receive provider API key")
	}
	if cfg.APIURL != "https://provider.example.com" {
		t.Errorf("factory did not receive provider API URL: %q", cfg.APIURL)
	}
	if cfg.ModelKey != "test-model-key" {
		t.Errorf("factory did not receive provider model key: %q", cfg.ModelKey)
	}
}

func TestCompleteMissingModelProviderKey(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	service, fixture := newTestService(t, generator, nil)
	ctx := context.Background()

	modelNoKey := agentstore.NewModel()
	modelNoKey.SetName("No Key")
	modelNoKey.SetProviderID(fixture.provider.GetID())
	modelNoKey.SetContext(100000)
	if err := fixture.store.ModelCreate(ctx, modelNoKey); err != nil {
		t.Fatalf("create model: %v", err)
	}

	input := completionInput(fixture, []Message{{Role: "user", Content: "hi"}})
	input.ModelID = modelNoKey.GetID()
	if _, err := service.Complete(ctx, input); err == nil || err.Error() != "model provider key is required" {
		t.Fatalf("expected model provider key is required, got %v", err)
	}
}

func TestCompleteLLMFactoryFailure(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	fixture := seedCompletionFixture(t, application, "user-factory-fail", nil)
	service := NewService(application, WithLLMFactory(&fakeLLMFactory{err: errors.New("boom")}))

	_, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hi"},
	}))
	if err == nil || err.Error() != "failed to initialize llm engine" {
		t.Fatalf("expected failed to initialize llm engine, got %v", err)
	}
}

func TestCompleteDefaultFactoryUsesMockInTestingEnv(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	fixture := seedCompletionFixture(t, application, "user-mock", nil)
	// No injected factory: the production default must use the mock
	// provider in the testing environment, matching v1.
	service := NewService(application)

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hi"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "mock response" {
		t.Fatalf("expected v1 mock response, got %q", result.Content)
	}
}

func TestCompleteReplaceableTokenCounter(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	_, fixture := newTestService(t, generator, nil)

	service := NewService(fixture.app,
		WithLLMFactory(&fakeLLMFactory{generator: generator}),
		WithTokenCounter(tokenCounterFunc(func(text string) int { return 1 << 30 })),
	)

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hi"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "Failed to generate response (context length exceeded)" {
		t.Fatalf("replaceable counter must drive validation, got %q", result.Content)
	}
}

type tokenCounterFunc func(text string) int

func (f tokenCounterFunc) CountTokens(text string) int { return f(text) }

func TestParseToolCallAndPromptBuilders(t *testing.T) {
	serverID, toolName, args, ok := parseToolCall(`{"type":"tool_call","tool":"srv.echo","arguments":{"a":1}}`)
	if !ok || serverID != "srv" || toolName != "echo" || string(args) != `{"a":1}` {
		t.Errorf("valid tool call not parsed: %q %q %q %v", serverID, toolName, args, ok)
	}
	if _, _, _, ok := parseToolCall(""); ok {
		t.Errorf("empty string is not a tool call")
	}
	if _, _, _, ok := parseToolCall(`{"type":"tool_call","tool":"a.b.c"}`); !ok {
		t.Errorf("splitN compatibility: tool names may contain dots")
	}

	if got := buildChatPrompt([]Message{{Role: "user", Content: "hello"}, {Role: "assistant", Content: "hi"}}); got != "user: hello\nassistant: hi" {
		t.Errorf("unexpected prompt: %q", got)
	}
	if got := buildChatPrompt([]Message{{Role: "", Content: "x"}, {Role: "user", Content: ""}}); got != "" {
		t.Errorf("empty role/content must be skipped: %q", got)
	}
	if got := extractAgentID("agent123"); got != "agent123" {
		t.Errorf("string agent: %q", got)
	}
	if got := extractAgentID(map[string]any{"id": "agent456"}); got != "agent456" {
		t.Errorf("map agent: %q", got)
	}
	if got := extractAgentID(123); got != "" {
		t.Errorf("non-string agent must be empty: %q", got)
	}
	if (wordTokenCounter{}).CountTokens("hello, world!") != 4 {
		t.Errorf("v1 token count compatibility broken")
	}
}
