package testutils

import (
	"errors"
	"net/http"

	"github.com/dracory/sessionstore"
	"github.com/dracory/userstore"
)

// SeedCompletedUserAndSession seeds a registration-complete active user and
// an API-usable authentication session for that user.
func SeedCompletedUserAndSession(userStore userstore.StoreInterface, sessionStore sessionstore.StoreInterface, userID string, r *http.Request, expiresSeconds int) (user userstore.UserInterface, session sessionstore.SessionInterface, err error) {
	if r == nil {
		return nil, nil, errors.New("request should not be nil")
	}
	user, err = SeedCompletedUser(userStore, userID)
	if err != nil {
		return nil, nil, err
	}
	session, err = SeedSession(sessionStore, r, user, expiresSeconds)
	if err != nil {
		return nil, nil, err
	}
	return user, session, nil
}
