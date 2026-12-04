package chat

import (
	"net/http"
	"strings"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
	"github.com/dromara/carbon/v2"
)

// ChatCreateController creates a chat owned by the authenticated user.
type ChatCreateController struct {
	app app.AppInterface
}

// NewChatCreateController constructs the controller.
func NewChatCreateController(app app.AppInterface) *ChatCreateController {
	return &ChatCreateController{app: app}
}

type chatCreateRequestPayload struct {
	AgentID  string `json:"agent_id"`
	AgentID2 string `json:"agentId"`
	Title    string `json:"title"`
	Status   string `json:"status"`
}

// Handler handles POST /api/chat-create.
func (c *ChatCreateController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatCreateRequestPayload{}
	decodeJSONBody(r, &payload)

	agentID := strings.TrimSpace(payload.AgentID)
	if agentID == "" {
		agentID = strings.TrimSpace(payload.AgentID2)
	}

	store := c.app.GetAgentStore()
	if agentID != "" {
		agent, err := findUsablePersona(r.Context(), store, userID, agentID)
		if err != nil {
			c.app.GetLogger().Error(err.Error())
			return api.Error("failed to find agent").ToString()
		}
		if agent == nil {
			return api.Error("agent not found").ToString()
		}
	}
	now := carbon.Now(carbon.UTC).ToDateTimeString()

	ch := agentstore.NewChat()
	ch.SetOwnerID(userID)
	ch.SetAgentID(agentID)
	ch.SetTitle(strings.TrimSpace(payload.Title))

	status := strings.TrimSpace(payload.Status)
	if status == "" {
		status = agentstore.STATUS_ACTIVE
	}
	ch.SetStatus(status)
	ch.SetCreatedAt(now)
	ch.SetUpdatedAt(now)

	if err := store.ChatCreate(r.Context(), ch); err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to create chat").ToString()
	}

	// v1 uses the external name agent_id for the persona reference. When the
	// persona exists, its opening message becomes the first assistant message.
	if agentID != "" {
		agent, err := store.PersonaFindByID(r.Context(), agentID)
		if err != nil {
			c.app.GetLogger().Error(err.Error())
			return api.Error("failed to find agent").ToString()
		}
		if agent != nil {
			openingMessage := strings.TrimSpace(agent.GetOpeningMessage())
			if openingMessage != "" {
				m := agentstore.NewChatMessage()
				m.SetChatID(ch.GetID())
				m.SetOwnerID(userID)
				m.SetRole(messageRoleAssistant)
				m.SetContent(openingMessage)
				m.SetStatus(agentstore.STATUS_ACTIVE)
				m.SetCreatedAt(now)
				m.SetUpdatedAt(now)
				if err := store.ChatMessageCreate(r.Context(), m); err != nil {
					c.app.GetLogger().Error(err.Error())
					return api.Error("failed to create opening message").ToString()
				}
			}
		}
	}

	return api.SuccessWithData("success", map[string]any{
		"chat": chatToMap(ch),
	}).ToString()
}
