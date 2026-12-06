package chat

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/app"
	"project/internal/testutils"
	"project/pkg/agentstore"

	"github.com/dracory/api"
	"github.com/dracory/rtr"
)

type chatAPIResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"`
}

type chatTestUser struct {
	id    string
	token string
}

func setupChatTestApp() app.AppInterface {
	return testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
}

func seedChatUser(t *testing.T, application app.AppInterface, userID string) chatTestUser {
	t.Helper()
	_, session, err := testutils.SeedCompletedUserAndSession(
		application.GetUserStore(),
		application.GetSessionStore(),
		userID,
		httptest.NewRequest(http.MethodGet, "/", nil),
		3600,
	)
	if err != nil {
		t.Fatalf("seed user/session %s: %v", userID, err)
	}
	return chatTestUser{id: userID, token: session.GetKey()}
}

func chatRouter(application app.AppInterface) http.Handler {
	router := rtr.NewRouter()
	for _, route := range Routes(application) {
		router.AddRoute(route)
	}
	return router
}

func callChatEndpoint(
	application app.AppInterface,
	path string,
	token string,
	body string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	res := httptest.NewRecorder()
	chatRouter(application).ServeHTTP(res, req)
	return res
}

func decodeChatResponse(t *testing.T, body string) chatAPIResponse {
	t.Helper()
	response := chatAPIResponse{}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("response is not JSON: %v; body: %s", err, body)
	}
	return response
}

func requireChatSuccess(t *testing.T, response chatAPIResponse) {
	t.Helper()
	if response.Status != "success" || response.Message != "success" {
		t.Fatalf("response = (%q, %q), want success; data %#v",
			response.Status, response.Message, response.Data)
	}
}

func requireChatError(t *testing.T, response chatAPIResponse, message string) {
	t.Helper()
	if response.Status != "error" || response.Message != message {
		t.Fatalf("response = (%q, %q), want error %q", response.Status, response.Message, message)
	}
}

func responseChat(t *testing.T, response chatAPIResponse) map[string]any {
	t.Helper()
	chatMap, ok := response.Data["chat"].(map[string]any)
	if !ok {
		t.Fatalf("chat missing from response data: %#v", response.Data)
	}
	return chatMap
}

func responseMessage(t *testing.T, response chatAPIResponse) map[string]any {
	t.Helper()
	messageMap, ok := response.Data["message"].(map[string]any)
	if !ok {
		t.Fatalf("message missing from response data: %#v", response.Data)
	}
	return messageMap
}

func responseItems(t *testing.T, response chatAPIResponse) []any {
	t.Helper()
	items, ok := response.Data["items"].([]any)
	if !ok {
		t.Fatalf("items missing from response data: %#v", response.Data)
	}
	return items
}

func seedPersonaFixture(t *testing.T, application app.AppInterface, openingMessage string) string {
	t.Helper()
	persona := agentstore.NewPersona()
	persona.SetName("Chat persona")
	persona.SetStatus(agentstore.STATUS_ACTIVE)
	persona.SetOpeningMessage(openingMessage)
	persona.SetIsGlobal(true)
	if err := application.GetAgentStore().PersonaCreate(t.Context(), persona); err != nil {
		t.Fatalf("create persona fixture: %v", err)
	}
	return persona.GetID()
}

func seedChatFixture(
	t *testing.T,
	application app.AppInterface,
	ownerID string,
	title string,
) agentstore.ChatInterface {
	t.Helper()
	chat := agentstore.NewChat()
	chat.SetOwnerID(ownerID)
	chat.SetAgentID("persona-fixture")
	chat.SetTitle(title)
	chat.SetStatus(agentstore.STATUS_ACTIVE)
	if err := application.GetAgentStore().ChatCreate(t.Context(), chat); err != nil {
		t.Fatalf("create chat fixture: %v", err)
	}
	return chat
}

func seedMessageFixture(
	t *testing.T,
	application app.AppInterface,
	chatID string,
	ownerID string,
	role string,
	content string,
	createdAt string,
) agentstore.ChatMessageInterface {
	t.Helper()
	message := agentstore.NewChatMessage()
	message.SetChatID(chatID)
	message.SetOwnerID(ownerID)
	message.SetRole(role)
	message.SetContent(content)
	message.SetStatus(agentstore.STATUS_ACTIVE)
	message.SetCreatedAt(createdAt)
	message.SetUpdatedAt(createdAt)
	if err := application.GetAgentStore().ChatMessageCreate(t.Context(), message); err != nil {
		t.Fatalf("create message fixture: %v", err)
	}
	return message
}

func TestRoutes(t *testing.T) {
	application := setupChatTestApp()
	routes := Routes(application)
	if len(routes) != 12 {
		t.Fatalf("len(Routes) = %d, want 12", len(routes))
	}

	tests := []struct {
		name string
		path string
	}{
		{name: "API > Chat Count", path: "/api/chat-count"},
		{name: "API > Chat List", path: "/api/chat-list"},
		{name: "API > Chat Find By ID", path: "/api/chat-find-by-id"},
		{name: "API > Chat Create", path: "/api/chat-create"},
		{name: "API > Chat Update", path: "/api/chat-update"},
		{name: "API > Chat Soft Delete", path: "/api/chat-soft-delete"},
		{name: "API > Chat Message List", path: "/api/chat-message-list"},
		{name: "API > Chat Message Create", path: "/api/chat-message-create"},
		{name: "API > Chat Message Update", path: "/api/chat-message-update"},
		{name: "API > Chat Message Soft Delete", path: "/api/chat-message-soft-delete"},
		{name: "API > Chat Completion", path: "/api/chat-completion"},
		{name: "API > Chat Message Regenerate", path: "/api/chat-message-regenerate"},
	}
	for i, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			route := routes[i]
			if route.GetName() != tc.name || route.GetPath() != tc.path ||
				route.GetMethod() != http.MethodPost || len(route.GetBeforeMiddlewares()) != 1 {
				t.Errorf("route = (%q, %q, %q, %d middlewares), want protected POST %s",
					route.GetName(), route.GetPath(), route.GetMethod(),
					len(route.GetBeforeMiddlewares()), tc.path)
			}
		})
	}
}

func TestChatEndpointsRequireAuthentication(t *testing.T) {
	application := setupChatTestApp()
	tests := []struct{ path string }{
		{path: "/api/chat-create"},
		{path: "/api/chat-list"},
		{path: "/api/chat-count"},
		{path: "/api/chat-find-by-id"},
		{path: "/api/chat-update"},
		{path: "/api/chat-soft-delete"},
		{path: "/api/chat-message-create"},
		{path: "/api/chat-message-list"},
		{path: "/api/chat-message-update"},
		{path: "/api/chat-message-soft-delete"},
	}

	expected := api.Error("Authorization token required").ToString()
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			res := callChatEndpoint(application, tc.path, "", `{}`)
			if res.Body.String() != expected {
				t.Errorf("body = %q, want %q", res.Body.String(), expected)
			}
		})
	}
}

func TestChatLifecycleOwnershipAndSoftDelete(t *testing.T) {
	application := setupChatTestApp()
	userA := seedChatUser(t, application, "chat-user-a")
	userB := seedChatUser(t, application, "chat-user-b")
	personaID := seedPersonaFixture(t, application, "Hello from the persona")

	createBody := fmt.Sprintf(`{"title":"  First chat  ","agentId":%q,"status":"active"}`, personaID)
	res := callChatEndpoint(application, "/api/chat-create", userA.token, createBody)
	createResponse := decodeChatResponse(t, res.Body.String())
	requireChatSuccess(t, createResponse)
	chatMap := responseChat(t, createResponse)
	chatID, _ := chatMap["id"].(string)
	if chatID == "" {
		t.Fatal("created chat id is empty")
	}
	if chatMap["owner_id"] != userA.id || chatMap["agent_id"] != personaID ||
		chatMap["title"] != "First chat" || chatMap["status"] != agentstore.STATUS_ACTIVE ||
		chatMap["is_soft_deleted"] != false {
		t.Errorf("created chat fields = %#v", chatMap)
	}

	messagesRes := callChatEndpoint(application, "/api/chat-message-list", userA.token,
		fmt.Sprintf(`{"chat_id":%q}`, chatID))
	messagesResponse := decodeChatResponse(t, messagesRes.Body.String())
	requireChatSuccess(t, messagesResponse)
	openingItems := responseItems(t, messagesResponse)
	if len(openingItems) != 1 {
		t.Fatalf("opening message count = %d, want 1", len(openingItems))
	}
	opening, _ := openingItems[0].(map[string]any)
	if opening["role"] != messageRoleAssistant || opening["content"] != "Hello from the persona" ||
		opening["owner_id"] != userA.id {
		t.Errorf("opening message = %#v", opening)
	}

	for _, tc := range []struct {
		name string
		path string
		body string
	}{
		{name: "list", path: "/api/chat-list", body: `{}`},
		{name: "count", path: "/api/chat-count", body: `{}`},
	} {
		t.Run(tc.name+" scoped to owner", func(t *testing.T) {
			res := callChatEndpoint(application, tc.path, userA.token, tc.body)
			response := decodeChatResponse(t, res.Body.String())
			requireChatSuccess(t, response)
			if response.Data["total"] != float64(1) {
				t.Errorf("total = %#v, want 1", response.Data["total"])
			}
		})
	}

	filteredRes := callChatEndpoint(application, "/api/chat-count", userA.token,
		fmt.Sprintf(`{"agentId":%q}`, personaID))
	filteredResponse := decodeChatResponse(t, filteredRes.Body.String())
	requireChatSuccess(t, filteredResponse)
	if filteredResponse.Data["total"] != float64(1) {
		t.Errorf("filtered total = %#v, want 1", filteredResponse.Data["total"])
	}

	crossUserTests := []struct {
		name            string
		path            string
		body            string
		expectedMessage string
		expectedTotal   float64
	}{
		{name: "find", path: "/api/chat-find-by-id", body: fmt.Sprintf(`{"id":%q}`, chatID), expectedMessage: "chat not found"},
		{name: "update", path: "/api/chat-update", body: fmt.Sprintf(`{"id":%q,"title":"stolen"}`, chatID), expectedMessage: "chat not found"},
		{name: "delete", path: "/api/chat-soft-delete", body: fmt.Sprintf(`{"id":%q}`, chatID), expectedMessage: "chat not found"},
		{name: "list", path: "/api/chat-list", body: `{}`, expectedMessage: "success"},
		{name: "count", path: "/api/chat-count", body: `{}`, expectedMessage: "success"},
	}
	for _, tc := range crossUserTests {
		t.Run("user B cannot "+tc.name, func(t *testing.T) {
			res := callChatEndpoint(application, tc.path, userB.token, tc.body)
			response := decodeChatResponse(t, res.Body.String())
			if tc.expectedMessage == "success" {
				requireChatSuccess(t, response)
				if response.Data["total"] != float64(0) {
					t.Errorf("cross-user total = %#v, want 0", response.Data["total"])
				}
				return
			}
			requireChatError(t, response, tc.expectedMessage)
		})
	}

	updatedPersona := agentstore.NewPersona()
	updatedPersona.SetID("persona-updated")
	updatedPersona.SetName("Updated persona")
	updatedPersona.SetIsGlobal(true)
	if err := application.GetAgentStore().PersonaCreate(t.Context(), updatedPersona); err != nil {
		t.Fatalf("create updated persona fixture: %v", err)
	}
	updateRes := callChatEndpoint(application, "/api/chat-update", userA.token,
		fmt.Sprintf(`{"id":%q,"title":"Renamed","status":"paused","agent_id":"persona-updated"}`, chatID))
	updateResponse := decodeChatResponse(t, updateRes.Body.String())
	requireChatSuccess(t, updateResponse)
	updatedChat := responseChat(t, updateResponse)
	if updatedChat["title"] != "Renamed" || updatedChat["status"] != "paused" ||
		updatedChat["agent_id"] != "persona-updated" {
		t.Errorf("updated chat = %#v", updatedChat)
	}

	findRes := callChatEndpoint(application, "/api/chat-find-by-id", userA.token,
		fmt.Sprintf(`{"id":%q}`, chatID))
	findResponse := decodeChatResponse(t, findRes.Body.String())
	requireChatSuccess(t, findResponse)
	if responseChat(t, findResponse)["title"] != "Renamed" {
		t.Errorf("persisted chat = %#v", responseChat(t, findResponse))
	}

	deleteRes := callChatEndpoint(application, "/api/chat-soft-delete", userA.token,
		fmt.Sprintf(`{"id":%q}`, chatID))
	deleteResponse := decodeChatResponse(t, deleteRes.Body.String())
	requireChatSuccess(t, deleteResponse)
	if deleteResponse.Data["id"] != chatID {
		t.Errorf("delete id = %#v, want %q", deleteResponse.Data["id"], chatID)
	}

	findDeletedRes := callChatEndpoint(application, "/api/chat-find-by-id", userA.token,
		fmt.Sprintf(`{"id":%q}`, chatID))
	requireChatError(t, decodeChatResponse(t, findDeletedRes.Body.String()), "chat not found")

	for _, tc := range []struct {
		name          string
		body          string
		expectedTotal float64
		expectedItems int
	}{
		{name: "ordinary list excludes soft-deleted", body: `{}`, expectedTotal: 0, expectedItems: 0},
		{name: "included soft-deleted count is correct", body: `{"include_soft_deleted":true}`, expectedTotal: 1, expectedItems: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := callChatEndpoint(application, "/api/chat-list", userA.token, tc.body)
			response := decodeChatResponse(t, res.Body.String())
			requireChatSuccess(t, response)
			if response.Data["total"] != tc.expectedTotal || len(responseItems(t, response)) != tc.expectedItems {
				t.Errorf("total/items = %#v/%d, want %#v/%d",
					response.Data["total"], len(responseItems(t, response)), tc.expectedTotal, tc.expectedItems)
			}
			if tc.expectedItems == 1 && len(responseItems(t, response)) == 1 {
				item, _ := responseItems(t, response)[0].(map[string]any)
				if item["is_soft_deleted"] != true {
					t.Errorf("included soft-deleted chat = %#v, want is_soft_deleted true", item)
				}
			}
			countRes := callChatEndpoint(application, "/api/chat-count", userA.token, tc.body)
			countResponse := decodeChatResponse(t, countRes.Body.String())
			requireChatSuccess(t, countResponse)
			if countResponse.Data["total"] != tc.expectedTotal {
				t.Errorf("count total = %#v, want %#v", countResponse.Data["total"], tc.expectedTotal)
			}
		})
	}
}

func TestChatMessageCreateValidation(t *testing.T) {
	tests := []struct {
		name            string
		body            func(chatID string) string
		expectedMessage string
	}{
		{name: "chat id required", body: func(chatID string) string { return `{}` }, expectedMessage: "chat_id is required"},
		{name: "missing chat", body: func(chatID string) string { return `{"chat_id":"missing"}` }, expectedMessage: "chat not found"},
		{name: "message required", body: func(chatID string) string {
			return fmt.Sprintf(`{"chat_id":%q}`, chatID)
		}, expectedMessage: "message is required"},
		{name: "role required", body: func(chatID string) string {
			return fmt.Sprintf(`{"chat_id":%q,"message":{"content":"hello"}}`, chatID)
		}, expectedMessage: "role is required"},
		{name: "role invalid", body: func(chatID string) string {
			return fmt.Sprintf(`{"chat_id":%q,"message":{"role":"owner","content":"hello"}}`, chatID)
		}, expectedMessage: "role is invalid"},
		{name: "content required", body: func(chatID string) string {
			return fmt.Sprintf(`{"chat_id":%q,"message":{"role":"user","content":"  "}}`, chatID)
		}, expectedMessage: "content is required"},
		{name: "metadata object required", body: func(chatID string) string {
			return fmt.Sprintf(`{"chat_id":%q,"message":{"role":"user","content":"hello","metadata":"bad"}}`, chatID)
		}, expectedMessage: "metadata must be an object"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupChatTestApp()
			user := seedChatUser(t, application, "message-validation-user")
			chat := seedChatFixture(t, application, user.id, "Validation chat")
			res := callChatEndpoint(application, "/api/chat-message-create", user.token, tc.body(chat.GetID()))
			requireChatError(t, decodeChatResponse(t, res.Body.String()), tc.expectedMessage)
		})
	}
}

func TestChatMessageLifecycleOrderingMetadataAndOwnership(t *testing.T) {
	application := setupChatTestApp()
	userA := seedChatUser(t, application, "message-user-a")
	userB := seedChatUser(t, application, "message-user-b")
	chatA := seedChatFixture(t, application, userA.id, "A chat")
	chatB := seedChatFixture(t, application, userB.id, "B chat")

	createRes := callChatEndpoint(application, "/api/chat-message-create", userA.token,
		fmt.Sprintf(`{"chat_id":%q,"message":{"role":"user","content":"  hello  ","status":"active","metadata":{"origin":"create","nested":{"enabled":true}}}}`, chatA.GetID()))
	createResponse := decodeChatResponse(t, createRes.Body.String())
	requireChatSuccess(t, createResponse)
	createdMessage := responseMessage(t, createResponse)
	createdMessageID, _ := createdMessage["id"].(string)
	if createdMessageID == "" || createdMessage["chat_id"] != chatA.GetID() ||
		createdMessage["owner_id"] != userA.id || createdMessage["role"] != "user" ||
		createdMessage["content"] != "hello" || createdMessage["status"] != agentstore.STATUS_ACTIVE {
		t.Errorf("created message = %#v", createdMessage)
	}
	metadata, _ := createdMessage["metadata"].(map[string]any)
	if metadata["origin"] != "create" {
		t.Errorf("created metadata = %#v", metadata)
	}
	nested, _ := metadata["nested"].(map[string]any)
	if nested["enabled"] != true {
		t.Errorf("nested metadata = %#v", nested)
	}

	persistedCreated, err := application.GetAgentStore().ChatMessageFindByID(t.Context(), createdMessageID)
	if err != nil || persistedCreated == nil {
		t.Fatalf("find persisted created message: %v, nil=%v", err, persistedCreated == nil)
	}
	if persistedCreated.GetMetadata()["origin"] != "create" {
		t.Errorf("persisted metadata = %#v", persistedCreated.GetMetadata())
	}

	first := seedMessageFixture(t, application, chatA.GetID(), userA.id,
		"user", "first", "2020-01-01 00:00:01")
	second := seedMessageFixture(t, application, chatA.GetID(), userA.id,
		"assistant", "second", "2020-01-01 00:00:02")
	deleted := seedMessageFixture(t, application, chatA.GetID(), userA.id,
		"assistant", "deleted", "2020-01-01 00:00:03")
	deleted.SetSoftDeletedAt("2000-01-01 00:00:00")
	if err := application.GetAgentStore().ChatMessageUpdate(t.Context(), deleted); err != nil {
		t.Fatalf("soft-delete message fixture: %v", err)
	}

	listRes := callChatEndpoint(application, "/api/chat-message-list", userA.token,
		fmt.Sprintf(`{"chatId":%q}`, chatA.GetID()))
	listResponse := decodeChatResponse(t, listRes.Body.String())
	requireChatSuccess(t, listResponse)
	if listResponse.Data["total"] != float64(3) {
		t.Errorf("ordinary message total = %#v, want 3", listResponse.Data["total"])
	}
	items := responseItems(t, listResponse)
	if len(items) != 3 {
		t.Fatalf("ordinary message item count = %d, want 3", len(items))
	}
	gotOrder := make([]string, 0, len(items))
	for _, item := range items {
		itemMap, _ := item.(map[string]any)
		gotOrder = append(gotOrder, itemMap["content"].(string))
	}
	wantPrefix := []string{"first", "second"}
	if gotOrder[0] != wantPrefix[0] || gotOrder[1] != wantPrefix[1] {
		t.Errorf("message ordering = %#v, want first two %v", gotOrder, wantPrefix)
	}

	includedRes := callChatEndpoint(application, "/api/chat-message-list", userA.token,
		fmt.Sprintf(`{"chat_id":%q,"include_soft_deleted":true}`, chatA.GetID()))
	includedResponse := decodeChatResponse(t, includedRes.Body.String())
	requireChatSuccess(t, includedResponse)
	if includedResponse.Data["total"] != float64(4) || len(responseItems(t, includedResponse)) != 4 {
		t.Errorf("include-soft total/items = %#v/%d, want 4/4",
			includedResponse.Data["total"], len(responseItems(t, includedResponse)))
	}
	for _, item := range responseItems(t, includedResponse) {
		itemMap, _ := item.(map[string]any)
		if itemMap["content"] == "deleted" && itemMap["is_soft_deleted"] != true {
			t.Errorf("included soft-deleted message = %#v, want is_soft_deleted true", itemMap)
		}
	}

	updateBody := fmt.Sprintf(`{"chat_id":%q,"message":{"id":%q,"role":"assistant","content":"updated","status":"active","metadata":{"extra":"yes"},"model_id":"model-1","model_name":"Model One"}}`, chatA.GetID(), first.GetID())
	updateRes := callChatEndpoint(application, "/api/chat-message-update", userA.token, updateBody)
	updateResponse := decodeChatResponse(t, updateRes.Body.String())
	requireChatSuccess(t, updateResponse)
	updated := responseMessage(t, updateResponse)
	if updated["role"] != "assistant" || updated["content"] != "updated" {
		t.Errorf("updated message = %#v", updated)
	}
	updatedMetadata, _ := updated["metadata"].(map[string]any)
	if updatedMetadata["extra"] != "yes" || updatedMetadata["model_id"] != "model-1" ||
		updatedMetadata["model_name"] != "Model One" {
		t.Errorf("updated metadata = %#v", updatedMetadata)
	}
	persistedUpdated, err := application.GetAgentStore().ChatMessageFindByID(t.Context(), first.GetID())
	if err != nil || persistedUpdated == nil {
		t.Fatalf("find persisted updated message: %v, nil=%v", err, persistedUpdated == nil)
	}
	if persistedUpdated.GetMetadata()["extra"] != "yes" {
		t.Errorf("persisted updated metadata = %#v", persistedUpdated.GetMetadata())
	}

	crossUserTests := []struct {
		name string
		path string
		body string
	}{
		{name: "create in user A chat", path: "/api/chat-message-create", body: fmt.Sprintf(`{"chat_id":%q,"message":{"role":"user","content":"bad"}}`, chatA.GetID())},
		{name: "list user A chat", path: "/api/chat-message-list", body: fmt.Sprintf(`{"chat_id":%q}`, chatA.GetID())},
		{name: "update user A message", path: "/api/chat-message-update", body: fmt.Sprintf(`{"chat_id":%q,"message":{"id":%q,"content":"bad"}}`, chatA.GetID(), first.GetID())},
		{name: "delete user A message", path: "/api/chat-message-soft-delete", body: fmt.Sprintf(`{"chat_id":%q,"id":%q}`, chatA.GetID(), first.GetID())},
	}
	for _, tc := range crossUserTests {
		t.Run("user B cannot "+tc.name, func(t *testing.T) {
			res := callChatEndpoint(application, tc.path, userB.token, tc.body)
			requireChatError(t, decodeChatResponse(t, res.Body.String()), "chat not found")
		})
	}

	userAOnBRes := callChatEndpoint(application, "/api/chat-message-list", userA.token,
		fmt.Sprintf(`{"chat_id":%q}`, chatB.GetID()))
	requireChatError(t, decodeChatResponse(t, userAOnBRes.Body.String()), "chat not found")
	userACreateOnBRes := callChatEndpoint(application, "/api/chat-message-create", userA.token,
		fmt.Sprintf(`{"chat_id":%q,"message":{"role":"user","content":"bad"}}`, chatB.GetID()))
	requireChatError(t, decodeChatResponse(t, userACreateOnBRes.Body.String()), "chat not found")

	foreignMessage := seedMessageFixture(t, application, chatB.GetID(), userB.id,
		"user", "foreign", "2020-01-01 00:00:01")
	for _, tc := range []struct {
		name string
		path string
		body string
	}{
		{name: "update", path: "/api/chat-message-update", body: fmt.Sprintf(`{"chat_id":%q,"message":{"id":%q,"content":"bad"}}`, chatA.GetID(), foreignMessage.GetID())},
		{name: "delete", path: "/api/chat-message-soft-delete", body: fmt.Sprintf(`{"chat_id":%q,"id":%q}`, chatA.GetID(), foreignMessage.GetID())},
	} {
		t.Run("user A cannot "+tc.name+" user B message by ID", func(t *testing.T) {
			res := callChatEndpoint(application, tc.path, userA.token, tc.body)
			requireChatError(t, decodeChatResponse(t, res.Body.String()), "message not found")
		})
	}

	missingUpdateRes := callChatEndpoint(application, "/api/chat-message-update", userA.token,
		fmt.Sprintf(`{"chat_id":%q,"message":{"id":"missing","content":"bad"}}`, chatA.GetID()))
	requireChatError(t, decodeChatResponse(t, missingUpdateRes.Body.String()), "message not found")
	missingDeleteRes := callChatEndpoint(application, "/api/chat-message-soft-delete", userA.token,
		fmt.Sprintf(`{"chat_id":%q,"id":"missing"}`, chatA.GetID()))
	requireChatError(t, decodeChatResponse(t, missingDeleteRes.Body.String()), "message not found")

	deleteRes := callChatEndpoint(application, "/api/chat-message-soft-delete", userA.token,
		fmt.Sprintf(`{"chat_id":%q,"id":%q}`, chatA.GetID(), second.GetID()))
	deleteResponse := decodeChatResponse(t, deleteRes.Body.String())
	requireChatSuccess(t, deleteResponse)
	if deleteResponse.Data["id"] != second.GetID() {
		t.Errorf("deleted message id = %#v, want %q", deleteResponse.Data["id"], second.GetID())
	}

	afterDeleteRes := callChatEndpoint(application, "/api/chat-message-list", userA.token,
		fmt.Sprintf(`{"chat_id":%q}`, chatA.GetID()))
	afterDeleteResponse := decodeChatResponse(t, afterDeleteRes.Body.String())
	requireChatSuccess(t, afterDeleteResponse)
	if afterDeleteResponse.Data["total"] != float64(2) {
		t.Errorf("after-delete total = %#v, want 2", afterDeleteResponse.Data["total"])
	}
}

func TestChatMessageUpdateValidation(t *testing.T) {
	tests := []struct {
		name            string
		body            func(chatID string, messageID string) string
		expectedMessage string
	}{
		{name: "chat id required", body: func(chatID, messageID string) string { return `{}` }, expectedMessage: "chat_id is required"},
		{name: "message required", body: func(chatID, messageID string) string {
			return fmt.Sprintf(`{"chat_id":%q}`, chatID)
		}, expectedMessage: "message is required"},
		{name: "message id required", body: func(chatID, messageID string) string {
			return fmt.Sprintf(`{"chat_id":%q,"message":{}}`, chatID)
		}, expectedMessage: "message.id is required"},
		{name: "chat missing", body: func(chatID, messageID string) string {
			return fmt.Sprintf(`{"chat_id":"missing","message":{"id":%q}}`, messageID)
		}, expectedMessage: "chat not found"},
		{name: "role invalid", body: func(chatID, messageID string) string {
			return fmt.Sprintf(`{"chat_id":%q,"message":{"id":%q,"role":"owner"}}`, chatID, messageID)
		}, expectedMessage: "role is invalid"},
		{name: "content empty", body: func(chatID, messageID string) string {
			return fmt.Sprintf(`{"chat_id":%q,"message":{"id":%q,"content":"  "}}`, chatID, messageID)
		}, expectedMessage: "content is required"},
		{name: "metadata object required", body: func(chatID, messageID string) string {
			return fmt.Sprintf(`{"chat_id":%q,"message":{"id":%q,"metadata":true}}`, chatID, messageID)
		}, expectedMessage: "metadata must be an object"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupChatTestApp()
			user := seedChatUser(t, application, "update-validation-user")
			chat := seedChatFixture(t, application, user.id, "Validation chat")
			message := seedMessageFixture(t, application, chat.GetID(), user.id,
				"user", "content", "2020-01-01 00:00:01")
			res := callChatEndpoint(application, "/api/chat-message-update", user.token,
				tc.body(chat.GetID(), message.GetID()))
			requireChatError(t, decodeChatResponse(t, res.Body.String()), tc.expectedMessage)
		})
	}
}

func TestMessageOperationsRejectSoftDeletedChat(t *testing.T) {
	application := setupChatTestApp()
	user := seedChatUser(t, application, "deleted-chat-user")
	chat := seedChatFixture(t, application, user.id, "Deleted chat")
	message := seedMessageFixture(t, application, chat.GetID(), user.id,
		"user", "content", "2020-01-01 00:00:01")
	if err := application.GetAgentStore().ChatSoftDeleteByID(t.Context(), chat.GetID()); err != nil {
		t.Fatalf("soft-delete chat fixture: %v", err)
	}

	tests := []struct {
		path string
		body string
	}{
		{path: "/api/chat-message-create", body: fmt.Sprintf(`{"chat_id":%q,"message":{"role":"user","content":"new"}}`, chat.GetID())},
		{path: "/api/chat-message-list", body: fmt.Sprintf(`{"chat_id":%q}`, chat.GetID())},
		{path: "/api/chat-message-update", body: fmt.Sprintf(`{"chat_id":%q,"message":{"id":%q,"content":"new"}}`, chat.GetID(), message.GetID())},
		{path: "/api/chat-message-soft-delete", body: fmt.Sprintf(`{"chat_id":%q,"id":%q}`, chat.GetID(), message.GetID())},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			res := callChatEndpoint(application, tc.path, user.token, tc.body)
			requireChatError(t, decodeChatResponse(t, res.Body.String()), "chat not found")
		})
	}
}

func TestIsSoftDeletedRecord(t *testing.T) {
	tests := []struct {
		name          string
		softDeletedAt string
		want          bool
	}{
		{name: "empty", softDeletedAt: "", want: false},
		{name: "active sentinel", softDeletedAt: agentstore.MAX_DATETIME, want: false},
		{name: "active sentinel with driver timezone", softDeletedAt: agentstore.MAX_DATETIME + " +0000 UTC", want: false},
		{name: "active sentinel RFC3339 shape", softDeletedAt: "9999-12-31T23:59:59Z", want: false},
		{name: "deleted datetime", softDeletedAt: "2020-01-01 00:00:00", want: true},
		{name: "deleted datetime with driver timezone", softDeletedAt: "2020-01-01 00:00:00 +0000 UTC", want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isSoftDeletedRecord(tc.softDeletedAt); got != tc.want {
				t.Errorf("isSoftDeletedRecord(%q) = %v, want %v", tc.softDeletedAt, got, tc.want)
			}
		})
	}
}
