package agentstore

import (
	"errors"
	"strings"
	"time"

	"github.com/dromara/carbon/v2"
	"github.com/spf13/cast"
)

// dataCarrier is implemented by all DataObject-backed entities.
type dataCarrier interface {
	Data() map[string]string
	Hydrate(data map[string]string)
	MarkAsNotDirty(columns ...string)
}

// entityRowOf converts an entity interface to a row, returning an error
// when the entity is not backed by a DataObject.
func entityRowOf(entity any) (map[string]any, error) {
	carrier, ok := entity.(dataCarrier)
	if !ok {
		return nil, errors.New("entity is not data-backed")
	}
	return entityRow(carrier), nil
}

// updateRowOf is entityRowOf minus the primary key column.
func updateRowOf(entity any) (map[string]any, error) {
	row, err := entityRowOf(entity)
	if err != nil {
		return nil, err
	}
	delete(row, FIELD_ID)
	return row, nil
}

// entityRow converts a DataObject-backed entity to a map[string]any row
// suitable for neat's Create and Update query methods.
func entityRow(entity dataCarrier) map[string]any {
	row := map[string]any{}
	for k, v := range entity.Data() {
		row[k] = v
	}
	return row
}

// hydrateRow fills a DataObject-backed entity from a database row
// without marking the entity as dirty.
func hydrateRow(entity dataCarrier, row map[string]any) {
	entity.Hydrate(mapAnyToString(row))
}

// mapAnyToString converts a database result row to a string map.
func mapAnyToString(m map[string]any) map[string]string {
	result := make(map[string]string, len(m))
	for k, v := range m {
		result[k] = cast.ToString(v)
	}
	return result
}

// nowDateTime returns the current UTC time formatted for datetime columns.
func nowDateTime() string {
	return carbon.Now(carbon.UTC).ToDateTimeString(carbon.UTC)
}

func splitCommaSeparatedIDs(v string) []string {
	v = strings.TrimSpace(v)
	if v == "" {
		return []string{}
	}

	parts := strings.Split(v, ",")
	ids := make([]string, 0, len(parts))
	for _, p := range parts {
		id := strings.TrimSpace(p)
		if id == "" {
			continue
		}
		ids = append(ids, id)
	}
	return ids
}

func joinCommaSeparatedIDs(ids []string) string {
	if len(ids) == 0 {
		return ""
	}

	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		parts = append(parts, id)
	}

	return strings.Join(parts, ",")
}

// upsertByID replicates INSERT ... ON CONFLICT(id) DO UPDATE semantics.
// If a row with the same id exists, only updateCols are updated;
// otherwise the full row is inserted.
func (s *store) upsertByID(table string, row map[string]any, updateCols []string) error {
	id, ok := row[FIELD_ID]
	if !ok {
		return errors.New("upsert row missing id")
	}

	var exists bool
	if err := s.db.Query().Table(table).Where(FIELD_ID+" = ?", id).Exists(&exists); err != nil {
		return err
	}

	if !exists {
		return s.db.Query().Table(table).Create(row)
	}

	updates := map[string]any{}
	for _, col := range updateCols {
		if v, ok := row[col]; ok {
			updates[col] = v
		}
	}
	if len(updates) == 0 {
		return nil
	}

	_, err := s.db.Query().Table(table).
		Where(FIELD_ID+" = ?", id).
		Update(updates)
	return err
}

func formatDateTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02 15:04:05")
}
