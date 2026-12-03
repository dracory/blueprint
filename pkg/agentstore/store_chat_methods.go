package agentstore

import (
	"context"
	"errors"
	"strings"

	contractsorm "github.com/dracory/neat/contracts/database/orm"
)

func (s *store) chatListQuery(q ChatQuery) contractsorm.Query {
	qb := s.db.Query().Table(s.chatTableName)
	if !q.IncludeSoftDeleted {
		qb = qb.Where(FIELD_SOFT_DELETED_AT+" > ?", nowDateTime())
	}
	if v := strings.TrimSpace(q.OwnerID); v != "" {
		qb = qb.Where("owner_id = ?", v)
	}
	if v := strings.TrimSpace(q.AgentID); v != "" {
		qb = qb.Where("agent_id = ?", v)
	}
	return qb
}

// chatFromRow creates a ChatInterface from a database row.
func chatFromRow(row map[string]any) ChatInterface {
	if row == nil {
		return nil
	}
	c := &chatImplementation{}
	hydrateRow(c, row)
	return c
}

func (s *store) ChatCreate(ctx context.Context, c ChatInterface) error {
	if c == nil {
		return errors.New("chat is nil")
	}
	row, err := entityRowOf(c)
	if err != nil {
		return err
	}
	return s.db.Query().Table(s.chatTableName).Create(row)
}

func (s *store) ChatUpdate(ctx context.Context, c ChatInterface) error {
	if c == nil {
		return errors.New("chat is nil")
	}
	if strings.TrimSpace(c.GetID()) == "" {
		return errors.New("chat id is empty")
	}
	row, err := updateRowOf(c)
	if err != nil {
		return err
	}
	_, err = s.db.Query().Table(s.chatTableName).
		Where(FIELD_ID+" = ?", c.GetID()).
		Update(row)
	return err
}

func (s *store) ChatFindByID(ctx context.Context, id string) (ChatInterface, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id is empty")
	}
	var rows []map[string]any
	if err := s.db.Query().Table(s.chatTableName).
		Where(FIELD_ID+" = ?", id).
		Limit(1).
		Get(&rows); err != nil {
		return nil, err
	}
	if len(rows) < 1 {
		return nil, nil
	}
	return chatFromRow(rows[0]), nil
}

func (s *store) ChatCount(ctx context.Context, q ChatQuery) (int64, error) {
	if q.Offset < 0 {
		q.Offset = 0
	}

	var total int64
	if err := s.chatListQuery(q).Count(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *store) ChatList(ctx context.Context, q ChatQuery) ([]ChatInterface, int64, error) {
	if q.Limit <= 0 || q.Limit > 1000 {
		q.Limit = 50
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	order := strings.TrimSpace(q.OrderBy)
	if order == "" {
		order = FIELD_CREATED_AT + " desc"
	}

	var total int64
	if err := s.chatListQuery(q).Count(&total); err != nil {
		return nil, 0, err
	}

	var rows []map[string]any
	if err := s.chatListQuery(q).
		Order(order).
		Limit(q.Limit).
		Offset(q.Offset).
		Get(&rows); err != nil {
		return nil, 0, err
	}

	out := make([]ChatInterface, 0, len(rows))
	for i := range rows {
		out = append(out, chatFromRow(rows[i]))
	}

	return out, total, nil
}

func (s *store) ChatSoftDeleteByID(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is empty")
	}
	_, err := s.db.Query().
		Table(s.chatTableName).
		Where(FIELD_ID+" = ?", id).
		Update(FIELD_SOFT_DELETED_AT, nowDateTime())
	return err
}
