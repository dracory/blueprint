package mcp

import (
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
)

// McpSoftDeleteController soft-deletes an MCP server configuration.
type McpSoftDeleteController struct {
	app app.AppInterface
}

// NewMcpSoftDeleteController constructs the controller.
func NewMcpSoftDeleteController(application app.AppInterface) *McpSoftDeleteController {
	return &McpSoftDeleteController{app: application}
}

type mcpSoftDeleteRequestPayload struct {
	ID string `json:"id"`
}

// Handler handles POST /api/mcp-soft-delete.
func (c *McpSoftDeleteController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	if resp := requireAdmin(c.app, r); resp != nil {
		return resp.ToString()
	}

	payload := mcpSoftDeleteRequestPayload{}
	decodeJSONBody(r, &payload)

	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("id is required").ToString()
	}

	if err := c.app.GetAgentStore().McpSoftDeleteByID(r.Context(), id); err != nil {
		logStoreError(c.app, err)
		return api.Error("failed to delete mcp server").ToString()
	}

	return api.Success("success").ToString()
}
