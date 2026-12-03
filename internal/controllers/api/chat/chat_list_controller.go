package chat

import (
	"net/http"
	"strings"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
)

// ChatListController lists chats owned by the authenticated user.
type ChatListController struct {
	app app.AppInterface
}

// NewChatListController constructs the controller.
func NewChatListController(app app.AppInterface) *ChatListController {
	return &ChatListController{app: app}
}

type chatListRequestPayload struct {
	AgentID     string `json:"agentId"`
	AgentID2    string `json:"agent_id"`
	Limit       int    `json:"limit"`
	Offset      int    `json:"offset"`
	IncludeSoft bool   `json:"include_soft_deleted"`
	OrderBy     string `json:"order_by"`
}

// Handler handles POST /api/chat-list.
func (c *ChatListController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatListRequestPayload{}
	decodeJSONBody(r, &payload)

	agentID := strings.TrimSpace(payload.AgentID)
	if agentID == "" {
		agentID = strings.TrimSpace(payload.AgentID2)
	}

	q := agentstore.ChatQuery{
		OwnerID:            userID,
		AgentID:            agentID,
		IncludeSoftDeleted: payload.IncludeSoft,
		Limit:              payload.Limit,
		Offset:             payload.Offset,
		OrderBy:            strings.TrimSpace(payload.OrderBy),
	}

	chats, total, err := c.app.GetAgentStore().ChatList(r.Context(), q)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to list chats").ToString()
	}

	items := make([]map[string]any, 0, len(chats))
	for _, ch := range chats {
		if ch == nil {
			continue
		}
		items = append(items, chatToMap(ch))
	}

	return api.SuccessWithData("success", map[string]any{
		"items": items,
		"total": total,
	}).ToString()
}
