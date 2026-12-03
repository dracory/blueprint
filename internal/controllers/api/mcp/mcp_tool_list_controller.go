package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"project/internal/app"
	"project/internal/mcpclient"

	"github.com/dracory/api"
)

// McpToolListController discovers tools from enabled MCP servers.
type McpToolListController struct {
	app            app.AppInterface
	clientTimeout  time.Duration
	requestTimeout time.Duration
}

// NewMcpToolListController constructs the controller with the v1-compatible
// bounded timeouts (20s HTTP client inside a 25s request context).
func NewMcpToolListController(application app.AppInterface) *McpToolListController {
	return &McpToolListController{
		app:            application,
		clientTimeout:  defaultToolClientTimeout,
		requestTimeout: defaultToolRequestTimeout,
	}
}

type mcpToolListRequestPayload struct {
	AgentID string `json:"agentId"`
}

type toolDescriptor struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
	ServerID    string          `json:"serverId"`
}

// Handler handles POST /api/mcp-tool-list.
func (c *McpToolListController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	payload := mcpToolListRequestPayload{}
	decodeJSONBody(r, &payload)
	agentID := strings.TrimSpace(payload.AgentID)
	allowedServerIDs := map[string]bool{}
	if agentID != "" {
		persona, err := c.app.GetAgentStore().PersonaFindByID(r.Context(), agentID)
		if err != nil {
			logStoreError(c.app, err)
			return api.Error("failed to load agent").ToString()
		}
		if persona == nil {
			return api.Error("agent not found").ToString()
		}
		for _, id := range persona.GetMcpServerIDs() {
			id = strings.TrimSpace(id)
			if id != "" {
				allowedServerIDs[id] = true
			}
		}
	}

	cacheKey := "mcp-tool-list"
	if agentID != "" {
		cacheKey += ":" + agentID
	}
	if c.app.GetMemoryCache() != nil {
		if item := c.app.GetMemoryCache().Get(cacheKey); item != nil {
			if cached, ok := item.Value().([]toolDescriptor); ok {
				return api.SuccessWithData("success", map[string]any{"tools": cached}).ToString()
			}
		}
	}

	servers, err := c.app.GetAgentStore().McpList(r.Context())
	if err != nil {
		logStoreError(c.app, err)
		return api.Error("failed to list mcp servers").ToString()
	}

	client := mcpclient.NewHttpClient(c.clientTimeout)
	ctx, cancel := context.WithTimeout(r.Context(), c.requestTimeout)
	defer cancel()

	tools := make([]toolDescriptor, 0)
	for _, server := range servers {
		if server == nil || isSoftDeletedRecord(server.GetSoftDeletedAt()) || !server.GetEnabled() {
			continue
		}
		serverID := strings.TrimSpace(server.GetID())
		if agentID != "" && (serverID == "" || !allowedServerIDs[serverID]) {
			continue
		}
		baseURL := strings.TrimSpace(server.GetBaseURL())
		if baseURL == "" {
			continue
		}

		credentials, publicError, credentialErr := loadServerCredentials(ctx, c.app, server)
		if publicError != "" {
			return api.Error(publicError).ToString()
		}
		if credentialErr != nil {
			logStoreError(c.app, credentialErr)
			return api.Error("failed to read mcp credentials").ToString()
		}

		items, err := client.ListTools(ctx, baseURL, credentials.headers)
		if err != nil {
			// v1 compatibility: one unavailable or malformed server does not
			// prevent discovery from the remaining enabled servers.
			continue
		}
		for _, tool := range items {
			name := strings.TrimSpace(tool.Name)
			if name == "" {
				continue
			}
			tools = append(tools, toolDescriptor{
				Name:        serverID + "." + name,
				Description: tool.Description,
				InputSchema: tool.InputSchema,
				ServerID:    serverID,
			})
		}
	}

	if c.app.GetMemoryCache() != nil {
		c.app.GetMemoryCache().Set(cacheKey, tools, time.Minute)
	}

	return api.SuccessWithData("success", map[string]any{
		"tools": tools,
	}).ToString()
}
