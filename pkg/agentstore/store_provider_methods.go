package agentstore

import (
	"context"
	"errors"
	"strings"
)

func (s *store) GetProviderTableName() string {
	return s.providerTableName
}

// providerFromRow creates a ProviderInterface from a database row.
func providerFromRow(row map[string]any) ProviderInterface {
	if row == nil {
		return nil
	}
	p := &providerImplementation{}
	hydrateRow(p, row)
	return p
}

func (s *store) ProviderCreate(ctx context.Context, p ProviderInterface) error {
	if p == nil {
		return errors.New("provider is nil")
	}
	row, err := entityRowOf(p)
	if err != nil {
		return err
	}
	return s.db.Query().Table(s.providerTableName).Create(row)
}

func (s *store) ProviderFindByID(ctx context.Context, id string) (ProviderInterface, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id is empty")
	}
	var rows []map[string]any
	if err := s.db.Query().Table(s.providerTableName).
		Where(FIELD_ID+" = ?", id).
		Limit(1).
		Get(&rows); err != nil {
		return nil, err
	}
	if len(rows) < 1 {
		return nil, nil
	}
	return providerFromRow(rows[0]), nil
}

func (s *store) ProviderUpdate(ctx context.Context, p ProviderInterface) error {
	if p == nil {
		return errors.New("provider is nil")
	}
	if strings.TrimSpace(p.GetID()) == "" {
		return errors.New("provider id is empty")
	}
	row, err := updateRowOf(p)
	if err != nil {
		return err
	}
	row[FIELD_UPDATED_AT] = nowDateTime()
	_, err = s.db.Query().Table(s.providerTableName).
		Where(FIELD_ID+" = ?", p.GetID()).
		Update(row)
	return err
}

func (s *store) ProviderList(ctx context.Context) ([]ProviderInterface, error) {
	var rows []map[string]any
	if err := s.db.Query().
		Table(s.providerTableName).
		Where(FIELD_SOFT_DELETED_AT+" > ?", nowDateTime()).
		Get(&rows); err != nil {
		return nil, err
	}
	result := make([]ProviderInterface, 0, len(rows))
	for _, r := range rows {
		result = append(result, providerFromRow(r))
	}
	return result, nil
}

func (s *store) ProviderDeleteByID(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is empty")
	}
	_, err := s.db.Query().Table(s.providerTableName).
		Where(FIELD_ID+" = ?", id).
		Delete()
	return err
}

func (s *store) ProviderSoftDeleteByID(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is empty")
	}
	_, err := s.db.Query().
		Table(s.providerTableName).
		Where(FIELD_ID+" = ?", id).
		Update(FIELD_SOFT_DELETED_AT, nowDateTime())
	return err
}

func (s *store) ProviderUpsert(ctx context.Context, p ProviderInterface) error {
	if p == nil {
		return errors.New("provider is nil")
	}
	row, err := entityRowOf(p)
	if err != nil {
		return err
	}
	row[FIELD_UPDATED_AT] = nowDateTime()
	return s.upsertByID(s.providerTableName, row, []string{
		FIELD_NAME, FIELD_DESCRIPTION, "api_url", FIELD_API_KEY, FIELD_STATUS,
		FIELD_UPDATED_AT, FIELD_SOFT_DELETED_AT,
	})
}
