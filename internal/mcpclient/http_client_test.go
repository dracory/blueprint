package mcpclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// testSecret is a stand-in secret value used to verify that secret header
// values are sent on the wire but never leak into error messages.
const testSecret = "super-secret-test-token"

// rpcSuccess builds a JSON-RPC 2.0 success response body.
func rpcSuccess(t *testing.T, result any) string {
	t.Helper()
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("failed to marshal result: %v", err)
	}
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      "1",
		"result":  json.RawMessage(raw),
	})
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}
	return string(body)
}

func TestHttpClient_ListTools(t *testing.T) {
	schema := json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"}}}`)
	validResult := map[string]any{
		"tools": []map[string]any{{
			"name":        "echo",
			"description": "Echo",
			"inputSchema": json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"}}}`),
		}},
	}

	tests := map[string]struct {
		handler      http.HandlerFunc
		baseURL      func(serverURL string) string
		headers      map[string]string
		ctx          func() (context.Context, context.CancelFunc)
		timeout      time.Duration
		wantErr      string
		errMustNot   string
		wantToolLen  int
		checkRequest bool
	}{
		"success": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(rpcSuccess(t, validResult)))
			},
			checkRequest: true,
			wantToolLen:  1,
		},
		"json rpc error response": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      "1",
					"error":   map[string]any{"code": -32601, "message": "method not found"},
				})
			},
			wantErr: "JSON-RPC error -32601: method not found",
		},
		"malformed json response": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("not json at all"))
			},
			wantErr: "malformed JSON-RPC response",
		},
		"missing result": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      "1",
				})
			},
			wantErr: "response missing result",
		},
		"invalid result payload": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      "1",
					"result":  map[string]any{"tools": "not-an-array"},
				})
			},
			wantErr: "invalid result payload",
		},
		"http error status": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantErr: "unexpected HTTP status 500",
		},
		"empty base url": {
			baseURL: func(serverURL string) string { return "   " },
			wantErr: "baseURL is empty",
		},
		"transport error": {
			baseURL: func(serverURL string) string { return "http://127.0.0.1:1/unreachable" },
			wantErr: "transport error",
		},
		"context cancelled": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				time.Sleep(200 * time.Millisecond)
				_, _ = w.Write([]byte(rpcSuccess(t, validResult)))
			},
			ctx: func() (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx, cancel
			},
			wantErr: "transport error",
		},
		"timeout exceeded": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				time.Sleep(500 * time.Millisecond)
				_, _ = w.Write([]byte(rpcSuccess(t, validResult)))
			},
			timeout: 50 * time.Millisecond,
			wantErr: "transport error",
		},
		"secret not leaked in error": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      "1",
					"error":   map[string]any{"code": -32000, "message": "unauthorized"},
				})
			},
			headers:    map[string]string{"Authorization": "Bearer " + testSecret},
			wantErr:    "unauthorized",
			errMustNot: testSecret,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			handler := tc.handler
			if handler == nil {
				handler = func(w http.ResponseWriter, r *http.Request) {}
			}

			var captured struct {
				method      string
				contentType string
				authHeader  string
				custom      string
				body        map[string]any
			}
			wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				captured.method = r.Method
				captured.contentType = r.Header.Get("Content-Type")
				captured.authHeader = r.Header.Get("Authorization")
				captured.custom = r.Header.Get("X-Test")
				_ = json.NewDecoder(r.Body).Decode(&captured.body)
				handler(w, r)
			})

			server := httptest.NewServer(wrapped)
			defer server.Close()

			baseURL := server.URL
			if tc.baseURL != nil {
				baseURL = tc.baseURL(server.URL)
			}

			ctx := context.Background()
			if tc.ctx != nil {
				var cancel context.CancelFunc
				ctx, cancel = tc.ctx()
				defer cancel()
			}

			timeout := 2 * time.Second
			if tc.timeout > 0 {
				timeout = tc.timeout
			}

			headers := tc.headers
			if headers == nil {
				headers = map[string]string{"X-Test": "1", "Authorization": "Bearer " + testSecret}
			}

			c := NewHttpClient(timeout)
			tools, err := c.ListTools(ctx, baseURL, headers)

			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
				}
				if strings.Contains(err.Error(), testSecret) {
					t.Fatalf("error must not contain secret header value, got %q", err.Error())
				}
				if tc.errMustNot != "" && strings.Contains(err.Error(), tc.errMustNot) {
					t.Fatalf("error must not contain %q, got %q", tc.errMustNot, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(tools) != tc.wantToolLen {
				t.Fatalf("expected %d tools, got %d", tc.wantToolLen, len(tools))
			}

			tool := tools[0]
			if tool.Name != "echo" {
				t.Errorf("expected tool name echo, got %q", tool.Name)
			}
			if tool.Description != "Echo" {
				t.Errorf("expected tool description Echo, got %q", tool.Description)
			}
			if string(tool.InputSchema) != string(schema) {
				t.Errorf("expected input schema %s, got %s", schema, tool.InputSchema)
			}

			if tc.checkRequest {
				if captured.method != http.MethodPost {
					t.Errorf("expected POST, got %s", captured.method)
				}
				if captured.contentType != "application/json" {
					t.Errorf("expected content type application/json, got %q", captured.contentType)
				}
				if captured.authHeader != "Bearer "+testSecret {
					t.Errorf("expected authorization header sent, got %q", captured.authHeader)
				}
				if captured.custom != "1" {
					t.Errorf("expected custom header X-Test: 1, got %q", captured.custom)
				}
				if captured.body["jsonrpc"] != "2.0" {
					t.Errorf("expected jsonrpc 2.0, got %v", captured.body["jsonrpc"])
				}
				if captured.body["id"] != "1" {
					t.Errorf("expected request id 1, got %v", captured.body["id"])
				}
				if captured.body["method"] != "tools/list" {
					t.Errorf("expected method tools/list, got %v", captured.body["method"])
				}
				if _, hasParams := captured.body["params"]; hasParams {
					t.Errorf("expected no params in tools/list request, got %v", captured.body["params"])
				}
			}
		})
	}
}

func TestHttpClient_CallTool(t *testing.T) {
	validResult := map[string]any{
		"content": []map[string]any{{"type": "text", "text": "ok"}},
		"isError": false,
	}

	tests := map[string]struct {
		handler     http.HandlerFunc
		baseURL     func(serverURL string) string
		toolName    string
		arguments   json.RawMessage
		wantErr     string
		wantIsError bool
		wantContent int
	}{
		"success": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				var req map[string]any
				_ = json.NewDecoder(r.Body).Decode(&req)

				if req["method"] != "tools/call" {
					t.Errorf("expected method tools/call, got %v", req["method"])
				}
				if req["jsonrpc"] != "2.0" {
					t.Errorf("expected jsonrpc 2.0, got %v", req["jsonrpc"])
				}
				if req["id"] != "1" {
					t.Errorf("expected request id 1, got %v", req["id"])
				}
				params, ok := req["params"].(map[string]any)
				if !ok {
					t.Fatalf("expected params object, got %v", req["params"])
				}
				if params["name"] != "echo" {
					t.Errorf("expected tool name echo, got %v", params["name"])
				}
				args, ok := params["arguments"].(map[string]any)
				if !ok {
					t.Fatalf("expected arguments object, got %v", params["arguments"])
				}
				if args["text"] != "hi" {
					t.Errorf("expected arguments text hi, got %v", args["text"])
				}

				_, _ = w.Write([]byte(rpcSuccess(t, validResult)))
			},
			toolName:    "echo",
			arguments:   json.RawMessage(`{"text":"hi"}`),
			wantContent: 1,
		},
		"isError result preserved": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      "1",
					"result": map[string]any{
						"content": []map[string]any{{"type": "text", "text": "boom"}},
						"isError": true,
					},
				})
			},
			toolName:    "echo",
			wantIsError: true,
			wantContent: 1,
		},
		"empty tool name": {
			toolName: "  ",
			wantErr:  "toolName is empty",
		},
		"empty base url": {
			baseURL:  func(serverURL string) string { return "" },
			toolName: "echo",
			wantErr:  "baseURL is empty",
		},
		"json rpc error response": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      "1",
					"error":   map[string]any{"code": -32602, "message": "invalid params"},
				})
			},
			toolName: "echo",
			wantErr:  "JSON-RPC error -32602: invalid params",
		},
		"malformed json response": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("{broken"))
			},
			toolName: "echo",
			wantErr:  "malformed JSON-RPC response",
		},
		"nil arguments omitted": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				var req map[string]any
				_ = json.NewDecoder(r.Body).Decode(&req)
				params, ok := req["params"].(map[string]any)
				if !ok {
					t.Fatalf("expected params object, got %v", req["params"])
				}
				if _, hasArgs := params["arguments"]; hasArgs {
					t.Errorf("expected arguments omitted when nil, got %v", params["arguments"])
				}
				_, _ = w.Write([]byte(rpcSuccess(t, validResult)))
			},
			toolName:    "echo",
			arguments:   nil,
			wantContent: 1,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			handler := tc.handler
			if handler == nil {
				handler = func(w http.ResponseWriter, r *http.Request) {}
			}
			server := httptest.NewServer(handler)
			defer server.Close()

			baseURL := server.URL
			if tc.baseURL != nil {
				baseURL = tc.baseURL(server.URL)
			}

			c := NewHttpClient(2 * time.Second)
			res, err := c.CallTool(context.Background(), baseURL,
				map[string]string{"Authorization": "Bearer " + testSecret}, tc.toolName, tc.arguments)

			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
				}
				if strings.Contains(err.Error(), testSecret) {
					t.Fatalf("error must not contain secret header value, got %q", err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.IsError != tc.wantIsError {
				t.Errorf("expected isError %v, got %v", tc.wantIsError, res.IsError)
			}
			if len(res.Content) != tc.wantContent {
				t.Fatalf("expected %d content entries, got %d", tc.wantContent, len(res.Content))
			}
			if tc.wantContent > 0 && res.Content[0]["type"] != "text" {
				t.Errorf("expected content type text, got %v", res.Content[0]["type"])
			}
		})
	}
}

func TestNewHttpClient_DefaultTimeout(t *testing.T) {
	for _, timeout := range []time.Duration{0, -1 * time.Second} {
		c := NewHttpClient(timeout)
		if c.client.Timeout != defaultTimeout {
			t.Errorf("expected default timeout %v, got %v", defaultTimeout, c.client.Timeout)
		}
	}

	c := NewHttpClient(5 * time.Second)
	if c.client.Timeout != 5*time.Second {
		t.Errorf("expected timeout 5s, got %v", c.client.Timeout)
	}
}
