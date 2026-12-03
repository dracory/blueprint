package chat

import (
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
	"github.com/dromara/carbon/v2"
)

// ChatMessageUpdateController updates an owned message in an owned chat.
type ChatMessageUpdateController struct {
	app app.AppInterface
}

// NewChatMessageUpdateController constructs the controller.
func NewChatMessageUpdateController(app app.AppInterface) *ChatMessageUpdateController {
	return &ChatMessageUpdateController{app: app}
}

type chatMessageUpdateRequestPayload struct {
	ChatID  string         `json:"chat_id"`
	Message map[string]any `json:"message"`
}

// Handler handles POST /api/chat-message-update.
func (c *ChatMessageUpdateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatMessageUpdateRequestPayload{}
	decodeJSONBody(r, &payload)

	chatID := strings.TrimSpace(payload.ChatID)
	if chatID == "" {
		return api.Error("chat_id is required").ToString()
	}
	if payload.Message == nil {
		return api.Error("message is required").ToString()
	}

	id := strings.TrimSpace(stringValue(payload.Message, "id"))
	if id == "" {
		return api.Error("message.id is required").ToString()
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

	if _, exists := payload.Message["role"]; exists {
		roleRaw := strings.TrimSpace(stringValue(payload.Message, "role"))
		if roleRaw == "" {
			return api.Error("role is required").ToString()
		}
		role, validRole := normalizeMessageRole(roleRaw)
		if !validRole {
			return api.Error("role is invalid").ToString()
		}
		msg.SetRole(role)
	}

	if _, exists := payload.Message["content"]; exists {
		content := strings.TrimSpace(stringValue(payload.Message, "content"))
		if content == "" {
			return api.Error("content is required").ToString()
		}
		msg.SetContent(content)
	}

	if status := strings.TrimSpace(stringValue(payload.Message, "status")); status != "" {
		msg.SetStatus(status)
	}

	metadata, metadataExists, metadataValid := metadataValue(payload.Message)
	if metadataExists && !metadataValid {
		return api.Error("metadata must be an object").ToString()
	}
	if metadataExists {
		msg.AddMetadata(metadata)
	}

	modelID := strings.TrimSpace(stringValue(payload.Message, "model_id"))
	modelName := strings.TrimSpace(stringValue(payload.Message, "model_name"))
	if modelID != "" || modelName != "" {
		msg.AddMetadata(map[string]any{
			"model_id":   modelID,
			"model_name": modelName,
		})
	}

	msg.SetUpdatedAt(carbon.Now(carbon.UTC).ToDateTimeString())

	if err := store.ChatMessageUpdate(r.Context(), msg); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to update message").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"message": chatMessageToMap(msg),
	}).ToString()
}
