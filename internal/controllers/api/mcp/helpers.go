package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
	basesession "github.com/dracory/base/session"
)

const (
	defaultToolClientTimeout  = 20 * time.Second
	defaultToolRequestTimeout = 25 * time.Second
)

// decodeJSONBody preserves the v1 controllers' lenient behavior: malformed or
// absent JSON leaves the zero-value payload and normal required-field
// validation produces the public error.
func decodeJSONBody(r *http.Request, payload any) {
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(payload)
	}
}

// flexibleEnabled accepts the v1 dashboard's yes/no strings and the boolean
// representation used by some legacy API clients. Unknown values are left
// empty so they retain the v1 "no change" update behavior.
type flexibleEnabled string

func (v *flexibleEnabled) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		*v = flexibleEnabled(text)
		return nil
	}
	var enabled bool
	if err := json.Unmarshal(data, &enabled); err == nil {
		if enabled {
			*v = flexibleEnabled(agentstore.YES)
		} else {
			*v = flexibleEnabled(agentstore.NO)
		}
	}
	return nil
}

func requireAdmin(application app.AppInterface, r *http.Request) *api.Response {
	if application == nil {
		resp := api.Error("app is required")
		return &resp
	}
	user := basesession.GetAPIAuthUser(r)
	if user == nil {
		resp := api.Error("user is required")
		return &resp
	}
	if !user.IsAdministrator() && !user.IsSuperuser() {
		resp := api.Unauthorized("admin is required")
		return &resp
	}
	return nil
}

// isSoftDeletedRecord compares the active sentinel as a normalized datetime
// prefix. Carbon's IsPast comparison is second-precision and can report a row
// deleted in the current second as still active.
func isSoftDeletedRecord(softDeletedAt string) bool {
	softDeletedAt = strings.TrimSpace(softDeletedAt)
	if len(softDeletedAt) >= len(agentstore.MAX_DATETIME) {
		softDeletedAt = softDeletedAt[:len(agentstore.MAX_DATETIME)]
		if softDeletedAt[10] == 'T' {
			softDeletedAt = softDeletedAt[:10] + " " + softDeletedAt[11:]
		}
	}
	return softDeletedAt != "" && softDeletedAt != agentstore.MAX_DATETIME
}

// vaultTokenUpsert stores a secret in the vault and maps failures to the
// exact public v1 error strings for the supplied field label.
func vaultTokenUpsert(
	ctx context.Context,
	application app.AppInterface,
	existingToken string,
	value string,
	label string,
) (token string, publicError string, err error) {
	if application.IsDisabledVaultStore() {
		return "", "vault store is required for " + label, nil
	}
	if application.GetConfig() == nil || strings.TrimSpace(application.GetConfig().GetVaultStoreKey()) == "" {
		return "", "vault store key is required for " + label, nil
	}
	token, err = application.GetVaultStore().TokenUpsert(
		ctx,
		existingToken,
		value,
		application.GetConfig().GetVaultStoreKey(),
	)
	if err != nil {
		return "", "", err
	}
	return token, "", nil
}

func logStoreError(application app.AppInterface, err error) {
	if application != nil && application.GetLogger() != nil && err != nil {
		application.GetLogger().Error(err.Error())
	}
}
