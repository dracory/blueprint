// Package authz contains the small authorization predicates shared by the
// catalog API controllers. The API authentication middleware performs
// authentication; these helpers only interpret the authenticated user and
// resource ownership metadata.
package authz

import (
	"net/http"
	"strings"

	"github.com/dracory/api"
	basesession "github.com/dracory/base/session"
	"github.com/dracory/userstore"
)

// User returns the authenticated API user placed on the request by the API
// authentication middleware.
func User(r *http.Request) userstore.UserInterface {
	if r == nil {
		return nil
	}
	return basesession.GetAPIAuthUser(r)
}

// IsAdministrator reports whether user has administrator or superuser
// privileges. Superusers inherit administrative catalog management rights.
func IsAdministrator(user userstore.UserInterface) bool {
	return user != nil && (user.IsAdministrator() || user.IsSuperuser())
}

// RequireAdministrator returns nil for administrators/superusers and the
// public unauthorized response otherwise. A missing authenticated user is
// reported separately because the middleware normally prevents it.
func RequireAdministrator(r *http.Request) *api.Response {
	user := User(r)
	if user == nil {
		resp := api.Error("user is required")
		return &resp
	}
	if !IsAdministrator(user) {
		resp := api.Unauthorized("admin is required")
		return &resp
	}
	return nil
}

// CanUseOwnedGlobal implements the prompt/persona visibility rule: global
// records are usable by every authenticated user; private records only by
// their owner.
func CanUseOwnedGlobal(ownerID string, isGlobal bool, userID string) bool {
	if isGlobal {
		return true
	}
	ownerID = strings.TrimSpace(ownerID)
	userID = strings.TrimSpace(userID)
	return ownerID != "" && ownerID == userID
}

// CanMutateOwnedGlobal implements the prompt/persona mutation rule: owners
// mutate private records; only administrators/superusers mutate global
// records, including global records that happen to carry their owner ID.
func CanMutateOwnedGlobal(ownerID string, isGlobal bool, user userstore.UserInterface) bool {
	if user == nil {
		return false
	}
	if isGlobal {
		return IsAdministrator(user)
	}
	ownerID = strings.TrimSpace(ownerID)
	return ownerID != "" && ownerID == strings.TrimSpace(user.GetID())
}
