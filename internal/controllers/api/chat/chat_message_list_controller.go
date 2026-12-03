package chat

import (
	"net/http"
	"strings"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
)

// ChatMessageListController lists messages in an owned chat.
type ChatMessageListController struct {
	app app.AppInterface
}

// NewChatMessageListController constructs the controller.
func NewChatMessageListController(app app.AppInterface) *ChatMessageListController {
	return &ChatMessageListController{app: app}
}

type chatMessageListRequestPayload struct {
	ChatID      string `json:"chatId"`
	ChatID2     string `json:"chat_id"`
	Limit       int    `json:"limit"`
	Offset      int    `json:"offset"`
	IncludeSoft bool   `json:"include_soft_deleted"`
	OrderBy     string `json:"order_by"`
}

// Handler handles POST /api/chat-message-list.
func (c *ChatMessageListController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatMessageListRequestPayload{}
	decodeJSONBody(r, &payload)

	chatID := strings.TrimSpace(payload.ChatID)
	if chatID == "" {
		chatID = strings.TrimSpace(payload.ChatID2)
	}
	if chatID == "" {
		return api.Error("chatId is required").ToString()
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

	q := agentstore.ChatMessageQuery{
		OwnerID:            userID,
		ChatID:             chatID,
		IncludeSoftDeleted: payload.IncludeSoft,
		Limit:              payload.Limit,
		Offset:             payload.Offset,
		OrderBy:            strings.TrimSpace(payload.OrderBy),
	}

	messages, total, err := store.ChatMessageList(r.Context(), q)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to list messages").ToString()
	}

	items := make([]map[string]any, 0, len(messages))
	for _, message := range messages {
		if message == nil {
			continue
		}
		items = append(items, chatMessageToMap(message))
	}

	return api.SuccessWithData("success", map[string]any{
		"items": items,
		"total": total,
	}).ToString()
}
