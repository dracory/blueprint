package chat

import "project/pkg/agentstore"

// chatToMap serializes a chat using the v1 JSON field names.
func chatToMap(c agentstore.ChatInterface) map[string]any {
	if c == nil {
		return map[string]any{}
	}

	return map[string]any{
		"id":              c.GetID(),
		"owner_id":        c.GetOwnerID(),
		"agent_id":        c.GetAgentID(),
		"title":           c.GetTitle(),
		"status":          c.GetStatus(),
		"created_at":      c.GetCreatedAt(),
		"updated_at":      c.GetUpdatedAt(),
		"soft_deleted_at": c.GetSoftDeletedAt(),
		"is_soft_deleted": isSoftDeletedRecord(c.GetSoftDeletedAt()),
	}
}

// chatMessageToMap serializes a chat message using the v1 JSON field names.
func chatMessageToMap(m agentstore.ChatMessageInterface) map[string]any {
	if m == nil {
		return map[string]any{}
	}

	return map[string]any{
		"id":              m.GetID(),
		"chat_id":         m.GetChatID(),
		"owner_id":        m.GetOwnerID(),
		"role":            m.GetRole(),
		"content":         m.GetContent(),
		"status":          m.GetStatus(),
		"metadata":        m.GetMetadata(),
		"created_at":      m.GetCreatedAt(),
		"updated_at":      m.GetUpdatedAt(),
		"soft_deleted_at": m.GetSoftDeletedAt(),
		"is_soft_deleted": isSoftDeletedRecord(m.GetSoftDeletedAt()),
	}
}
