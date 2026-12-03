package agentstore

import (
	"context"
	"errors"
	"strings"
)

// GetModelTableName returns the name of the models table in the database.
//
// Returns:
// - string: The table name for models storage
func (s *store) GetModelTableName() string {
	return s.modelTableName
}

// modelFromRow creates a ModelInterface from a database row.
func modelFromRow(row map[string]any) ModelInterface {
	if row == nil {
		return nil
	}
	m := &modelImplementation{}
	hydrateRow(m, row)
	return m
}

// Model operations ============================================================================

// ModelCreate creates a new model in the database.
//
// Parameters:
// - ctx: Context for the database operation
// - m: The model interface containing the model data to create
//
// Returns:
// - error: Any error that occurred during the database operation
func (s *store) ModelCreate(ctx context.Context, m ModelInterface) error {
	if m == nil {
		return errors.New("model is nil")
	}
	row, err := entityRowOf(m)
	if err != nil {
		return err
	}
	return s.db.Query().Table(s.modelTableName).Create(row)
}

// ModelFindByID retrieves a model from the database by its unique ID.
//
// Parameters:
// - ctx: Context for the database operation
// - id: The unique identifier of the model to retrieve
//
// Returns:
// - ModelInterface: The found model interface, or nil if not found
// - error: Any error that occurred during the database operation (not including not found)
func (s *store) ModelFindByID(ctx context.Context, id string) (ModelInterface, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id is empty")
	}
	var rows []map[string]any
	if err := s.db.Query().Table(s.modelTableName).
		Where(FIELD_ID+" = ?", id).
		Limit(1).
		Get(&rows); err != nil {
		return nil, err
	}
	if len(rows) < 1 {
		return nil, nil
	}
	return modelFromRow(rows[0]), nil
}

// ModelUpdate updates an existing model in the database.
// It updates all model properties and sets the updated timestamp to the current time.
//
// Parameters:
// - ctx: Context for the database operation
// - m: The model interface containing the updated model data
//
// Returns:
// - error: Any error that occurred during the database operation
func (s *store) ModelUpdate(ctx context.Context, m ModelInterface) error {
	if m == nil {
		return errors.New("model is nil")
	}
	if strings.TrimSpace(m.GetID()) == "" {
		return errors.New("model id is empty")
	}
	row, err := updateRowOf(m)
	if err != nil {
		return err
	}
	row[FIELD_UPDATED_AT] = nowDateTime()
	_, err = s.db.Query().Table(s.modelTableName).
		Where(FIELD_ID+" = ?", m.GetID()).
		Update(row)
	return err
}

// ModelList retrieves all models from the database.
// It returns all non-soft-deleted models with their properties deserialized.
//
// Parameters:
// - ctx: Context for the database operation
//
// Returns:
// - []ModelInterface: Slice of all model interfaces found in the database
// - error: Any error that occurred during the database operation
func (s *store) ModelList(ctx context.Context) ([]ModelInterface, error) {
	var rows []map[string]any
	if err := s.db.Query().
		Table(s.modelTableName).
		Where(FIELD_SOFT_DELETED_AT+" > ?", nowDateTime()).
		Get(&rows); err != nil {
		return nil, err
	}
	result := make([]ModelInterface, 0, len(rows))
	for _, r := range rows {
		result = append(result, modelFromRow(r))
	}
	return result, nil
}

// ModelDeleteByID permanently deletes a model from the database by its ID.
// This is a hard delete operation that cannot be undone.
//
// Parameters:
// - ctx: Context for the database operation
// - id: The unique identifier of the model to delete
//
// Returns:
// - error: Any error that occurred during the database operation
func (s *store) ModelDeleteByID(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is empty")
	}
	_, err := s.db.Query().Table(s.modelTableName).
		Where(FIELD_ID+" = ?", id).
		Delete()
	return err
}

// ModelSoftDeleteByID marks a model as deleted by setting its soft_deleted_at timestamp.
// This is a soft delete operation that can be reversed and the model remains in the database.
//
// Parameters:
// - ctx: Context for the database operation
// - id: The unique identifier of the model to soft delete
//
// Returns:
// - error: Any error that occurred during the database operation
func (s *store) ModelSoftDeleteByID(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is empty")
	}
	_, err := s.db.Query().
		Table(s.modelTableName).
		Where(FIELD_ID+" = ?", id).
		Update(FIELD_SOFT_DELETED_AT, nowDateTime())
	return err
}

// ModelUpsert creates or updates a model in the database.
// It inserts the model if it doesn't exist, or updates it if it does,
// based on the model's unique ID.
//
// Parameters:
// - ctx: Context for the database operation
// - m: The model interface containing the model data to upsert
//
// Returns:
// - error: Any error that occurred during the database operation
func (s *store) ModelUpsert(ctx context.Context, m ModelInterface) error {
	if m == nil {
		return errors.New("model is nil")
	}
	row, err := entityRowOf(m)
	if err != nil {
		return err
	}
	row[FIELD_UPDATED_AT] = nowDateTime()
	return s.upsertByID(s.modelTableName, row, []string{
		FIELD_NAME, FIELD_DESCRIPTION, "provider_id", FIELD_PROVIDER_MODEL_KEY,
		"input_modalities", "output_modalities", "input_price", "output_price",
		"context", FIELD_STATUS, "metadata", "source", FIELD_UPDATED_AT,
	})
}
