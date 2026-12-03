package mcp

import "project/pkg/agentstore"

// mcpToMap serializes an MCP server using the v1 API field names. Header and
// API-key values are write-only: only the vault token reference and a boolean
// presence flag are exposed, never decrypted secret material.
func mcpToMap(server agentstore.McpServerInterface) map[string]any {
	if server == nil {
		return map[string]any{}
	}

	return map[string]any{
		"id":              server.GetID(),
		"name":            server.GetName(),
		"description":     server.GetDescription(),
		"transport":       server.GetTransport(),
		"base_url":        server.GetBaseURL(),
		"headers_token":   server.GetHeadersToken(),
		"api_key_set":     server.GetAPIKeyToken() != "",
		"enabled":         server.GetEnabledString(),
		"created_at":      server.GetCreatedAt(),
		"updated_at":      server.GetUpdatedAt(),
		"soft_deleted_at": server.GetSoftDeletedAt(),
		"is_soft_deleted": isSoftDeletedRecord(server.GetSoftDeletedAt()),
	}
}
