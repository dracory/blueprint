package prompt

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/app"
	"project/internal/testutils"
	"project/pkg/agentstore"

	"github.com/dracory/api"
	"github.com/dracory/rtr"
	"github.com/dracory/userstore"
)

type promptAPIResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"`
}

func setupPromptTestApp() app.AppInterface {
	return testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
}

func seedPromptAuthToken(t *testing.T, application app.AppInterface) string {
	t.Helper()
	user, err := testutils.SeedCompletedUser(application.GetUserStore(), "prompt-user")
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	session, err := testutils.SeedSession(
		application.GetSessionStore(),
		httptest.NewRequest(http.MethodGet, "/", nil),
		user,
		3600,
	)
	if err != nil {
		t.Fatalf("seed session: %v", err)
	}
	return session.GetKey()
}

func promptRouter(application app.AppInterface) http.Handler {
	router := rtr.NewRouter()
	for _, route := range Routes(application) {
		router.AddRoute(route)
	}
	return router
}

func callPromptEndpoint(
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
	promptRouter(application).ServeHTTP(res, req)
	return res
}

func decodePromptResponse(t *testing.T, body string) promptAPIResponse {
	t.Helper()
	response := promptAPIResponse{}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("response is not JSON: %v; body: %s", err, body)
	}
	return response
}

func promptFromResponse(t *testing.T, response promptAPIResponse) map[string]any {
	t.Helper()
	promptMap, ok := response.Data["prompt"].(map[string]any)
	if !ok {
		t.Fatalf("prompt missing from response data: %#v", response.Data)
	}
	return promptMap
}

func TestRoutes(t *testing.T) {
	application := setupPromptTestApp()
	routes := Routes(application)
	if len(routes) != 4 {
		t.Fatalf("len(Routes) = %d, want 4", len(routes))
	}

	tests := []struct {
		name string
		path string
	}{
		{name: "API > Prompt List", path: "/api/prompt-list"},
		{name: "API > Prompt Create", path: "/api/prompt-create"},
		{name: "API > Prompt Update", path: "/api/prompt-update"},
		{name: "API > Prompt Soft Delete", path: "/api/prompt-soft-delete"},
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

func TestPromptEndpointsRequireAuthentication(t *testing.T) {
	application := setupPromptTestApp()
	tests := []struct{ path string }{
		{path: "/api/prompt-create"},
		{path: "/api/prompt-list"},
		{path: "/api/prompt-update"},
		{path: "/api/prompt-soft-delete"},
	}

	expected := api.Error("Authorization token required").ToString()
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			res := callPromptEndpoint(application, tc.path, "", `{}`)
			if res.Body.String() != expected {
				t.Errorf("body = %q, want %q", res.Body.String(), expected)
			}
		})
	}
}

func TestPromptControllerValidation(t *testing.T) {
	tests := []struct {
		name            string
		path            string
		body            string
		expectedMessage string
	}{
		{name: "create invalid json", path: "/api/prompt-create", body: `{invalid`, expectedMessage: "name is required"},
		{name: "create missing name", path: "/api/prompt-create", body: `{}`, expectedMessage: "name is required"},
		{name: "update missing id", path: "/api/prompt-update", body: `{}`, expectedMessage: "prompt id is required"},
		{name: "delete missing id", path: "/api/prompt-soft-delete", body: `{}`, expectedMessage: "prompt id is required"},
		{name: "update missing row", path: "/api/prompt-update", body: `{"id":"missing"}`, expectedMessage: "prompt not found"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupPromptTestApp()
			token := seedPromptAuthToken(t, application)
			res := callPromptEndpoint(application, tc.path, token, tc.body)
			response := decodePromptResponse(t, res.Body.String())
			if response.Status != "error" || response.Message != tc.expectedMessage {
				t.Errorf("response = (%q, %q), want error %q",
					response.Status, response.Message, tc.expectedMessage)
			}
		})
	}
}

func TestPromptControllersAgentStoreRequired(t *testing.T) {
	application := setupPromptTestApp()
	application.SetAgentStore(nil)
	controllers := []struct {
		name    string
		handler func(http.ResponseWriter, *http.Request) string
	}{
		{name: "create", handler: NewPromptCreateController(application).Handler},
		{name: "list", handler: NewPromptListController(application).Handler},
		{name: "update", handler: NewPromptUpdateController(application).Handler},
		{name: "soft delete", handler: NewPromptSoftDeleteController(application).Handler},
	}

	expected := api.Error("agent store is required").ToString()
	for _, tc := range controllers {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
			if out := tc.handler(httptest.NewRecorder(), req); out != expected {
				t.Errorf("body = %q, want %q", out, expected)
			}
		})
	}
}

func TestPromptLifecycleContentHistoryAndSoftDelete(t *testing.T) {
	application := setupPromptTestApp()
	token := seedPromptAuthToken(t, application)

	createPayload, _ := json.Marshal(map[string]any{
		"name":    "System prompt",
		"content": "  be concise  ",
	})
	createRes := callPromptEndpoint(application, "/api/prompt-create", token, string(createPayload))
	createResponse := decodePromptResponse(t, createRes.Body.String())
	if createResponse.Status != "success" {
		t.Fatalf("create failed: %s", createRes.Body.String())
	}
	created := promptFromResponse(t, createResponse)
	if created["name"] != "System prompt" || created["content"] != "be concise" {
		t.Errorf("created prompt did not round-trip trimmed v1 content: %#v", created)
	}
	if created["created_at"] == "" || created["updated_at"] == "" {
		t.Errorf("timestamps missing: %#v", created)
	}
	promptID, _ := created["id"].(string)
	if promptID == "" {
		t.Fatal("created prompt ID is empty")
	}

	updatePayload, _ := json.Marshal(map[string]any{
		"id":      promptID,
		"name":    "System prompt v2",
		"content": "be detailed",
	})
	updateRes := callPromptEndpoint(application, "/api/prompt-update", token, string(updatePayload))
	updateResponse := decodePromptResponse(t, updateRes.Body.String())
	if updateResponse.Status != "success" {
		t.Fatalf("update failed: %s", updateRes.Body.String())
	}
	updated := promptFromResponse(t, updateResponse)
	if updated["name"] != "System prompt v2" || updated["content"] != "be detailed" {
		t.Errorf("updated prompt fields did not round-trip: %#v", updated)
	}
	history, ok := updated["history"].([]any)
	if !ok || len(history) != 1 {
		t.Fatalf("history = %#v, want one prior version", updated["history"])
	}
	firstVersion, ok := history[0].(map[string]any)
	if !ok || firstVersion["content"] != "be concise" || firstVersion["created_at"] == "" {
		t.Errorf("unexpected first history version: %#v", history[0])
	}

	listResponse := decodePromptResponse(
		t,
		callPromptEndpoint(application, "/api/prompt-list", token, `{}`).Body.String(),
	)
	if listResponse.Data["total"] != float64(1) {
		t.Errorf("list total = %v, want 1", listResponse.Data["total"])
	}
	items, ok := listResponse.Data["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("list items = %#v, want one item", listResponse.Data["items"])
	}
	listed, ok := items[0].(map[string]any)
	if !ok || listed["content"] != "be detailed" {
		t.Fatalf("listed prompt did not round-trip: %#v", items[0])
	}
	persistedHistory, ok := listed["history"].([]any)
	if !ok || len(persistedHistory) != 1 {
		t.Fatalf("persisted history = %#v, want one prior version", listed["history"])
	}
	persistedVersion, _ := persistedHistory[0].(map[string]any)
	if persistedVersion["content"] != "be concise" {
		t.Errorf("persisted history content = %#v, want original", persistedVersion["content"])
	}

	deleteBody, _ := json.Marshal(map[string]string{"id": promptID})
	deleteRes := callPromptEndpoint(application, "/api/prompt-soft-delete", token, string(deleteBody))
	if response := decodePromptResponse(t, deleteRes.Body.String()); response.Status != "success" {
		t.Fatalf("soft delete failed: %s", deleteRes.Body.String())
	}
	listAfterDelete := decodePromptResponse(
		t,
		callPromptEndpoint(application, "/api/prompt-list", token, `{}`).Body.String(),
	)
	if listAfterDelete.Data["total"] != float64(0) {
		t.Errorf("list total after soft delete = %v, want 0", listAfterDelete.Data["total"])
	}
}

func seedPromptUserToken(t *testing.T, application app.AppInterface, userID string, administrator bool) string {
	t.Helper()
	user, err := testutils.SeedCompletedUser(application.GetUserStore(), userID)
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if administrator {
		user.SetRole(userstore.USER_ROLE_ADMINISTRATOR)
		if err := application.GetUserStore().UserUpdate(context.Background(), user); err != nil {
			t.Fatalf("promote user: %v", err)
		}
	}
	session, err := testutils.SeedSession(
		application.GetSessionStore(),
		httptest.NewRequest(http.MethodGet, "/", nil),
		user,
		3600,
	)
	if err != nil {
		t.Fatalf("seed session: %v", err)
	}
	return session.GetKey()
}

func TestPromptOwnershipVisibilityAndMutationGuards(t *testing.T) {
	application := setupPromptTestApp()
	ownerToken := seedPromptUserToken(t, application, "prompt-owner", false)
	otherToken := seedPromptUserToken(t, application, "prompt-other", false)
	adminToken := seedPromptUserToken(t, application, "prompt-admin", true)

	denied := decodePromptResponse(t, callPromptEndpoint(application, "/api/prompt-create", ownerToken,
		`{"name":"Not global","is_global":true}`).Body.String())
	if denied.Status != "unauthorized" || denied.Message != "admin is required" {
		t.Errorf("ordinary global create = (%q,%q), want admin required", denied.Status, denied.Message)
	}

	createRes := callPromptEndpoint(application, "/api/prompt-create", ownerToken,
		`{"name":"Private prompt","content":"private"}`)
	created := promptFromResponse(t, decodePromptResponse(t, createRes.Body.String()))
	if created["owner_id"] != "prompt-owner" || created["is_global"] != false ||
		created["can_update"] != true || created["can_delete"] != true {
		t.Errorf("unexpected private create response: %#v", created)
	}
	privateID := created["id"].(string)

	global := agentstore.NewPrompt()
	global.SetName("Global prompt")
	global.SetOwnerID("prompt-admin")
	global.SetIsGlobal(true)
	if err := application.GetAgentStore().PromptCreate(t.Context(), global); err != nil {
		t.Fatalf("create global fixture: %v", err)
	}

	otherList := decodePromptResponse(t, callPromptEndpoint(application, "/api/prompt-list", otherToken, `{}`).Body.String())
	items := otherList.Data["items"].([]any)
	if otherList.Data["total"] != float64(1) || len(items) != 1 {
		t.Fatalf("ordinary user visible list = %#v, want only the global prompt", otherList.Data)
	}
	globalMap := items[0].(map[string]any)
	if globalMap["id"] != global.GetID() || globalMap["can_update"] != false || globalMap["can_delete"] != false {
		t.Errorf("ordinary user global permissions = %#v", globalMap)
	}

	body := `{"id":"` + privateID + `","name":"stolen"}`
	response := decodePromptResponse(t, callPromptEndpoint(application, "/api/prompt-update", otherToken, body).Body.String())
	if response.Status != "error" || response.Message != "prompt not found" {
		t.Errorf("cross-user update = (%q,%q), want prompt not found", response.Status, response.Message)
	}
	body = `{"id":"` + global.GetID() + `","name":"stolen"}`
	response = decodePromptResponse(t, callPromptEndpoint(application, "/api/prompt-update", otherToken, body).Body.String())
	if response.Status != "unauthorized" || response.Message != "admin is required" {
		t.Errorf("ordinary global update = (%q,%q), want admin required", response.Status, response.Message)
	}
	response = decodePromptResponse(t, callPromptEndpoint(application, "/api/prompt-soft-delete", otherToken, body).Body.String())
	if response.Status != "unauthorized" || response.Message != "admin is required" {
		t.Errorf("ordinary global delete = (%q,%q), want admin required", response.Status, response.Message)
	}

	body = `{"id":"` + global.GetID() + `","name":"admin updated","content":"updated"}`
	response = decodePromptResponse(t, callPromptEndpoint(application, "/api/prompt-update", adminToken, body).Body.String())
	if response.Status != "success" {
		t.Errorf("admin global update failed: %#v", response)
	}
}
