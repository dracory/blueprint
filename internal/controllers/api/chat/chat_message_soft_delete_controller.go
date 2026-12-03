package chat

import (
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
)

// ChatMessageSoftDeleteController soft-deletes an owned message.
type ChatMessageSoftDeleteController struct {
	app app.AppInterface
}

// NewChatMessageSoftDeleteController constructs the controller.
func NewChatMessageSoftDeleteController(app app.AppInterface) *ChatMessageSoftDeleteController {
	return &ChatMessageSoftDeleteController{app: app}
}

type chatMessageSoftDeleteRequestPayload struct {
	ChatID  string `json:"chatId"`
	ChatID2 string `json:"chat_id"`
	ID      string `json:"id"`
}

// Handler handles POST /api/chat-message-soft-delete.
func (c *ChatMessageSoftDeleteController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatMessageSoftDeleteRequestPayload{}
	decodeJSONBody(r, &payload)

	chatID := strings.TrimSpace(payload.ChatID)
	if chatID == "" {
		chatID = strings.TrimSpace(payload.ChatID2)
	}
	id := strings.TrimSpace(payload.ID)
	if chatID == "" || id == "" {
		return api.Error("chatId and id are required").ToString()
	}

	store := c.app.GetAgentStore()
	ch, err := findOwnedActiveChat(r.Context(), store, userID, chatID)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to find chat").ToString()
	}
	if ch == nil {
		return api.Error("chat not found").ToString()
	}

	msg, err := store.ChatMessageFindByID(r.Context(), id)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to find message").ToString()
	}
	if msg == nil || msg.GetOwnerID() != userID || msg.GetChatID() != chatID ||
		isSoftDeletedRecord(msg.GetSoftDeletedAt()) {
		return api.Error("message not found").ToString()
	}

	if err := store.ChatMessageSoftDeleteByID(r.Context(), id); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to delete message").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"id": id,
	}).ToString()
}
