package mcp

import (
	"net/http"

	"project/internal/app"
	"project/internal/controllers/api/authz"

	"github.com/dracory/api"
)

// McpListController lists active MCP server configurations.
type McpListController struct {
	app app.AppInterface
}

// NewMcpListController constructs the controller.
func NewMcpListController(application app.AppInterface) *McpListController {
	return &McpListController{app: application}
}

// Handler handles POST /api/mcp-list.
func (c *McpListController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	items, err := c.app.GetAgentStore().McpList(r.Context())
	if err != nil {
		logStoreError(c.app, err)
		return api.Error("failed to list mcp servers").ToString()
	}

	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		out = append(out, mcpToMap(item))
	}

	canManage := authz.IsAdministrator(authz.User(r))
	return api.SuccessWithData("success", map[string]any{
		"items":      out,
		"total":      len(out),
		"can_manage": canManage,
	}).ToString()
}
