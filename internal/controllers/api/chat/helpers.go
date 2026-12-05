package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"project/pkg/agentstore"

	basesession "github.com/dracory/base/session"
)

const (
	messageRoleAssistant = "assistant"
	messageRoleSystem    = "system"
	messageRoleTool      = "tool"
	messageRoleUser      = "user"
)

// decodeJSONBody preserves the v1 controllers' lenient behavior: malformed or
// absent JSON leaves the zero-value payload and normal required-field
// validation produces the public error.
func decodeJSONBody(r *http.Request, payload any) {
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(payload)
	}
}

// authenticatedUserID returns the user ID placed in the request context by the
// API authentication middleware.
func authenticatedUserID(r *http.Request) string {
	user := basesession.GetAPIAuthUser(r)
	if user == nil {
		return ""
	}
	return strings.TrimSpace(user.GetID())
}

// findOwnedActiveChat loads a chat only when it exists, belongs to userID, and
// has not been soft-deleted. A nil chat with nil error means "not found".
func findOwnedActiveChat(
	ctx context.Context,
	store agentstore.StoreInterface,
	userID string,
	chatID string,
) (agentstore.ChatInterface, error) {
	ch, err := store.ChatFindByID(ctx, chatID)
	if err != nil {
		return nil, err
	}
	if ch == nil || ch.GetOwnerID() != userID ||
		isSoftDeletedRecord(ch.GetSoftDeletedAt()) {
		return nil, nil
	}
	return ch, nil
}

// findUsablePersona loads a persona only when the authenticated user may use
// it. Missing rows and inaccessible private rows both remain indistinguishable
// to the caller. Empty agent IDs preserve the optional-reference behavior.
func findUsablePersona(
	ctx context.Context,
	store agentstore.StoreInterface,
	userID string,
	personaID string,
) (agentstore.PersonaInterface, error) {
	personaID = strings.TrimSpace(personaID)
	if personaID == "" {
		return nil, nil
	}
	persona, err := store.PersonaFindByID(ctx, personaID)
	if err != nil || persona == nil {
		return persona, err
	}
	if isSoftDeletedRecord(persona.GetSoftDeletedAt()) ||
		!agentstore.OwnedGlobalVisible(persona.GetOwnerID(), persona.IsGlobal(), userID) {
		return nil, nil
	}
	return persona, nil
}

// normalizeMessageRole validates the roles used by the chat completion
// contract. Roles are lowercase in the v1 dashboard and in LLM APIs.
func normalizeMessageRole(role string) (string, bool) {
	role = strings.ToLower(strings.TrimSpace(role))
	switch role {
	case messageRoleAssistant, messageRoleSystem, messageRoleTool, messageRoleUser:
		return role, true
	default:
		return "", false
	}
}

func stringValue(values map[string]any, key string) string {
	if values == nil {
		return ""
	}
	value, _ := values[key].(string)
	return value
}

// isSoftDeletedRecord treats any value other than the active sentinel as a
// deletion marker. carbon's second-precision IsPast comparison reports a row
// deleted in the current second as still active, so it cannot be used for
// immediate post-delete authorization decisions.
func isSoftDeletedRecord(softDeletedAt string) bool {
	softDeletedAt = strings.TrimSpace(softDeletedAt)
	// SQLite drivers may hydrate DATETIME columns as time.Time values before
	// agentstore casts them back to strings, suffixing the value with a
	// timezone (for example, " +0000 UTC"). Compare the datetime prefix.
	if len(softDeletedAt) >= len(agentstore.MAX_DATETIME) {
		softDeletedAt = softDeletedAt[:len(agentstore.MAX_DATETIME)]
		if softDeletedAt[10] == 'T' {
			softDeletedAt = softDeletedAt[:10] + " " + softDeletedAt[11:]
		}
	}
	return softDeletedAt != "" && softDeletedAt != agentstore.MAX_DATETIME
}

func metadataValue(values map[string]any) (metadata map[string]any, exists bool, valid bool) {
	if values == nil {
		return nil, false, false
	}
	raw, exists := values["metadata"]
	if !exists || raw == nil {
		return nil, false, false
	}
	metadata, valid = raw.(map[string]any)
	return metadata, true, valid
}
