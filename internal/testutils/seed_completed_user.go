package testutils

import (
	"context"

	"github.com/dracory/userstore"
)

// SeedCompletedUser seeds an active user whose package registration contract
// is complete. API authentication tests should use this fixture because
// protected Bearer APIs hard-block users with empty first or last names.
func SeedCompletedUser(userStore userstore.StoreInterface, userID string) (userstore.UserInterface, error) {
	user, err := SeedUser(userStore, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, nil
	}

	changed := false
	if user.GetFirstName() == "" {
		user.SetFirstName("Test")
		changed = true
	}
	if user.GetLastName() == "" {
		user.SetLastName("User")
		changed = true
	}
	if changed {
		if err := userStore.UserUpdate(context.Background(), user); err != nil {
			return nil, err
		}
	}
	return user, nil
}
