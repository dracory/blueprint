package model

import (
	"context"
	"errors"

	"project/pkg/agentstore"
)

var errProviderReferenceNotFound = errors.New("provider not found")

// validateProviderReference performs the application-level reference check for
// model provider IDs. The catalog schema intentionally has no database foreign
// key in this port slice.
func validateProviderReference(
	ctx context.Context,
	store agentstore.StoreInterface,
	providerID string,
) error {
	provider, err := store.ProviderFindByID(ctx, providerID)
	if err != nil {
		return err
	}
	if provider == nil || provider.GetSoftDeletedAtCarbon().ToDateTimeString() != agentstore.MAX_DATETIME {
		return errProviderReferenceNotFound
	}
	return nil
}
