package provider

import "project/pkg/agentstore"

// providerToMap serializes a provider using the v1 API field names. The API
// key is write-only: returning a blank value keeps the dashboard edit contract
// compatible without exposing the stored secret.
func providerToMap(p agentstore.ProviderInterface) map[string]any {
	if p == nil {
		return map[string]any{}
	}

	return map[string]any{
		"id":              p.GetID(),
		"name":            p.GetName(),
		"description":     p.GetDescription(),
		"status":          p.GetStatus(),
		"api_url":         p.GetAPIUrl(),
		"api_key":         "",
		"created_at":      p.GetCreatedAt(),
		"updated_at":      p.GetUpdatedAt(),
		"soft_deleted_at": p.GetSoftDeletedAt(),
		"is_soft_deleted": p.IsSoftDeleted(),
	}
}
