package chatcompletion

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/mcpclient"
	"project/internal/testutils"
	"project/pkg/agentstore"
)

func newFakeJSONRPCServer(t *testing.T, handler func(map[string]any) any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(handler(request))
	}))
}

func mcpFixture(t *testing.T, generator *fakeGenerator, invoker ToolInvoker) (*Service, *testFixture, agentstore.McpServerInterface) {
	t.Helper()
	service, fixture := newTestService(t, generator, invoker)

	server := agentstore.NewMcpServer()
	server.SetName("Test MCP")
	server.SetBaseURL("http://127.0.0.1:1/mcp")
	server.SetEnabled(true)
	if err := fixture.store.McpCreate(context.Background(), server); err != nil {
		t.Fatalf("create mcp server: %v", err)
	}

	fixture.persona.SetMcpServerIDs([]string{server.GetID()})
	if err := fixture.store.PersonaUpdate(context.Background(), fixture.persona); err != nil {
		t.Fatalf("update persona: %v", err)
	}
	return service, fixture, server
}

func TestToolLoopInvokesToolFeedsBackAndStops(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{
		"placeholder",
		"final answer",
	}}
	invoker := &fakeToolInvoker{
		results: map[string]mcpclient.CallToolResult{},
	}
	service, fixture, srv := mcpFixture(t, generator, invoker)

	// The script contains the real server ID.
	generator.outputs[0] = `{"type":"tool_call","tool":"` + srv.GetID() + `.echo","arguments":{"text":"hello"}}`

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "use the tool"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "final answer" {
		t.Fatalf("unexpected content: %q", result.Content)
	}

	if len(invoker.calls) != 1 {
		t.Fatalf("expected one tool invocation, got %d", len(invoker.calls))
	}
	if invoker.calls[0].ServerID != srv.GetID() || invoker.calls[0].ToolName != "echo" {
		t.Errorf("unexpected invocation: %#v", invoker.calls[0])
	}
	if invoker.calls[0].Arguments != `{"text":"hello"}` {
		t.Errorf("arguments not forwarded: %q", invoker.calls[0].Arguments)
	}

	// The tool result must be fed back into the conversation for round two.
	if len(generator.userLog) != 2 {
		t.Fatalf("expected two LLM rounds, got %d", len(generator.userLog))
	}
	if !strings.Contains(generator.userLog[1], "tool_result: ") {
		t.Errorf("second round missing tool_result feedback: %q", generator.userLog[1])
	}

	// Tool call details must survive in the final debug metadata.
	debugJSON, _ := json.Marshal(result.Debug)
	if !strings.Contains(string(debugJSON), "mcp_calls") {
		t.Errorf("debug metadata missing mcp_calls: %s", debugJSON)
	}
	if !strings.Contains(string(debugJSON), srv.GetID()) {
		t.Errorf("debug metadata missing server id: %s", debugJSON)
	}
}

func TestToolLoopStopsAtMaxToolCalls(t *testing.T) {
	generator := &fakeGenerator{}
	invoker := &fakeToolInvoker{}
	service, fixture, srv := mcpFixture(t, generator, invoker)

	// Every round requests another tool call.
	generator.outputs = []string{
		`{"type":"tool_call","tool":"` + srv.GetID() + `.echo","arguments":{}}`,
	}

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "loop forever"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "tool call limit reached" {
		t.Fatalf("unexpected content: %q", result.Content)
	}

	// Indices 0,1,2 execute tools; index 3 (== maxToolCalls) stops the loop.
	if len(invoker.calls) != maxToolCalls {
		t.Errorf("expected %d tool invocations, got %d", maxToolCalls, len(invoker.calls))
	}
	if generator.calls != maxToolCalls+1 {
		t.Errorf("expected %d LLM rounds, got %d", maxToolCalls+1, generator.calls)
	}
}

func TestToolLoopDisabledServerFeedsErrorBack(t *testing.T) {
	generator := &fakeGenerator{}
	invoker := &fakeToolInvoker{}
	service, fixture, srv := mcpFixture(t, generator, invoker)

	srv.SetEnabled(false)
	if err := fixture.store.McpUpdate(context.Background(), srv); err != nil {
		t.Fatalf("update server: %v", err)
	}

	generator.outputs = []string{
		`{"type":"tool_call","tool":"` + srv.GetID() + `.echo","arguments":{}}`,
		"recovered answer",
	}

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "use the tool"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "recovered answer" {
		t.Fatalf("unexpected content: %q", result.Content)
	}
	if len(invoker.calls) != 0 {
		t.Errorf("disabled server must not be invoked, got %d calls", len(invoker.calls))
	}
	if len(generator.userLog) < 2 || !strings.Contains(generator.userLog[1], "tool_result: mcp server is disabled") {
		t.Errorf("expected disabled error fed back, got %#v", generator.userLog)
	}
}

func TestToolLoopMcpErrorIsFedBackAndRecorded(t *testing.T) {
	generator := &fakeGenerator{}
	invoker := &fakeToolInvoker{errors: map[string]error{}}
	service, fixture, srv := mcpFixture(t, generator, invoker)

	key := srv.GetID() + ".explode"
	invoker.errors[key] = errors.New("connection refused")

	generator.outputs = []string{
		`{"type":"tool_call","tool":"` + srv.GetID() + `.explode","arguments":{}}`,
		"error-aware answer",
	}

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "use the tool"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "error-aware answer" {
		t.Fatalf("unexpected content: %q", result.Content)
	}
	if len(generator.userLog) < 2 || !strings.Contains(generator.userLog[1], "tool_result: connection refused") {
		t.Errorf("expected MCP error fed back, got %#v", generator.userLog)
	}
	debugJSON, _ := json.Marshal(result.Debug)
	if !strings.Contains(string(debugJSON), "mcp_errors") {
		t.Errorf("debug metadata missing mcp_errors: %s", debugJSON)
	}
}

func TestToolLoopServerNotInPersonaListIsRejected(t *testing.T) {
	generator := &fakeGenerator{}
	invoker := &fakeToolInvoker{}
	service, fixture, _ := mcpFixture(t, generator, invoker)

	generator.outputs = []string{
		`{"type":"tool_call","tool":"unknown-server.echo","arguments":{}}`,
		"final",
	}

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "use the tool"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if len(invoker.calls) != 0 {
		t.Errorf("unlisted server must not be invoked")
	}
	if len(generator.userLog) < 2 || !strings.Contains(generator.userLog[1], "tool_result: mcp server is not enabled for this agent") {
		t.Errorf("expected not-enabled feedback, got %#v", generator.userLog)
	}
	if result.Content != "final" {
		t.Errorf("unexpected content: %q", result.Content)
	}
}

func TestToolLoopSystemPromptContainsToolInstruction(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"plain answer"}}
	service, fixture, _ := mcpFixture(t, generator, &fakeToolInvoker{})

	_, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hi"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if len(generator.systemLog) != 1 {
		t.Fatalf("expected one LLM call")
	}
	if !strings.Contains(generator.systemLog[0], `"type":"tool_call"`) {
		t.Errorf("system prompt missing v1 tool instruction: %q", generator.systemLog[0])
	}
}

func TestSystemPromptWithoutMcpOmitsToolInstruction(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"plain answer"}}
	service, fixture := newTestService(t, generator, nil)

	_, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "hi"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if strings.Contains(generator.systemLog[0], "tool_call") {
		t.Errorf("system prompt must not contain tool instruction without MCP servers: %q", generator.systemLog[0])
	}
}

// TestToolLoopEndToEndWithFakeMcpHTTPServer exercises the production
// invoker path (mcptools + internal/mcpclient) against a real httptest
// JSON-RPC server, proving the T03/T07 shared client integration rather
// than only the fake-invoker seam.
func TestToolLoopEndToEndWithFakeMcpHTTPServer(t *testing.T) {
	var sawMethod string
	var sawParams map[string]any
	fake := newFakeJSONRPCServer(t, func(request map[string]any) any {
		sawMethod, _ = request["method"].(string)
		sawParams, _ = request["params"].(map[string]any)
		return map[string]any{
			"jsonrpc": "2.0",
			"id":      "1",
			"result": map[string]any{
				"content": []map[string]any{{"type": "text", "text": "real tool output"}},
			},
		}
	})
	defer fake.Close()

	generator := &fakeGenerator{}
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
	fixture := seedCompletionFixture(t, application, "user-e2e", nil)

	server := agentstore.NewMcpServer()
	server.SetName("Real-ish MCP")
	server.SetBaseURL(fake.URL)
	server.SetEnabled(true)
	if err := fixture.store.McpCreate(context.Background(), server); err != nil {
		t.Fatalf("create server: %v", err)
	}
	fixture.persona.SetMcpServerIDs([]string{server.GetID()})
	if err := fixture.store.PersonaUpdate(context.Background(), fixture.persona); err != nil {
		t.Fatalf("update persona: %v", err)
	}

	generator.outputs = []string{
		`{"type":"tool_call","tool":"` + server.GetID() + `.echo","arguments":{"text":"ping"}}`,
		"done with tools",
	}

	// No invoker injection: the production McpToolInvoker is used.
	service := NewService(application, WithLLMFactory(&fakeLLMFactory{generator: generator}))

	result, err := service.Complete(context.Background(), completionInput(fixture, []Message{
		{Role: "user", Content: "use the real tool"},
	}))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Content != "done with tools" {
		t.Fatalf("unexpected content: %q", result.Content)
	}
	if sawMethod != "tools/call" {
		t.Errorf("expected tools/call JSON-RPC method, got %q", sawMethod)
	}
	if sawParams == nil || sawParams["name"] != "echo" {
		t.Errorf("unexpected tool call params: %#v", sawParams)
	}
	if len(generator.userLog) < 2 || !strings.Contains(generator.userLog[1], "real tool output") {
		t.Errorf("tool output must be fed back: %#v", generator.userLog)
	}
}
