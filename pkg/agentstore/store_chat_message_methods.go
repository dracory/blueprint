package agentstore

import (
	"context"
	"errors"
	contractsorm "github.com/dracory/neat/contracts/database/orm"
	"strings"
)

// chatMessageFromRow creates a ChatMessageInterface from a database row.
func chatMessageFromRow(row map[string]any) ChatMessageInterface {
	if row == nil {
		return nil
	}
	m := &chatMessageImplementation{}
	hydrateRow(m, row)
	return m
}

func (s *store) ChatMessageCreate(ctx context.Context, m ChatMessageInterface) error {
	if m == nil {
		return errors.New("message is nil")
	}
	row, err := entityRowOf(m)
	if err != nil {
		return err
	}
	return s.db.Query().Table(s.chatMessageTableName).Create(row)
}

func (s *store) ChatMessageUpdate(ctx context.Context, m ChatMessageInterface) error {
	if m == nil {
		return errors.New("message is nil")
	}
	if strings.TrimSpace(m.GetID()) == "" {
		return errors.New("message id is empty")
	}
	row, err := updateRowOf(m)
	if err != nil {
		return err
	}
	_, err = s.db.Query().Table(s.chatMessageTableName).
		Where(FIELD_ID+" = ?", m.GetID()).
		Update(row)
	return err
}

func (s *store) ChatMessageFindByID(ctx context.Context, id string) (ChatMessageInterface, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id is empty")
	}
	var rows []map[string]any
	if err := s.db.Query().Table(s.chatMessageTableName).
		Where(FIELD_ID+" = ?", id).
		Limit(1).
		Get(&rows); err != nil {
		return nil, err
	}
	if len(rows) < 1 {
		return nil, nil
	}
	return chatMessageFromRow(rows[0]), nil
}

// chatMessageListQuery builds the filtered query for chat message list and
// count operations. neat query builders are single-use, so callers must build
// a fresh query for each execution.
func (s *store) chatMessageListQuery(q ChatMessageQuery) contractsorm.Query {
	qb := s.db.Query().Table(s.chatMessageTableName)
	if !q.IncludeSoftDeleted {
		qb = qb.Where(FIELD_SOFT_DELETED_AT+" > ?", nowDateTime())
	}
	if v := strings.TrimSpace(q.OwnerID); v != "" {
		qb = qb.Where("owner_id = ?", v)
	}
	if v := strings.TrimSpace(q.ChatID); v != "" {
		qb = qb.Where("chat_id = ?", v)
	}
	return qb
}

func (s *store) ChatMessageList(ctx context.Context, q ChatMessageQuery) ([]ChatMessageInterface, int64, error) {
	if q.Limit <= 0 || q.Limit > 1000 {
		q.Limit = 200
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	order := strings.TrimSpace(q.OrderBy)
	if order == "" {
		order = FIELD_CREATED_AT + " asc"
	}

	var total int64
	if err := s.chatMessageListQuery(q).Count(&total); err != nil {
		return nil, 0, err
	}

	var rows []map[string]any
	if err := s.chatMessageListQuery(q).
		Order(order).
		Limit(q.Limit).
		Offset(q.Offset).
		Get(&rows); err != nil {
		return nil, 0, err
	}

	out := make([]ChatMessageInterface, 0, len(rows))
	for i := range rows {
		out = append(out, chatMessageFromRow(rows[i]))
	}

	return out, total, nil
}

func (s *store) ChatMessageSoftDeleteByID(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is empty")
	}
	_, err := s.db.Query().
		Table(s.chatMessageTableName).
		Where(FIELD_ID+" = ?", id).
		Update(FIELD_SOFT_DELETED_AT, nowDateTime())
	return err
}
