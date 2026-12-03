package mcp

import (
	"project/internal/app"
	"project/internal/middlewares"

	"github.com/dracory/rtr"
)

// Routes registers the protected MCP server and tool API. The central API
// aggregator intentionally does not import this package yet because T08 owns
// the concurrently edited central route file; MD will serialize that wiring.
func Routes(application app.AppInterface) []rtr.RouteInterface {
	middleware := []rtr.MiddlewareInterface{middlewares.NewAPIAuthMiddleware(application)}
	return []rtr.RouteInterface{
		rtr.PostJSON("/api/mcp-list", NewMcpListController(application).Handler).
			SetName("API > MCP List").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/mcp-create", NewMcpCreateController(application).Handler).
			SetName("API > MCP Create").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/mcp-update", NewMcpUpdateController(application).Handler).
			SetName("API > MCP Update").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/mcp-soft-delete", NewMcpSoftDeleteController(application).Handler).
			SetName("API > MCP Soft Delete").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/mcp-tool-list", NewMcpToolListController(application).Handler).
			SetName("API > MCP Tool List").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/mcp-tool-call", NewMcpToolCallController(application).Handler).
			SetName("API > MCP Tool Call").
			AddBeforeMiddlewares(middleware),
	}
}
