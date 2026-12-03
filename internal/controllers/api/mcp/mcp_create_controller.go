package mcp

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
	basesession "github.com/dracory/base/session"
)

// McpCreateController creates an MCP server configuration.
type McpCreateController struct {
	app app.AppInterface
}

// NewMcpCreateController constructs the controller.
func NewMcpCreateController(application app.AppInterface) *McpCreateController {
	return &McpCreateController{app: application}
}

type mcpCreateRequestPayload struct {
	Name        string            `json:"name"`
	Title       string            `json:"title"` // legacy compatibility alias for name
	Description string            `json:"description"`
	Transport   string            `json:"transport"`
	BaseURL     string            `json:"base_url"`
	APIKey      string            `json:"api_key"`
	Headers     map[string]string `json:"headers"`
	Enabled     flexibleEnabled   `json:"enabled"`
}

// Handler handles POST /api/mcp-create.
func (c *McpCreateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	if basesession.GetAPIAuthUser(r) == nil {
		return api.Error("user is required").ToString()
	}

	payload := mcpCreateRequestPayload{}
	decodeJSONBody(r, &payload)

	server := agentstore.NewMcpServer()
	name := strings.TrimSpace(payload.Name)
	if name == "" {
		name = strings.TrimSpace(payload.Title)
	}
	server.SetName(name)
	server.SetDescription(strings.TrimSpace(payload.Description))
	server.SetTransport(strings.TrimSpace(payload.Transport))
	server.SetBaseURL(strings.TrimSpace(payload.BaseURL))
	if payload.Enabled != "" {
		server.SetEnabledString(string(payload.Enabled))
	}

	if len(payload.Headers) > 0 {
		headersBytes, _ := json.Marshal(payload.Headers)
		token, publicError, err := vaultTokenUpsert(
			r.Context(), c.app, "", string(headersBytes), "headers",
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

	if apiKey := strings.TrimSpace(payload.APIKey); apiKey != "" {
		token, publicError, err := vaultTokenUpsert(r.Context(), c.app, "", apiKey, "api key")
		if publicError != "" {
			return api.Error(publicError).ToString()
		}
		if err != nil {
			logStoreError(c.app, err)
			return api.Error("failed to store api key").ToString()
		}
		server.SetAPIKeyToken(token)
	}

	// v1 compatibility: an omitted display name falls back to the generated ID.
	if server.GetName() == "" {
		server.SetName(server.GetID())
	}

	if err := c.app.GetAgentStore().McpCreate(r.Context(), server); err != nil {
		logStoreError(c.app, err)
		return api.Error("failed to create mcp server").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"mcp": mcpToMap(server),
	}).ToString()
}
