// Package mcpclient provides a JSON-RPC 2.0 over HTTP client for MCP
// (Model Context Protocol) servers. It is intentionally independent from
// the rest of the application so it can be reused by the future agent
// harness.
package mcpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// defaultTimeout is used when a non-positive timeout is passed to
// NewHttpClient.
const defaultTimeout = 20 * time.Second

// maxResponseBytes caps the size of a response body the client will read,
// protecting against unbounded memory use by misbehaving servers.
const maxResponseBytes = 16 << 20 // 16 MiB

// Tool describes a single MCP tool as returned by tools/list.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

// ListToolsResult is the result payload of a tools/list call.
type ListToolsResult struct {
	Tools []Tool `json:"tools"`
}

// CallToolResult is the result payload of a tools/call call.
type CallToolResult struct {
	Content []map[string]any `json:"content"`
	IsError bool             `json:"isError"`
}

// jsonRpcRequest is a JSON-RPC 2.0 request envelope.
type jsonRpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      string `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

// jsonRpcError is the error object of a JSON-RPC 2.0 response.
type jsonRpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Error implements the error interface for JSON-RPC errors.
// It never contains secret header values; only the server-provided
// error code and message.
func (e *jsonRpcError) Error() string {
	return fmt.Sprintf("mcpclient: JSON-RPC error %d: %s", e.Code, e.Message)
}

// jsonRpcResponse is a JSON-RPC 2.0 response envelope.
type jsonRpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      string          `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *jsonRpcError   `json:"error"`
}

// HttpClient is a JSON-RPC 2.0 over HTTP client for MCP servers.
type HttpClient struct {
	client *http.Client
}

// NewHttpClient creates a new HttpClient with the given timeout.
// A zero or negative timeout falls back to a sensible default.
func NewHttpClient(timeout time.Duration) *HttpClient {
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	return &HttpClient{client: &http.Client{Timeout: timeout}}
}

// ListTools calls the MCP server method tools/list at baseURL and returns
// the available tools. Optional headers (for example Authorization) are
// sent with the request; header values are never logged or included in
// returned errors.
func (c *HttpClient) ListTools(ctx context.Context, baseURL string, headers map[string]string) ([]Tool, error) {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return nil, errors.New("mcpclient: baseURL is empty")
	}

	reqBody, err := json.Marshal(jsonRpcRequest{
		JSONRPC: "2.0",
		ID:      "1",
		Method:  "tools/list",
	})
	if err != nil {
		return nil, fmt.Errorf("mcpclient: failed to encode tools/list request: %w", err)
	}

	var result ListToolsResult
	if err := c.do(ctx, baseURL, headers, reqBody, &result); err != nil {
		return nil, err
	}

	return result.Tools, nil
}

// CallTool calls the MCP server method tools/call at baseURL for the given
// tool. arguments is raw JSON passed through as-is and may be nil.
// Optional headers (for example Authorization) are sent with the request;
// header values are never logged or included in returned errors.
func (c *HttpClient) CallTool(ctx context.Context, baseURL string, headers map[string]string, toolName string, arguments json.RawMessage) (CallToolResult, error) {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return CallToolResult{}, errors.New("mcpclient: baseURL is empty")
	}
	toolName = strings.TrimSpace(toolName)
	if toolName == "" {
		return CallToolResult{}, errors.New("mcpclient: toolName is empty")
	}

	type callToolParams struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments,omitempty"`
	}

	reqBody, err := json.Marshal(jsonRpcRequest{
		JSONRPC: "2.0",
		ID:      "1",
		Method:  "tools/call",
		Params: callToolParams{
			Name:      toolName,
			Arguments: arguments,
		},
	})
	if err != nil {
		return CallToolResult{}, fmt.Errorf("mcpclient: failed to encode tools/call request: %w", err)
	}

	var result CallToolResult
	if err := c.do(ctx, baseURL, headers, reqBody, &result); err != nil {
		return CallToolResult{}, err
	}

	return result, nil
}

// do performs the HTTP POST of an encoded JSON-RPC request and unmarshals
// the result payload into out. Errors never include request header values,
// so secrets in headers cannot leak through error messages.
func (c *HttpClient) do(ctx context.Context, baseURL string, headers map[string]string, reqBody []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL, bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("mcpclient: failed to build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		req.Header.Set(k, v)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("mcpclient: transport error: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	b, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("mcpclient: failed to read response body: %w", err)
	}
	if len(b) > maxResponseBytes {
		return errors.New("mcpclient: response body too large")
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("mcpclient: unexpected HTTP status %d", resp.StatusCode)
	}

	var rpcResp jsonRpcResponse
	if err := json.Unmarshal(b, &rpcResp); err != nil {
		return fmt.Errorf("mcpclient: malformed JSON-RPC response: %w", err)
	}
	if rpcResp.Error != nil {
		return rpcResp.Error
	}
	if len(rpcResp.Result) == 0 {
		return errors.New("mcpclient: response missing result")
	}

	if err := json.Unmarshal(rpcResp.Result, out); err != nil {
		return fmt.Errorf("mcpclient: invalid result payload: %w", err)
	}

	return nil
}
