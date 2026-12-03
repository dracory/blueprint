package persona

import "project/pkg/agentstore"

// personaToMap serializes a persona using the v1 dashboard field names.
func personaToMap(a agentstore.PersonaInterface) map[string]any {
	if a == nil {
		return map[string]any{}
	}

	return map[string]any{
		"id":              a.GetID(),
		"name":            a.GetName(),
		"status":          a.GetStatus(),
		"description":     a.GetDescription(),
		"opening_message": a.GetOpeningMessage(),
		"model_id":        a.GetModelID(),
		"prompt_id":       a.GetPromptID(),
		"mcp_server_ids":  a.GetMcpServerIDs(),
		"created_at":      a.GetCreatedAt(),
		"updated_at":      a.GetUpdatedAt(),
		"soft_deleted_at": a.GetSoftDeletedAt(),
		"is_soft_deleted": a.IsSoftDeleted(),
	}
}
