package agentstore

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type jsonPromptVersion struct {
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

func (s *store) GetPromptTableName() string {
	return s.promptTableName
}

// promptFromRow creates a PromptInterface from a database row.
func promptFromRow(row map[string]any) PromptInterface {
	if row == nil {
		return nil
	}
	p := &promptImplementation{}
	hydrateRow(p, row)
	p.SetHistory(deserializePromptHistory(castRowString(row, "history")))
	return p
}

// promptRow builds the row for a prompt, adding the serialized history
// which lives on a struct field rather than in the DataObject.
func promptRow(p PromptInterface) (map[string]any, error) {
	row, err := entityRowOf(p)
	if err != nil {
		return nil, err
	}
	row["history"] = serializePromptHistory(p.GetHistory())
	return row, nil
}

// castRowString returns the string value of a row column.
func castRowString(row map[string]any, column string) string {
	if v, ok := row[column]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func (s *store) PromptCreate(ctx context.Context, p PromptInterface) error {
	if p == nil {
		return errors.New("prompt is nil")
	}
	row, err := promptRow(p)
	if err != nil {
		return err
	}
	return s.db.Query().Table(s.promptTableName).Create(row)
}

func (s *store) PromptFindByID(ctx context.Context, id string) (PromptInterface, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id is empty")
	}
	var rows []map[string]any
	if err := s.db.Query().Table(s.promptTableName).
		Where(FIELD_ID+" = ?", id).
		Limit(1).
		Get(&rows); err != nil {
		return nil, err
	}
	if len(rows) < 1 {
		return nil, nil
	}
	return promptFromRow(rows[0]), nil
}

func (s *store) PromptUpdate(ctx context.Context, p PromptInterface) error {
	if p == nil {
		return errors.New("prompt is nil")
	}
	if strings.TrimSpace(p.GetID()) == "" {
		return errors.New("prompt id is empty")
	}
	row, err := promptRow(p)
	if err != nil {
		return err
	}
	delete(row, FIELD_ID)
	row[FIELD_UPDATED_AT] = nowDateTime()
	_, err = s.db.Query().Table(s.promptTableName).
		Where(FIELD_ID+" = ?", p.GetID()).
		Update(row)
	return err
}

func (s *store) PromptList(ctx context.Context) ([]PromptInterface, error) {
	return s.promptList(ctx, "")
}

// PromptListVisible lists active prompts visible to userID: rows they own
// plus administrator-curated global rows.
func (s *store) PromptListVisible(ctx context.Context, userID string) ([]PromptInterface, error) {
	return s.promptList(ctx, userID)
}

func (s *store) promptList(ctx context.Context, visibleToUserID string) ([]PromptInterface, error) {
	qb := s.db.Query().
		Table(s.promptTableName).
		Where(FIELD_SOFT_DELETED_AT+" > ?", nowDateTime())
	if userID := strings.TrimSpace(visibleToUserID); userID != "" {
		qb = qb.Where("("+FIELD_IS_GLOBAL+" = ? OR "+FIELD_OWNER_ID+" = ?)", YES, userID)
	}

	var rows []map[string]any
	if err := qb.Get(&rows); err != nil {
		return nil, err
	}
	result := make([]PromptInterface, 0, len(rows))
	for _, r := range rows {
		result = append(result, promptFromRow(r))
	}
	return result, nil
}

// PromptFindVisibleByID finds one prompt only when it is owned by userID or
// global. Private rows owned by other users are indistinguishable from
// missing rows to callers using this method.
func (s *store) PromptFindVisibleByID(
	ctx context.Context,
	id string,
	userID string,
) (PromptInterface, error) {
	prompt, err := s.PromptFindByID(ctx, id)
	if err != nil || prompt == nil {
		return prompt, err
	}
	if strings.TrimSpace(userID) == "" {
		return nil, nil
	}
	if !prompt.IsGlobal() && prompt.GetOwnerID() != strings.TrimSpace(userID) {
		return nil, nil
	}
	return prompt, nil
}

func (s *store) PromptDeleteByID(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is empty")
	}
	_, err := s.db.Query().Table(s.promptTableName).
		Where(FIELD_ID+" = ?", id).
		Delete()
	return err
}

func (s *store) PromptSoftDeleteByID(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is empty")
	}
	_, err := s.db.Query().
		Table(s.promptTableName).
		Where(FIELD_ID+" = ?", id).
		Update(FIELD_SOFT_DELETED_AT, nowDateTime())
	return err
}

func (s *store) PromptUpsert(ctx context.Context, p PromptInterface) error {
	if p == nil {
		return errors.New("prompt is nil")
	}
	row, err := promptRow(p)
	if err != nil {
		return err
	}
	row[FIELD_UPDATED_AT] = nowDateTime()
	return s.upsertByID(s.promptTableName, row, []string{
		FIELD_NAME, "content", FIELD_OWNER_ID, FIELD_IS_GLOBAL, "history",
		FIELD_UPDATED_AT, FIELD_SOFT_DELETED_AT,
	})
}

func serializePromptHistory(history []PromptVersionInterface) string {
	if len(history) == 0 {
		return ""
	}
	payload := make([]jsonPromptVersion, 0, len(history))
	for _, v := range history {
		if v == nil {
			continue
		}
		createdAt := v.GetCreatedAt()
		createdAtStr := ""
		if !createdAt.IsZero() {
			createdAtStr = createdAt.UTC().Format(time.RFC3339Nano)
		}
		payload = append(payload, jsonPromptVersion{
			Content:   v.GetContent(),
			CreatedAt: createdAtStr,
		})
	}
	if len(payload) == 0 {
		return ""
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return string(b)
}

func deserializePromptHistory(history string) []PromptVersionInterface {
	if strings.TrimSpace(history) == "" {
		return []PromptVersionInterface{}
	}
	var payload []jsonPromptVersion
	if err := json.Unmarshal([]byte(history), &payload); err != nil {
		return []PromptVersionInterface{}
	}
	result := make([]PromptVersionInterface, 0, len(payload))
	for _, pv := range payload {
		v := NewPromptVersion()
		v.SetContent(pv.Content)
		if strings.TrimSpace(pv.CreatedAt) != "" {
			if t, err := time.Parse(time.RFC3339Nano, pv.CreatedAt); err == nil {
				v.SetCreatedAt(t.UTC())
			}
		}
		result = append(result, v)
	}
	return result
}
