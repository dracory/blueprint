package model

import "project/pkg/agentstore"

// modelToMap serializes a model using the v1 API field names. Modalities,
// source, and provider metadata are additive catalog fields required for
// OpenRouter-synced rows to round-trip through the API.
func modelToMap(m agentstore.ModelInterface) map[string]any {
	if m == nil {
		return map[string]any{}
	}

	return map[string]any{
		"id":                 m.GetID(),
		"name":               m.GetName(),
		"description":        m.GetDescription(),
		"provider_id":        m.GetProviderID(),
		"provider_model_key": m.GetProviderModelKey(),
		"input_modalities":   m.GetInputModalities(),
		"output_modalities":  m.GetOutputModalities(),
		"input_price":        m.GetInputPrice(),
		"output_price":       m.GetOutputPrice(),
		"context":            m.GetContext(),
		"status":             m.GetStatus(),
		"metadata":           m.GetProviderMetadata(),
		"source":             m.GetSource(),
		"created_at":         m.GetCreatedAt(),
		"updated_at":         m.GetUpdatedAt(),
		"soft_deleted_at":    m.GetSoftDeletedAt(),
		"is_soft_deleted":    m.IsSoftDeleted(),
	}
}
