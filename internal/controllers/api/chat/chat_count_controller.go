package chat

import (
	"net/http"
	"strings"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
)

// ChatCountController counts chats owned by the authenticated user.
type ChatCountController struct {
	app app.AppInterface
}

// NewChatCountController constructs the controller.
func NewChatCountController(app app.AppInterface) *ChatCountController {
	return &ChatCountController{app: app}
}

type chatCountRequestPayload struct {
	AgentID     string `json:"agentId"`
	AgentID2    string `json:"agent_id"`
	IncludeSoft bool   `json:"include_soft_deleted"`
}

// Handler handles POST /api/chat-count.
func (c *ChatCountController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatCountRequestPayload{}
	decodeJSONBody(r, &payload)

	agentID := strings.TrimSpace(payload.AgentID)
	if agentID == "" {
		agentID = strings.TrimSpace(payload.AgentID2)
	}

	total, err := c.app.GetAgentStore().ChatCount(r.Context(), agentstore.ChatQuery{
		OwnerID:            userID,
		AgentID:            agentID,
		IncludeSoftDeleted: payload.IncludeSoft,
	})
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to count chats").ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"total": total,
	}).ToString()
}
