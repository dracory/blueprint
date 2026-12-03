package agentstore

import (
	"context"
	"errors"
	"strings"
)

// mcpFromRow creates a McpServerInterface from a database row.
func mcpFromRow(row map[string]any) McpServerInterface {
	if row == nil {
		return nil
	}
	mcp := &mcpServerImplementation{}
	hydrateRow(mcp, row)
	return mcp
}

func (s *store) McpCreate(ctx context.Context, mcp McpServerInterface) error {
	if mcp == nil {
		return errors.New("mcp is nil")
	}
	row, err := entityRowOf(mcp)
	if err != nil {
		return err
	}
	row["key"] = ""
	return s.db.Query().Table(s.mcpTableName).Create(row)
}

func (s *store) McpFindByID(ctx context.Context, id string) (McpServerInterface, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id is empty")
	}
	var rows []map[string]any
	if err := s.db.Query().Table(s.mcpTableName).
		Where(FIELD_ID+" = ?", id).
		Limit(1).
		Get(&rows); err != nil {
		return nil, err
	}
	if len(rows) < 1 {
		return nil, nil
	}
	return mcpFromRow(rows[0]), nil
}

func (s *store) McpList(ctx context.Context) ([]McpServerInterface, error) {
	var rows []map[string]any
	if err := s.db.Query().
		Table(s.mcpTableName).
		Where(FIELD_SOFT_DELETED_AT+" > ?", nowDateTime()).
		Get(&rows); err != nil {
		return nil, err
	}
	out := make([]McpServerInterface, 0, len(rows))
	for _, r := range rows {
		out = append(out, mcpFromRow(r))
	}
	return out, nil
}

func (s *store) McpUpdate(ctx context.Context, mcp McpServerInterface) error {
	if mcp == nil {
		return errors.New("mcp is nil")
	}
	if strings.TrimSpace(mcp.GetID()) == "" {
		return errors.New("mcp id is empty")
	}
	row, err := updateRowOf(mcp)
	if err != nil {
		return err
	}
	row[FIELD_UPDATED_AT] = nowDateTime()
	_, err = s.db.Query().Table(s.mcpTableName).
		Where(FIELD_ID+" = ?", mcp.GetID()).
		Update(row)
	return err
}

func (s *store) McpSoftDeleteByID(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is empty")
	}
	_, err := s.db.Query().
		Table(s.mcpTableName).
		Where(FIELD_ID+" = ?", id).
		Update(FIELD_SOFT_DELETED_AT, nowDateTime())
	return err
}

func (s *store) McpUpsert(ctx context.Context, mcp McpServerInterface) error {
	if mcp == nil {
		return errors.New("mcp is nil")
	}
	row, err := entityRowOf(mcp)
	if err != nil {
		return err
	}
	row["key"] = ""
	row[FIELD_UPDATED_AT] = nowDateTime()
	return s.upsertByID(s.mcpTableName, row, []string{
		FIELD_NAME, FIELD_DESCRIPTION, FIELD_TRANSPORT, "base_url",
		"headers_token", "api_key_token", "enabled",
		FIELD_UPDATED_AT, FIELD_SOFT_DELETED_AT,
	})
}
