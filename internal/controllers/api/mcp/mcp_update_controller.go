package mcp

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
)

// McpUpdateController updates an MCP server configuration.
type McpUpdateController struct {
	app app.AppInterface
}

// NewMcpUpdateController constructs the controller.
func NewMcpUpdateController(application app.AppInterface) *McpUpdateController {
	return &McpUpdateController{app: application}
}

type mcpUpdateRequestPayload struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Title       string            `json:"title"` // legacy compatibility alias for name
	Description string            `json:"description"`
	Transport   string            `json:"transport"`
	BaseURL     string            `json:"base_url"`
	APIKey      *string           `json:"api_key"`
	Headers     map[string]string `json:"headers"`
	Enabled     flexibleEnabled   `json:"enabled"`
}

// Handler handles POST /api/mcp-update.
func (c *McpUpdateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	if resp := requireAdmin(c.app, r); resp != nil {
		return resp.ToString()
	}

	payload := mcpUpdateRequestPayload{}
	decodeJSONBody(r, &payload)

	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("id is required").ToString()
	}

	server, err := c.app.GetAgentStore().McpFindByID(r.Context(), id)
	if err != nil {
		logStoreError(c.app, err)
		return api.Error("failed to find mcp server").ToString()
	}
	if server == nil {
		return api.Error("mcp server not found").ToString()
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		name = strings.TrimSpace(payload.Title)
	}
	if name != "" {
		server.SetName(name)
	}
	if value := strings.TrimSpace(payload.Description); value != "" {
		server.SetDescription(value)
	}
	if value := strings.TrimSpace(payload.Transport); value != "" {
		server.SetTransport(value)
	}
	if value := strings.TrimSpace(payload.BaseURL); value != "" {
		server.SetBaseURL(value)
	}
	if payload.Enabled != "" {
		server.SetEnabledString(string(payload.Enabled))
	}

	if payload.Headers != nil {
		if len(payload.Headers) == 0 {
			server.SetHeadersToken("")
		} else {
			headersBytes, _ := json.Marshal(payload.Headers)
			token, publicError, err := vaultTokenUpsert(
				r.Context(), c.app, server.GetHeadersToken(), string(headersBytes), "headers",
			)
			if publicError != "" {
				return api.Error(publicError).ToString()
			}
			if err != nil {
				logStoreError(c.app, err)
				return api.Error("failed to store headers").ToString()
			}
			server.SetHeadersToken(token)
		}
	}

	if payload.APIKey != nil {
		apiKey := strings.TrimSpace(*payload.APIKey)
		if apiKey == "" {
			server.SetAPIKeyToken("")
		} else {
			token, publicError, err := vaultTokenUpsert(
				r.Context(), c.app, server.GetAPIKeyToken(), apiKey, "api key",
			)
			if publicError != "" {
				return api.Error(publicError).ToString()
			}
			if err != nil {
				logStoreError(c.app, err)
				return api.Error("failed to store api key").ToString()
			}
			server.SetAPIKeyToken(token)
		}
	}

	if err := c.app.GetAgentStore().McpUpdate(r.Context(), server); err != nil {
		logStoreError(c.app, err)
		return api.Error("failed to update mcp server").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"mcp": mcpToMap(server),
	}).ToString()
}
