package chat

import (
	"net/http"
	"strings"

	"project/internal/app"

	"github.com/dracory/api"
	"github.com/dromara/carbon/v2"
)

// ChatUpdateController updates an owned, non-deleted chat.
type ChatUpdateController struct {
	app app.AppInterface
}

// NewChatUpdateController constructs the controller.
func NewChatUpdateController(app app.AppInterface) *ChatUpdateController {
	return &ChatUpdateController{app: app}
}

type chatUpdateRequestPayload struct {
	ID       string `json:"id"`
	AgentID  string `json:"agent_id"`
	AgentID2 string `json:"agentId"`
	Title    string `json:"title"`
	Status   string `json:"status"`
}

// Handler handles POST /api/chat-update.
func (c *ChatUpdateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatUpdateRequestPayload{}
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

	if v := strings.TrimSpace(payload.Title); v != "" {
		ch.SetTitle(v)
	}
	if v := strings.TrimSpace(payload.Status); v != "" {
		ch.SetStatus(v)
	}
	agentID := strings.TrimSpace(payload.AgentID)
	if agentID == "" {
		agentID = strings.TrimSpace(payload.AgentID2)
	}
	if agentID != "" {
		agent, err := findUsablePersona(r.Context(), store, userID, agentID)
		if err != nil {
			c.app.GetLogger().Error(err.Error())
			return api.Error("failed to find agent").ToString()
		}
		if agent == nil {
			return api.Error("agent not found").ToString()
		}
		ch.SetAgentID(agentID)
	}

	ch.SetUpdatedAt(carbon.Now(carbon.UTC).ToDateTimeString())

	if err := store.ChatUpdate(r.Context(), ch); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to update chat").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"chat": chatToMap(ch),
	}).ToString()
}
