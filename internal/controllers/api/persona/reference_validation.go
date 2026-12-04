package persona

import (
	"context"
	"errors"

	"project/pkg/agentstore"

	"github.com/dracory/userstore"
)

var errModelReferenceNotFound = errors.New("model not found")
var errPromptReferenceNotFound = errors.New("prompt not found")

// validateModelReference checks an optional persona model reference in
// application code; this task deliberately adds no database foreign keys.
func validateModelReference(
	ctx context.Context,
	store agentstore.StoreInterface,
	modelID string,
) error {
	if modelID == "" {
		return nil
	}
	model, err := store.ModelFindByID(ctx, modelID)
	if err != nil {
		return err
	}
	if model == nil || model.GetSoftDeletedAtCarbon().ToDateTimeString() != agentstore.MAX_DATETIME {
		return errModelReferenceNotFound
	}
	return nil
}

// validatePromptReference checks an optional persona prompt reference in
// application code; this task deliberately adds no database foreign keys.
func validatePromptReference(
	ctx context.Context,
	store agentstore.StoreInterface,
	promptID string,
	user userstore.UserInterface,
) error {
	if promptID == "" {
		return nil
	}
	prompt, err := store.PromptFindByID(ctx, promptID)
	if err != nil {
		return err
	}
	if prompt == nil || prompt.GetSoftDeletedAt().Format("2006-01-02 15:04:05") != agentstore.MAX_DATETIME ||
		!canUsePromptReference(prompt, user) {
		return errPromptReferenceNotFound
	}
	return nil
}
