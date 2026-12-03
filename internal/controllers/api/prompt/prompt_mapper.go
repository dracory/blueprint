package prompt

import "project/pkg/agentstore"

// promptToMap serializes a prompt using the v1 API field names.
func promptToMap(p agentstore.PromptInterface) map[string]any {
	if p == nil {
		return nil
	}
	return map[string]any{
		"id":              p.GetID(),
		"name":            p.GetName(),
		"content":         p.GetContent(),
		"created_at":      p.GetCreatedAt(),
		"updated_at":      p.GetUpdatedAt(),
		"soft_deleted_at": p.GetSoftDeletedAt(),
		"is_soft_deleted": p.IsSoftDeleted(),
		"history":         mapPromptHistory(p.GetHistory()),
	}
}

// mapPromptHistory serializes prompt versions newest-first as stored by the
// update controller.
func mapPromptHistory(history []agentstore.PromptVersionInterface) []map[string]any {
	if len(history) == 0 {
		return nil
	}
	out := make([]map[string]any, 0, len(history))
	for _, h := range history {
		if h == nil {
			continue
		}
		out = append(out, map[string]any{
			"content":    h.GetContent(),
			"created_at": h.GetCreatedAt(),
		})
	}
	return out
}
