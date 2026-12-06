package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"project/internal/app"
	"project/internal/config"
	"project/internal/testutils"
	"project/pkg/agentstore"

	"github.com/dracory/api"
	"github.com/dracory/rtr"
	"github.com/dracory/userstore"
)

type mcpAPIResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"`
}

func setupMcpTestApp() app.AppInterface {
	return testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
		testutils.WithVaultStore(true, "test-key"),
	)
}

func seedMcpAuthToken(t *testing.T, application app.AppInterface, administrator bool) string {
	t.Helper()
	userID := "mcp-user"
	if administrator {
		userID = "mcp-admin"
	}
	user, err := testutils.SeedCompletedUser(application.GetUserStore(), userID)
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if administrator {
		user.SetRole(userstore.USER_ROLE_ADMINISTRATOR)
		if err := application.GetUserStore().UserUpdate(context.Background(), user); err != nil {
			t.Fatalf("promote user: %v", err)
		}
	}
	session, err := testutils.SeedSession(
		application.GetSessionStore(),
		httptest.NewRequest(http.MethodGet, "/", nil),
		user,
		3600,
	)
	if err != nil {
		t.Fatalf("seed session: %v", err)
	}
	return session.GetKey()
}

func mcpRouter(application app.AppInterface) http.Handler {
	router := rtr.NewRouter()
	for _, route := range Routes(application) {
		router.AddRoute(route)
	}
	return router
}

func callMcpEndpoint(application app.AppInterface, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	res := httptest.NewRecorder()
	mcpRouter(application).ServeHTTP(res, req)
	return res
}

func decodeMcpResponse(t *testing.T, body string) mcpAPIResponse {
	t.Helper()
	response := mcpAPIResponse{}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("response is not JSON: %v; body: %s", err, body)
	}
	return response
}

func mcpFromResponse(t *testing.T, response mcpAPIResponse) map[string]any {
	t.Helper()
	server, ok := response.Data["mcp"].(map[string]any)
	if !ok {
		t.Fatalf("mcp missing from response data: %#v", response.Data)
	}
	return server
}

func createMcpServerRecord(
	t *testing.T,
	application app.AppInterface,
	baseURL string,
	enabled bool,
) agentstore.McpServerInterface {
	t.Helper()
	server := agentstore.NewMcpServer()
	server.SetName("test server")
	server.SetTransport("http")
	server.SetBaseURL(baseURL)
	server.SetEnabled(enabled)
	if err := application.GetAgentStore().McpCreate(context.Background(), server); err != nil {
		t.Fatalf("create MCP server: %v", err)
	}
	return server
}

func storeSecretForServer(
	t *testing.T,
	application app.AppInterface,
	server agentstore.McpServerInterface,
	apiKey string,
) {
	t.Helper()
	token, err := application.GetVaultStore().TokenUpsert(
		context.Background(), "", apiKey, application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("store API key: %v", err)
	}
	server.SetAPIKeyToken(token)
	if err := application.GetAgentStore().McpUpdate(context.Background(), server); err != nil {
		t.Fatalf("update MCP server secret token: %v", err)
	}
}

func storeHeadersForServer(
	t *testing.T,
	application app.AppInterface,
	server agentstore.McpServerInterface,
	headers map[string]string,
) {
	t.Helper()
	serialized, err := json.Marshal(headers)
	if err != nil {
		t.Fatalf("marshal headers: %v", err)
	}
	token, err := application.GetVaultStore().TokenUpsert(
		context.Background(), server.GetHeadersToken(), string(serialized), application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		t.Fatalf("store headers: %v", err)
	}
	server.SetHeadersToken(token)
	if err := application.GetAgentStore().McpUpdate(context.Background(), server); err != nil {
		t.Fatalf("update MCP server headers token: %v", err)
	}
}

func TestRoutes(t *testing.T) {
	application := setupMcpTestApp()
	routes := Routes(application)
	if len(routes) != 6 {
		t.Fatalf("len(Routes) = %d, want 6", len(routes))
	}

	tests := []struct {
		name string
		path string
	}{
		{name: "API > MCP List", path: "/api/mcp-list"},
		{name: "API > MCP Create", path: "/api/mcp-create"},
		{name: "API > MCP Update", path: "/api/mcp-update"},
		{name: "API > MCP Soft Delete", path: "/api/mcp-soft-delete"},
		{name: "API > MCP Tool List", path: "/api/mcp-tool-list"},
		{name: "API > MCP Tool Call", path: "/api/mcp-tool-call"},
	}
	for i, tc := range tests {
		if routes[i].GetName() != tc.name || routes[i].GetPath() != tc.path ||
			routes[i].GetMethod() != http.MethodPost || len(routes[i].GetBeforeMiddlewares()) != 1 {
			t.Errorf("route %d mismatch: name=%q path=%q method=%q middlewares=%d",
				i, routes[i].GetName(), routes[i].GetPath(), routes[i].GetMethod(),
				len(routes[i].GetBeforeMiddlewares()))
		}
	}
}

func TestMcpEndpointsRequireAuthentication(t *testing.T) {
	application := setupMcpTestApp()
	paths := []string{
		"/api/mcp-create",
		"/api/mcp-list",
		"/api/mcp-update",
		"/api/mcp-soft-delete",
		"/api/mcp-tool-list",
		"/api/mcp-tool-call",
	}
	expected := api.Error("Authorization token required").ToString()
	for _, path := range paths {
		res := callMcpEndpoint(application, path, "", `{}`)
		if res.Body.String() != expected {
			t.Errorf("%s body = %q, want %q", path, res.Body.String(), expected)
		}
	}
}

func TestMcpControllerValidation(t *testing.T) {
	application := setupMcpTestApp()
	admin := userstore.NewUser().SetID("admin").SetRole(userstore.USER_ROLE_ADMINISTRATOR)
	adminCtx := context.WithValue(context.Background(), config.APIAuthenticatedUserContextKey{}, admin)

	tests := []struct {
		name     string
		body     string
		handler  func(http.ResponseWriter, *http.Request) string
		message  string
		useAdmin bool
	}{
		{
			name:    "create requires authenticated user when called directly",
			body:    `{}`,
			handler: NewMcpCreateController(application).Handler,
			message: "user is required",
		},
		{
			name:     "update missing id",
			body:     `{}`,
			handler:  NewMcpUpdateController(application).Handler,
			message:  "id is required",
			useAdmin: true,
		},
		{
			name:     "soft delete missing id",
			body:     `{}`,
			handler:  NewMcpSoftDeleteController(application).Handler,
			message:  "id is required",
			useAdmin: true,
		},
		{
			name:    "tool call missing server id",
			body:    `{}`,
			handler: NewMcpToolCallController(application).Handler,
			message: "serverId is required",
		},
		{
			name:    "tool call missing tool name",
			body:    `{"serverId":"server-1"}`,
			handler: NewMcpToolCallController(application).Handler,
			message: "toolName is required",
		},
		{
			name:    "tool call rejects scalar arguments",
			body:    `{"serverId":"server-1","toolName":"echo","arguments":"bad"}`,
			handler: NewMcpToolCallController(application).Handler,
			message: "arguments must be a JSON object",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			if tc.useAdmin {
				req = req.WithContext(adminCtx)
			}
			out := tc.handler(httptest.NewRecorder(), req)
			response := decodeMcpResponse(t, out)
			if response.Status != "error" || response.Message != tc.message {
				t.Errorf("response = (%q, %q), want error %q", response.Status, response.Message, tc.message)
			}
		})
	}
}

func TestMcpControllersAgentStoreRequired(t *testing.T) {
	application := setupMcpTestApp()
	application.SetAgentStore(nil)
	controllers := []func(http.ResponseWriter, *http.Request) string{
		NewMcpCreateController(application).Handler,
		NewMcpListController(application).Handler,
		NewMcpUpdateController(application).Handler,
		NewMcpSoftDeleteController(application).Handler,
		NewMcpToolListController(application).Handler,
		NewMcpToolCallController(application).Handler,
	}
	expected := api.Error("agent store is required").ToString()
	for i, handler := range controllers {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
		if out := handler(httptest.NewRecorder(), req); out != expected {
			t.Errorf("controller %d body = %q, want %q", i, out, expected)
		}
	}
}

func TestMcpLifecycleRoundTripSoftDeleteAndSecretRedaction(t *testing.T) {
	application := setupMcpTestApp()
	token := seedMcpAuthToken(t, application, true)
	headerSecret := "header-secret-never-leak"
	apiSecret := "api-secret-never-leak"

	createBody := `{
		"title":"Legacy title name",
		"description":"test server",
		"transport":"http",
		"base_url":"http://example.test/mcp",
		"headers":{"X-Custom-Auth":"` + headerSecret + `"},
		"api_key":"` + apiSecret + `",
		"enabled":true
	}`
	createRes := callMcpEndpoint(application, "/api/mcp-create", token, createBody)
	if strings.Contains(createRes.Body.String(), headerSecret) || strings.Contains(createRes.Body.String(), apiSecret) {
		t.Fatal("create response leaked secrets")
	}
	createResponse := decodeMcpResponse(t, createRes.Body.String())
	if createResponse.Status != "success" {
		t.Fatalf("create failed: %s", createRes.Body.String())
	}
	created := mcpFromResponse(t, createResponse)
	if created["name"] != "Legacy title name" || created["enabled"] != agentstore.YES ||
		created["api_key_set"] != true || created["headers_token"] == "" {
		t.Errorf("unexpected created MCP response: %#v", created)
	}
	if _, exists := created["headers"]; exists {
		t.Errorf("headers object must not be serialized: %#v", created)
	}
	serverID, _ := created["id"].(string)
	if serverID == "" {
		t.Fatal("created server ID is empty")
	}

	listRes := callMcpEndpoint(application, "/api/mcp-list", token, `{}`)
	if strings.Contains(listRes.Body.String(), headerSecret) || strings.Contains(listRes.Body.String(), apiSecret) {
		t.Fatal("list response leaked secrets")
	}
	listResponse := decodeMcpResponse(t, listRes.Body.String())
	items, ok := listResponse.Data["items"].([]any)
	if !ok || len(items) != 1 || listResponse.Data["total"] != float64(1) {
		t.Fatalf("unexpected list response: %#v", listResponse.Data)
	}

	updateBody, _ := json.Marshal(map[string]any{
		"id":          serverID,
		"name":        "Updated server",
		"description": "updated description",
		"transport":   "http",
		"base_url":    "http://updated.example.test/mcp",
		"enabled":     "no",
	})
	updateRes := callMcpEndpoint(application, "/api/mcp-update", token, string(updateBody))
	updated := mcpFromResponse(t, decodeMcpResponse(t, updateRes.Body.String()))
	if updated["name"] != "Updated server" || updated["description"] != "updated description" ||
		updated["base_url"] != "http://updated.example.test/mcp" || updated["enabled"] != agentstore.NO {
		t.Errorf("unexpected update response: %#v", updated)
	}

	deleteBody, _ := json.Marshal(map[string]string{"id": serverID})
	deleteRes := callMcpEndpoint(application, "/api/mcp-soft-delete", token, string(deleteBody))
	if response := decodeMcpResponse(t, deleteRes.Body.String()); response.Status != "success" {
		t.Fatalf("soft delete failed: %s", deleteRes.Body.String())
	}
	listAfterDelete := decodeMcpResponse(t, callMcpEndpoint(application, "/api/mcp-list", token, `{}`).Body.String())
	if listAfterDelete.Data["total"] != float64(0) {
		t.Errorf("list total after soft delete = %v, want 0", listAfterDelete.Data["total"])
	}
	stored, err := application.GetAgentStore().McpFindByID(context.Background(), serverID)
	if err != nil || stored == nil {
		t.Fatalf("stored server lookup = (%v, %v)", stored, err)
	}
	if !isSoftDeletedRecord(stored.GetSoftDeletedAt()) {
		t.Errorf("stored server is not soft-deleted: %#v", stored)
	}
}

func TestMcpCreateDefaultsNameToIDAndEnabledToNo(t *testing.T) {
	application := setupMcpTestApp()
	token := seedMcpAuthToken(t, application, true)
	res := callMcpEndpoint(application, "/api/mcp-create", token, `{"base_url":"http://example.test/mcp"}`)
	response := decodeMcpResponse(t, res.Body.String())
	if response.Status != "success" {
		t.Fatalf("create failed: %s", res.Body.String())
	}
	created := mcpFromResponse(t, response)
	if created["id"] == "" || created["name"] != created["id"] {
		t.Errorf("default name does not fall back to ID: %#v", created)
	}
	if created["enabled"] != agentstore.NO {
		t.Errorf("default enabled = %v, want %q", created["enabled"], agentstore.NO)
	}
}

func TestMcpUpdateNotFoundAndSecretClearing(t *testing.T) {
	application := setupMcpTestApp()
	token := seedMcpAuthToken(t, application, true)

	response := decodeMcpResponse(t, callMcpEndpoint(application, "/api/mcp-update", token, `{"id":"missing"}`).Body.String())
	if response.Status != "error" || response.Message != "mcp server not found" {
		t.Errorf("update missing response = (%q, %q)", response.Status, response.Message)
	}

	server := createMcpServerRecord(t, application, "http://example.test/mcp", true)
	storeSecretForServer(t, application, server, "secret-to-clear")
	storeHeadersForServer(t, application, server, map[string]string{"X-Test": "header-to-clear"})
	body, _ := json.Marshal(map[string]any{"id": server.GetID(), "api_key": "", "headers": map[string]string{}})
	clearRes := callMcpEndpoint(application, "/api/mcp-update", token, string(body))
	if response := decodeMcpResponse(t, clearRes.Body.String()); response.Status != "success" {
		t.Fatalf("clearing update failed: %s", clearRes.Body.String())
	}
	stored, err := application.GetAgentStore().McpFindByID(context.Background(), server.GetID())
	if err != nil || stored == nil {
		t.Fatalf("stored server lookup = (%v, %v)", stored, err)
	}
	if stored.GetAPIKeyToken() != "" || stored.GetHeadersToken() != "" {
		t.Errorf("secret tokens were not cleared: headers=%q api=%q", stored.GetHeadersToken(), stored.GetAPIKeyToken())
	}
}

func TestMcpSoftDeleteRequiresAdmin(t *testing.T) {
	application := setupMcpTestApp()
	token := seedMcpAuthToken(t, application, false)
	server := createMcpServerRecord(t, application, "http://example.test/mcp", true)
	body, _ := json.Marshal(map[string]string{"id": server.GetID()})
	res := callMcpEndpoint(application, "/api/mcp-soft-delete", token, string(body))
	response := decodeMcpResponse(t, res.Body.String())
	if response.Status != "unauthorized" || response.Message != "admin is required" {
		t.Errorf("response = (%q, %q), want unauthorized admin is required", response.Status, response.Message)
	}
}

func newJSONRPCMcpServer(t *testing.T, handler func(map[string]any) any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		result := handler(request)
		_ = json.NewEncoder(w).Encode(result)
	}))
}

func TestMcpToolListSuccessReturnsSchemasAndUsesSecretHeaders(t *testing.T) {
	application := setupMcpTestApp()
	token := seedMcpAuthToken(t, application, false)
	secret := "tool-list-secret-never-leak"
	var sawAuthorization string

	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuthorization = r.Header.Get("Authorization")
		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request["method"] != "tools/list" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      "1",
			"result": map[string]any{"tools": []map[string]any{{
				"name":        "echo",
				"description": "Echo input",
				"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string"}}},
			}}},
		})
	}))
	defer fake.Close()

	server := createMcpServerRecord(t, application, fake.URL, true)
	storeSecretForServer(t, application, server, secret)

	res := callMcpEndpoint(application, "/api/mcp-tool-list", token, `{}`)
	if strings.Contains(res.Body.String(), secret) {
		t.Fatal("tool list response leaked secret")
	}
	response := decodeMcpResponse(t, res.Body.String())
	if response.Status != "success" {
		t.Fatalf("tool list failed: %s", res.Body.String())
	}
	if sawAuthorization != "Bearer "+secret {
		t.Error("Authorization header did not contain the expected Bearer credential")
	}
	tools, ok := response.Data["tools"].([]any)
	if !ok || len(tools) != 1 {
		t.Fatalf("tools = %#v, want one tool", response.Data["tools"])
	}
	tool, ok := tools[0].(map[string]any)
	if !ok || tool["name"] != server.GetID()+".echo" || tool["serverId"] != server.GetID() ||
		tool["description"] != "Echo input" {
		t.Fatalf("unexpected tool descriptor: %#v", tool)
	}
	schema, ok := tool["inputSchema"].(map[string]any)
	if !ok || schema["type"] != "object" {
		t.Errorf("input schema did not round-trip: %#v", tool["inputSchema"])
	}
}

func TestMcpToolCallSuccessForwardsArgumentsAndReturnsContent(t *testing.T) {
	application := setupMcpTestApp()
	token := seedMcpAuthToken(t, application, false)
	secret := "tool-call-secret-never-leak"
	headerSecret := "tool-call-header-secret-never-leak"
	var sawName, sawArguments, sawAuthorization, sawCustomHeader string

	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuthorization = r.Header.Get("Authorization")
		sawCustomHeader = r.Header.Get("X-Custom-Auth")
		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request["method"] != "tools/call" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		params, _ := request["params"].(map[string]any)
		sawName, _ = params["name"].(string)
		arguments, _ := json.Marshal(params["arguments"])
		sawArguments = string(arguments)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      "1",
			"result": map[string]any{
				"content": []map[string]any{{"type": "text", "text": "hello"}},
				"isError": false,
			},
		})
	}))
	defer fake.Close()

	server := createMcpServerRecord(t, application, fake.URL, true)
	storeSecretForServer(t, application, server, secret)
	storeHeadersForServer(t, application, server, map[string]string{"X-Custom-Auth": headerSecret})
	body, _ := json.Marshal(map[string]any{
		"serverId":  server.GetID(),
		"toolName":  "echo",
		"arguments": map[string]any{"text": "hello"},
	})
	res := callMcpEndpoint(application, "/api/mcp-tool-call", token, string(body))
	if strings.Contains(res.Body.String(), secret) || strings.Contains(res.Body.String(), headerSecret) {
		t.Fatal("tool call response leaked secret")
	}
	response := decodeMcpResponse(t, res.Body.String())
	if response.Status != "success" {
		t.Fatalf("tool call failed: %s", res.Body.String())
	}
	if sawAuthorization != "Bearer "+secret || sawCustomHeader != headerSecret ||
		sawName != "echo" || sawArguments != `{"text":"hello"}` {
		t.Errorf("forwarding mismatch: authMatch=%t customMatch=%t name=%q arguments=%q",
			sawAuthorization == "Bearer "+secret, sawCustomHeader == headerSecret, sawName, sawArguments)
	}
	result, ok := response.Data["result"].(map[string]any)
	if !ok || result["isError"] != false {
		t.Fatalf("result missing or invalid: %#v", response.Data["result"])
	}
	content, ok := result["content"].([]any)
	if !ok || len(content) != 1 {
		t.Fatalf("content = %#v, want one item", result["content"])
	}
	first, _ := content[0].(map[string]any)
	if first["type"] != "text" || first["text"] != "hello" {
		t.Errorf("content did not round-trip: %#v", first)
	}
}

func TestMcpToolCallErrorBehaviors(t *testing.T) {
	secret := "shared-secret-never-leak"
	tests := []struct {
		name          string
		serverHandler http.HandlerFunc
		useURL        string
		wantContains  string
	}{
		{
			name: "malformed JSON-RPC response",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{not-json`))
			},
			wantContains: "malformed JSON-RPC response",
		},
		{
			name: "JSON-RPC error is redacted",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      "1",
					"error":   map[string]any{"code": -32000, "message": "upstream failed with " + secret},
				})
			},
			wantContains: "JSON-RPC error -32000",
		},
		{
			name:         "unreachable server",
			useURL:       "http://127.0.0.1:1/mcp",
			wantContains: "transport error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupMcpTestApp()
			baseURL := tc.useURL
			if tc.serverHandler != nil {
				fake := httptest.NewServer(tc.serverHandler)
				defer fake.Close()
				baseURL = fake.URL
			}
			server := createMcpServerRecord(t, application, baseURL, true)
			storeSecretForServer(t, application, server, secret)
			body, _ := json.Marshal(map[string]any{
				"serverId": server.GetID(), "toolName": "echo", "arguments": map[string]any{},
			})
			out := NewMcpToolCallController(application).Handler(
				httptest.NewRecorder(),
				httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body))),
			)
			if strings.Contains(out, secret) {
				t.Fatal("error response leaked secret")
			}
			response := decodeMcpResponse(t, out)
			if response.Status != "error" || !strings.Contains(response.Message, tc.wantContains) {
				t.Errorf("response = (%q, %q), want error containing %q", response.Status, response.Message, tc.wantContains)
			}
		})
	}
}

func TestMcpToolCallTimeoutIsBounded(t *testing.T) {
	application := setupMcpTestApp()
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": "1", "result": map[string]any{}})
	}))
	defer fake.Close()

	server := createMcpServerRecord(t, application, fake.URL, true)
	body, _ := json.Marshal(map[string]any{
		"serverId": server.GetID(), "toolName": "echo", "arguments": map[string]any{},
	})
	controller := NewMcpToolCallController(application)
	controller.clientTimeout = 30 * time.Millisecond
	controller.requestTimeout = 60 * time.Millisecond

	started := time.Now()
	out := controller.Handler(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body))),
	)
	elapsed := time.Since(started)
	response := decodeMcpResponse(t, out)
	if response.Status != "error" || !strings.Contains(response.Message, "transport error") {
		t.Fatalf("timeout response = (%q, %q), want transport error", response.Status, response.Message)
	}
	if elapsed >= 180*time.Millisecond {
		t.Errorf("timeout was not bounded by client timeout; elapsed=%s", elapsed)
	}
}

func TestMcpToolCallDeletedDisabledAndNotFound(t *testing.T) {
	application := setupMcpTestApp()
	missingBody := `{"serverId":"missing","toolName":"echo"}`
	out := NewMcpToolCallController(application).Handler(
		httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", strings.NewReader(missingBody)),
	)
	if response := decodeMcpResponse(t, out); response.Message != "mcp server not found" {
		t.Errorf("missing response = %q", response.Message)
	}

	disabled := createMcpServerRecord(t, application, "http://example.test/mcp", false)
	body, _ := json.Marshal(map[string]any{"serverId": disabled.GetID(), "toolName": "echo"})
	out = NewMcpToolCallController(application).Handler(
		httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body))),
	)
	if response := decodeMcpResponse(t, out); response.Message != "mcp server is disabled" {
		t.Errorf("disabled response = %q", response.Message)
	}

	deleted := createMcpServerRecord(t, application, "http://example.test/mcp", true)
	if err := application.GetAgentStore().McpSoftDeleteByID(context.Background(), deleted.GetID()); err != nil {
		t.Fatalf("soft delete: %v", err)
	}
	body, _ = json.Marshal(map[string]any{"serverId": deleted.GetID(), "toolName": "echo"})
	out = NewMcpToolCallController(application).Handler(
		httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body))),
	)
	if response := decodeMcpResponse(t, out); response.Message != "mcp server is deleted" {
		t.Errorf("deleted response = %q", response.Message)
	}
}

func TestMcpToolListAgentNotFoundAndServerFailureSkipped(t *testing.T) {
	application := setupMcpTestApp()
	out := NewMcpToolListController(application).Handler(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"agentId":"missing"}`)),
	)
	if response := decodeMcpResponse(t, out); response.Message != "agent not found" {
		t.Errorf("agent response = %q", response.Message)
	}

	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{malformed`))
	}))
	defer fake.Close()
	createMcpServerRecord(t, application, fake.URL, true)
	out = NewMcpToolListController(application).Handler(
		httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`)),
	)
	response := decodeMcpResponse(t, out)
	if response.Status != "success" {
		t.Fatalf("malformed server should be skipped: %s", out)
	}
	tools, ok := response.Data["tools"].([]any)
	if !ok || len(tools) != 0 {
		t.Errorf("tools = %#v, want empty list", response.Data["tools"])
	}
}

func TestMcpCreateAndUpdateRequireAdmin(t *testing.T) {
	application := setupMcpTestApp()
	token := seedMcpAuthToken(t, application, false)
	server := createMcpServerRecord(t, application, "http://example.test/mcp", true)

	for _, tc := range []struct {
		path string
		body string
	}{
		{path: "/api/mcp-create", body: `{"base_url":"http://example.test/mcp"}`},
		{path: "/api/mcp-update", body: `{"id":"` + server.GetID() + `","name":"x"}`},
	} {
		response := decodeMcpResponse(t, callMcpEndpoint(application, tc.path, token, tc.body).Body.String())
		if response.Status != "unauthorized" || response.Message != "admin is required" {
			t.Errorf("%s = (%q,%q), want admin required", tc.path, response.Status, response.Message)
		}
	}
}
