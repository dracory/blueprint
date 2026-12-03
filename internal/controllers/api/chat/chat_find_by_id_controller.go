package chat

import (
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
)

// ChatFindByIDController finds one owned, non-deleted chat.
type ChatFindByIDController struct {
	app app.AppInterface
}

// NewChatFindByIDController constructs the controller.
func NewChatFindByIDController(app app.AppInterface) *ChatFindByIDController {
	return &ChatFindByIDController{app: app}
}

type chatFindByIDRequestPayload struct {
	ID string `json:"id"`
}

// Handler handles POST /api/chat-find-by-id.
func (c *ChatFindByIDController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatFindByIDRequestPayload{}
	decodeJSONBody(r, &payload)
	id := strings.TrimSpace(payload.ID)
	if id == "" {
		return api.Error("id is required").ToString()
	}

	ch, err := findOwnedActiveChat(r.Context(), c.app.GetAgentStore(), userID, id)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to find chat").ToString()
	}
	if ch == nil {
		return api.Error("chat not found").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"chat": chatToMap(ch),
	}).ToString()
}
