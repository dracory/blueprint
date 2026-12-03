package chat

import (
	"net/http"
	"strings"

	"project/internal/app"
	"project/internal/services/chatcompletion"

	"github.com/dracory/api"
)

// ChatMessageRegenerateController is the thin HTTP adapter over the
// regeneration orchestration in the chat completion service.
type ChatMessageRegenerateController struct {
	app     app.AppInterface
	service *chatcompletion.Service
}

// NewChatMessageRegenerateController constructs the controller. Service
// options exist so tests can inject fake LLM factories and tool invokers.
func NewChatMessageRegenerateController(
	application app.AppInterface,
	serviceOptions ...chatcompletion.ServiceOption,
) *ChatMessageRegenerateController {
	return &ChatMessageRegenerateController{
		app:     application,
		service: chatcompletion.NewService(application, serviceOptions...),
	}
}

type chatMessageRegenerateRequestPayload struct {
	MessageID string `json:"message_id"`
}

// Handler handles POST /api/chat-message-regenerate.
func (c *ChatMessageRegenerateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatMessageRegenerateRequestPayload{}
	decodeJSONBody(r, &payload)

	if strings.TrimSpace(payload.MessageID) == "" {
		return api.Error("message_id is required").ToString()
	}

	newMessage, err := c.service.Regenerate(r.Context(), chatcompletion.RegenerateInput{
		OwnerID:   userID,
		MessageID: payload.MessageID,
		Secrets:   sessionTokenSecrets(r),
	})
	if err != nil {
		return api.Error(err.Error()).ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"message": chatMessageToMap(newMessage),
	}).ToString()
}
