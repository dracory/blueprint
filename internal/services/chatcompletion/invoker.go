package chatcompletion

import (
	"context"
	"encoding/json"
	"time"

	"project/internal/app"
	"project/internal/mcpclient"
	"project/internal/services/mcptools"
	"project/pkg/agentstore"
)

// mcpClientTimeout is the v1 HTTP client timeout for one MCP call. The
// bounding request timeout is applied by the service tool loop.
const mcpClientTimeout = 20 * time.Second

// McpToolInvoker is the production ToolInvoker. It contains no JSON-RPC
// logic of its own; everything is delegated to the shared mcptools service
// from T03/T07, which resolves vault credentials and redacts secrets from
// upstream errors.
type McpToolInvoker struct {
	invoker *mcptools.Invoker
}

// NewMcpToolInvoker constructs the default invoker.
func NewMcpToolInvoker(application app.AppInterface) *McpToolInvoker {
	return &McpToolInvoker{invoker: mcptools.NewInvoker(application, mcpClientTimeout)}
}

// CallTool invokes one tool through the shared MCP machinery.
func (i *McpToolInvoker) CallTool(
	ctx context.Context,
	server agentstore.McpServerInterface,
	toolName string,
	arguments json.RawMessage,
) (mcpclient.CallToolResult, error) {
	return i.invoker.CallTool(ctx, server, toolName, arguments)
}
