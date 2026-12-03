package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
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
		return "", "failed to store " + label, err
	}
	return token, "", nil
}

type serverCredentials struct {
	headers map[string]string
	secrets []string
}

// loadServerCredentials decrypts custom headers and the optional API key.
// Malformed stored header JSON intentionally resolves to no custom headers,
// matching v1. The API key becomes Authorization only when the custom headers
// do not already contain Authorization in any letter case.
func loadServerCredentials(
	ctx context.Context,
	application app.AppInterface,
	server agentstore.McpServerInterface,
) (serverCredentials, string, error) {
	credentials := serverCredentials{headers: map[string]string{}}
	vaultKey := ""
	if application.GetConfig() != nil {
		vaultKey = strings.TrimSpace(application.GetConfig().GetVaultStoreKey())
	}

	headersToken := strings.TrimSpace(server.GetHeadersToken())
	if headersToken != "" {
		if application.IsDisabledVaultStore() {
			return credentials, "vault store is required", nil
		}
		if vaultKey == "" {
			return credentials, "vault store key is required", nil
		}
		value, err := application.GetVaultStore().TokenRead(ctx, headersToken, vaultKey)
		if err != nil {
			return credentials, "failed to read headers", err
		}
		_ = json.Unmarshal([]byte(value), &credentials.headers)
		for _, value := range credentials.headers {
			if strings.TrimSpace(value) != "" {
				credentials.secrets = append(credentials.secrets, value)
			}
		}
	}

	apiKeyToken := strings.TrimSpace(server.GetAPIKeyToken())
	if apiKeyToken != "" {
		if application.IsDisabledVaultStore() {
			return credentials, "vault store is required", nil
		}
		if vaultKey == "" {
			return credentials, "vault store key is required", nil
		}
		apiKey, err := application.GetVaultStore().TokenRead(ctx, apiKeyToken, vaultKey)
		if err != nil {
			return credentials, "failed to read api key", err
		}
		apiKey = strings.TrimSpace(apiKey)
		if apiKey != "" {
			credentials.secrets = append(credentials.secrets, apiKey)
		}
		hasAuthorization := false
		for key := range credentials.headers {
			if strings.EqualFold(strings.TrimSpace(key), "Authorization") {
				hasAuthorization = true
				break
			}
		}
		if !hasAuthorization && apiKey != "" {
			credentials.headers["Authorization"] = "Bearer " + apiKey
		}
	}

	return credentials, "", nil
}

// redactSecretValues removes known credential material from an upstream MCP
// error before that error is returned to an API client. Error text can be
// controlled by the remote MCP server, so propagation must not blindly echo
// secrets back even when a malicious server reflects them.
func redactSecretValues(message string, credentials serverCredentials) string {
	secrets := append([]string{}, credentials.secrets...)
	for _, value := range credentials.headers {
		if strings.TrimSpace(value) != "" {
			secrets = append(secrets, value)
		}
	}
	sort.SliceStable(secrets, func(i, j int) bool { return len(secrets[i]) > len(secrets[j]) })
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		message = strings.ReplaceAll(message, secret, "[redacted]")
	}
	return message
}

func logStoreError(application app.AppInterface, err error) {
	if application != nil && application.GetLogger() != nil && err != nil {
		application.GetLogger().Error(err.Error())
	}
}
