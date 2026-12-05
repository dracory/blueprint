package chat

import (
	"encoding/json"
	"testing"

	"project/pkg/agentstore"
)

func TestChatCreateAndUpdateRejectSoftDeletedPersona(t *testing.T) {
	tests := []struct {
		name    string
		global  bool
		ownerID string
	}{
		{name: "private persona", global: false, ownerID: "chat-softdelete-user"},
		{name: "global persona", global: true, ownerID: "admin-user"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupChatTestApp()
			user := seedChatUser(t, application, "chat-softdelete-user")

			persona := agentstore.NewPersona()
			persona.SetName("Soft-deleted persona")
			persona.SetStatus(agentstore.STATUS_ACTIVE)
			persona.SetOwnerID(tc.ownerID)
			persona.SetIsGlobal(tc.global)
			if err := application.GetAgentStore().PersonaCreate(t.Context(), persona); err != nil {
				t.Fatalf("create persona fixture: %v", err)
			}

			chat := seedChatFixture(t, application, user.id, "Owned chat")
			if err := application.GetAgentStore().PersonaSoftDeleteByID(t.Context(), persona.GetID()); err != nil {
				t.Fatalf("soft-delete persona fixture: %v", err)
			}

			createPayload, _ := json.Marshal(map[string]any{
				"title":   "Blocked chat",
				"agentId": persona.GetID(),
			})
			createResponse := decodeChatResponse(t,
				callChatEndpoint(application, "/api/chat-create", user.token, string(createPayload)).Body.String())
			if createResponse.Status != "error" || createResponse.Message != "agent not found" {
				t.Errorf("create response = (%q,%q), want agent not found",
					createResponse.Status, createResponse.Message)
			}

			updatePayload, _ := json.Marshal(map[string]any{
				"id":      chat.GetID(),
				"agentId": persona.GetID(),
			})
			updateResponse := decodeChatResponse(t,
				callChatEndpoint(application, "/api/chat-update", user.token, string(updatePayload)).Body.String())
			if updateResponse.Status != "error" || updateResponse.Message != "agent not found" {
				t.Errorf("update response = (%q,%q), want agent not found",
					updateResponse.Status, updateResponse.Message)
			}

			reloaded, err := application.GetAgentStore().ChatFindByID(t.Context(), chat.GetID())
			if err != nil || reloaded == nil {
				t.Fatalf("reload chat fixture: %v", err)
			}
			if reloaded.GetAgentID() == persona.GetID() {
				t.Error("soft-deleted persona was assigned to the chat")
			}
		})
	}
}
