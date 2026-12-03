package chat

import (
	"net/http"
	"strings"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
	"github.com/dromara/carbon/v2"
)

// ChatMessageCreateController creates a message in an owned chat.
type ChatMessageCreateController struct {
	app app.AppInterface
}

// NewChatMessageCreateController constructs the controller.
func NewChatMessageCreateController(app app.AppInterface) *ChatMessageCreateController {
	return &ChatMessageCreateController{app: app}
}

type chatMessageCreateRequestPayload struct {
	ChatID  string         `json:"chat_id"`
	Message map[string]any `json:"message"`
}

// Handler handles POST /api/chat-message-create.
func (c *ChatMessageCreateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatMessageCreateRequestPayload{}
	decodeJSONBody(r, &payload)

	chatID := strings.TrimSpace(payload.ChatID)
	if chatID == "" {
		return api.Error("chat_id is required").ToString()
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

	if payload.Message == nil {
		return api.Error("message is required").ToString()
	}

	roleRaw := strings.TrimSpace(stringValue(payload.Message, "role"))
	if roleRaw == "" {
		return api.Error("role is required").ToString()
	}
	role, validRole := normalizeMessageRole(roleRaw)
	if !validRole {
		return api.Error("role is invalid").ToString()
	}

	content := strings.TrimSpace(stringValue(payload.Message, "content"))
	if content == "" {
		return api.Error("content is required").ToString()
	}

	metadata, metadataExists, metadataValid := metadataValue(payload.Message)
	if metadataExists && !metadataValid {
		return api.Error("metadata must be an object").ToString()
	}

	m := agentstore.NewChatMessage()
	m.SetChatID(chatID)
	m.SetOwnerID(userID)
	m.SetRole(role)
	m.SetContent(content)

	status := strings.TrimSpace(stringValue(payload.Message, "status"))
	if status == "" {
		status = agentstore.STATUS_ACTIVE
	}
	m.SetStatus(status)

	if metadataExists {
		m.SetMetadata(metadata)
	}
	modelID := strings.TrimSpace(stringValue(payload.Message, "model_id"))
	modelName := strings.TrimSpace(stringValue(payload.Message, "model_name"))
	if modelID != "" || modelName != "" {
		m.AddMetadata(map[string]any{
			"model_id":   modelID,
			"model_name": modelName,
		})
	}

	now := carbon.Now(carbon.UTC).ToDateTimeString()
	m.SetCreatedAt(now)
	m.SetUpdatedAt(now)

	if err := store.ChatMessageCreate(r.Context(), m); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to create message").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"message": chatMessageToMap(m),
	}).ToString()
}
