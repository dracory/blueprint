package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"project/internal/app"
	"project/internal/services/mcptools"

	"github.com/dracory/api"
)

// McpToolCallController invokes one tool on a configured MCP server.
type McpToolCallController struct {
	app            app.AppInterface
	clientTimeout  time.Duration
	requestTimeout time.Duration
}

// NewMcpToolCallController constructs the controller with the v1-compatible
// bounded timeouts (20s HTTP client inside a 25s request context).
func NewMcpToolCallController(application app.AppInterface) *McpToolCallController {
	return &McpToolCallController{
		app:            application,
		clientTimeout:  defaultToolClientTimeout,
		requestTimeout: defaultToolRequestTimeout,
	}
}

type mcpToolCallRequestPayload struct {
	ServerID  string          `json:"serverId"`
	ToolName  string          `json:"toolName"`
	Arguments json.RawMessage `json:"arguments"`
}

// argumentsAreValid validates the MCP arguments contract. Arguments are
// optional, but when present they must be a JSON object rather than a scalar
// or array. json.RawMessage has already been syntax-checked by decoding the
// request envelope.
func argumentsAreValid(arguments json.RawMessage) bool {
	trimmed := strings.TrimSpace(string(arguments))
	if trimmed == "" || trimmed == "null" {
		return true
	}
	var object map[string]any
	return json.Unmarshal(arguments, &object) == nil && object != nil
}

// Handler handles POST /api/mcp-tool-call.
func (c *McpToolCallController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	payload := mcpToolCallRequestPayload{}
	decodeJSONBody(r, &payload)

	serverID := strings.TrimSpace(payload.ServerID)
	if serverID == "" {
		return api.Error("serverId is required").ToString()
	}
	toolName := strings.TrimSpace(payload.ToolName)
	if toolName == "" {
		return api.Error("toolName is required").ToString()
	}
	if !argumentsAreValid(payload.Arguments) {
		return api.Error("arguments must be a JSON object").ToString()
	}

	server, err := c.app.GetAgentStore().McpFindByID(r.Context(), serverID)
	if err != nil {
		logStoreError(c.app, err)
		return api.Error("failed to find mcp server").ToString()
	}
	if server == nil {
		return api.Error("mcp server not found").ToString()
	}
	if isSoftDeletedRecord(server.GetSoftDeletedAt()) {
		return api.Error("mcp server is deleted").ToString()
	}
	if !server.GetEnabled() {
		return api.Error("mcp server is disabled").ToString()
	}

	ctx, cancel := context.WithTimeout(r.Context(), c.requestTimeout)
	defer cancel()

	invoker := mcptools.NewInvoker(c.app, c.clientTimeout)
	result, err := invoker.CallTool(ctx, server, toolName, payload.Arguments)
	if err != nil {
		var credentialError *mcptools.CredentialError
		if errors.As(err, &credentialError) {
			if credentialError.Err != nil {
				logStoreError(c.app, credentialError.Err)
			}
			return api.Error(credentialError.PublicMessage).ToString()
		}
		return api.Error(err.Error()).ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"result": result,
	}).ToString()
}
