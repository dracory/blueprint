package chat

import (
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
)

// ChatSoftDeleteController soft-deletes an owned chat.
type ChatSoftDeleteController struct {
	app app.AppInterface
}

// NewChatSoftDeleteController constructs the controller.
func NewChatSoftDeleteController(app app.AppInterface) *ChatSoftDeleteController {
	return &ChatSoftDeleteController{app: app}
}

type chatSoftDeleteRequestPayload struct {
	ID string `json:"id"`
}

// Handler handles POST /api/chat-soft-delete.
func (c *ChatSoftDeleteController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatSoftDeleteRequestPayload{}
	decodeJSONBody(r, &payload)
	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("id is required").ToString()
	}

	store := c.app.GetAgentStore()
	ch, err := findOwnedActiveChat(r.Context(), store, userID, id)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to find chat").ToString()
	}
	if ch == nil {
		return api.Error("chat not found").ToString()
	}

	if err := store.ChatSoftDeleteByID(r.Context(), id); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to delete chat").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"id": id,
	}).ToString()
}
