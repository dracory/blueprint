package agentstore

import (
	"context"
	"errors"
	"strings"

	contractsorm "github.com/dracory/neat/contracts/database/orm"
	"github.com/dromara/carbon/v2"
)

func (s *store) personaListQuery(q PersonaQuery) contractsorm.Query {
	qb := s.db.Query().Table(s.personaTableName)
	if !q.IncludeSoftDeleted {
		qb = qb.Where(FIELD_SOFT_DELETED_AT+" > ?", nowDateTime())
	}
	if v := strings.TrimSpace(q.Status); v != "" {
		qb = qb.Where(FIELD_STATUS+" = ?", v)
	}
	if v := strings.TrimSpace(q.ID); v != "" {
		qb = qb.Where(FIELD_ID+" = ?", v)
	}
	if v := strings.TrimSpace(q.Name); v != "" {
		qb = qb.Where(FIELD_NAME+" = ?", v)
	}
	if v := strings.TrimSpace(q.VisibleToUserID); v != "" {
		qb = qb.Where("("+FIELD_IS_GLOBAL+" = ? OR "+FIELD_OWNER_ID+" = ?)", YES, v)
	}
	if v := strings.TrimSpace(q.Query); v != "" {
		like := "%" + v + "%"
		qb = qb.Where(FIELD_NAME+" LIKE ?", like)
	}
	if v := strings.TrimSpace(q.CreatedFrom); v != "" {
		qb = qb.Where(FIELD_CREATED_AT+" >= ?", v)
	}
	if v := strings.TrimSpace(q.CreatedTo); v != "" {
		qb = qb.Where(FIELD_CREATED_AT+" <= ?", v)
	}
	if v := strings.TrimSpace(q.UpdatedFrom); v != "" {
		qb = qb.Where(FIELD_UPDATED_AT+" >= ?", v)
	}
	if v := strings.TrimSpace(q.UpdatedTo); v != "" {
		if c := carbon.Parse(v, carbon.UTC); c != nil {
			qb = qb.Where(FIELD_UPDATED_AT+" <= ?", c.ToDateTimeString())
		}
	}
	return qb
}

func (s *store) GetPersonaTableName() string {
	return s.personaTableName
}

// personaFromRow creates a PersonaInterface from a database row.
func personaFromRow(row map[string]any) PersonaInterface {
	if row == nil {
		return nil
	}
	p := &personaImplementation{}
	hydrateRow(p, row)
	return p
}

// Persona operations
func (s *store) PersonaCreate(ctx context.Context, pi PersonaInterface) error {
	if pi == nil {
		return errors.New("persona is nil")
	}
	row, err := entityRowOf(pi)
	if err != nil {
		return err
	}
	return s.db.Query().Table(s.personaTableName).Create(row)
}

func (s *store) PersonaUpdate(ctx context.Context, pi PersonaInterface) error {
	if pi == nil {
		return errors.New("persona is nil")
	}
	if strings.TrimSpace(pi.GetID()) == "" {
		return errors.New("persona id is empty")
	}
	row, err := updateRowOf(pi)
	if err != nil {
		return err
	}
	_, err = s.db.Query().Table(s.personaTableName).
		Where(FIELD_ID+" = ?", pi.GetID()).
		Update(row)
	return err
}

func (s *store) PersonaUpsert(ctx context.Context, pi PersonaInterface) error {
	if pi == nil {
		return errors.New("persona is nil")
	}
	row, err := entityRowOf(pi)
	if err != nil {
		return err
	}
	return s.upsertByID(s.personaTableName, row, []string{
		FIELD_NAME, FIELD_STATUS, FIELD_DESCRIPTION, FIELD_OWNER_ID, FIELD_IS_GLOBAL,
		"opening_message", "model_id", "prompt_id", "mcp_server_ids",
		FIELD_UPDATED_AT, FIELD_SOFT_DELETED_AT,
	})
}

func (s *store) PersonaDeleteByID(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is empty")
	}
	_, err := s.db.Query().Table(s.personaTableName).
		Where(FIELD_ID+" = ?", id).
		Delete()
	return err
}

func (s *store) PersonaSoftDeleteByID(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is empty")
	}
	_, err := s.db.Query().
		Table(s.personaTableName).
		Where(FIELD_ID+" = ?", id).
		Update(FIELD_SOFT_DELETED_AT, nowDateTime())
	return err
}

func (s *store) PersonaFindByID(ctx context.Context, id string) (PersonaInterface, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id is empty")
	}
	var rows []map[string]any
	if err := s.db.Query().Table(s.personaTableName).
		Where(FIELD_ID+" = ?", id).
		Limit(1).
		Get(&rows); err != nil {
		return nil, err
	}
	if len(rows) < 1 {
		return nil, nil
	}
	return personaFromRow(rows[0]), nil
}

func (s *store) PersonaFindByName(ctx context.Context, name string) (PersonaInterface, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("name is empty")
	}
	var rows []map[string]any
	if err := s.db.Query().Table(s.personaTableName).
		Where(FIELD_NAME+" = ?", name).
		Limit(1).
		Get(&rows); err != nil {
		return nil, err
	}
	if len(rows) < 1 {
		return nil, nil
	}
	return personaFromRow(rows[0]), nil
}

func (s *store) PersonaCount(ctx context.Context, q PersonaQuery) (int64, error) {
	if q.Offset < 0 {
		q.Offset = 0
	}

	var total int64
	if err := s.personaListQuery(q).Count(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *store) PersonaList(ctx context.Context, q PersonaQuery) ([]PersonaInterface, int64, error) {
	if q.Limit <= 0 || q.Limit > 1000 {
		q.Limit = 20
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	order := strings.TrimSpace(q.OrderBy)
	if order == "" {
		order = FIELD_CREATED_AT + " desc"
	}

	var total int64
	if err := s.personaListQuery(q).Count(&total); err != nil {
		return nil, 0, err
	}

	var rows []map[string]any
	if err := s.personaListQuery(q).
		Order(order).
		Limit(q.Limit).
		Offset(q.Offset).
		Get(&rows); err != nil {
		return nil, 0, err
	}

	out := make([]PersonaInterface, 0, len(rows))
	for i := range rows {
		out = append(out, personaFromRow(rows[i]))
	}
	return out, total, nil
}
