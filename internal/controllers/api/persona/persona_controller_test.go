package persona

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/app"
	"project/internal/config"
	"project/internal/testutils"
	"project/pkg/agentstore"

	"github.com/dracory/api"
	"github.com/dracory/rtr"
	"github.com/dracory/userstore"
)

type personaAPIResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"`
}

func setupPersonaTestApp() app.AppInterface {
	return testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
}

func seedPersonaAuthToken(t *testing.T, application app.AppInterface) string {
	t.Helper()
	user, err := testutils.SeedCompletedUser(application.GetUserStore(), "persona-user")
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

func seedPersonaCatalog(t *testing.T, application app.AppInterface) (modelID string, promptID string) {
	t.Helper()
	store := application.GetAgentStore()

	provider := agentstore.NewProvider()
	provider.SetName("Persona provider")
	provider.SetStatus(agentstore.PROVIDER_STATUS_ACTIVE)
	if err := store.ProviderCreate(t.Context(), provider); err != nil {
		t.Fatalf("create provider fixture: %v", err)
	}

	model := agentstore.NewModel()
	model.SetName("Persona model")
	model.SetProviderID(provider.GetID())
	model.SetProviderModelKey("persona-model")
	model.SetStatus(agentstore.STATUS_ACTIVE)
	if err := store.ModelCreate(t.Context(), model); err != nil {
		t.Fatalf("create model fixture: %v", err)
	}

	prompt := agentstore.NewPrompt()
	prompt.SetName("Persona prompt")
	prompt.SetContent("be helpful")
	prompt.SetOwnerID("persona-user")
	if err := store.PromptCreate(t.Context(), prompt); err != nil {
		t.Fatalf("create prompt fixture: %v", err)
	}

	return model.GetID(), prompt.GetID()
}

func personaRouter(application app.AppInterface) http.Handler {
	router := rtr.NewRouter()
	for _, route := range Routes(application) {
		router.AddRoute(route)
	}
	return router
}

func callPersonaEndpoint(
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
	personaRouter(application).ServeHTTP(res, req)
	return res
}

func decodePersonaResponse(t *testing.T, body string) personaAPIResponse {
	t.Helper()
	response := personaAPIResponse{}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("response is not JSON: %v; body: %s", err, body)
	}
	return response
}

func personaFromResponse(t *testing.T, response personaAPIResponse) map[string]any {
	t.Helper()
	personaMap, ok := response.Data["agent"].(map[string]any)
	if !ok {
		t.Fatalf("agent missing from response data: %#v", response.Data)
	}
	return personaMap
}

func TestRoutes(t *testing.T) {
	application := setupPersonaTestApp()
	routes := Routes(application)
	if len(routes) != 6 {
		t.Fatalf("len(Routes) = %d, want 6", len(routes))
	}

	tests := []struct {
		name string
		path string
	}{
		{name: "API > Persona Count", path: "/api/persona-count"},
		{name: "API > Persona List", path: "/api/persona-list"},
		{name: "API > Persona Find By ID", path: "/api/persona-find-by-id"},
		{name: "API > Persona Create", path: "/api/persona-create"},
		{name: "API > Persona Update", path: "/api/persona-update"},
		{name: "API > Persona Soft Delete", path: "/api/persona-soft-delete"},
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

func TestPersonaEndpointsRequireAuthentication(t *testing.T) {
	application := setupPersonaTestApp()
	tests := []struct{ path string }{
		{path: "/api/persona-create"},
		{path: "/api/persona-list"},
		{path: "/api/persona-count"},
		{path: "/api/persona-find-by-id"},
		{path: "/api/persona-update"},
		{path: "/api/persona-soft-delete"},
	}

	expected := api.Error("Authorization token required").ToString()
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			res := callPersonaEndpoint(application, tc.path, "", `{}`)
			if res.Body.String() != expected {
				t.Errorf("body = %q, want %q", res.Body.String(), expected)
			}
		})
	}
}

func TestPersonaControllerValidation(t *testing.T) {
	tests := []struct {
		name            string
		body            string
		expectedMessage string
	}{
		{name: "invalid json keeps v1 missing-field behavior", body: `{invalid`, expectedMessage: "name is required"},
		{name: "missing name", body: `{}`, expectedMessage: "name is required"},
		{name: "model reference must exist", body: `{"name":"A","model_id":"missing"}`, expectedMessage: "model not found"},
		{name: "prompt reference must exist", body: `{"name":"A","prompt_id":"missing"}`, expectedMessage: "prompt not found"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupPersonaTestApp()
			req := httptest.NewRequest(http.MethodPost, "/api/persona-create", strings.NewReader(tc.body))
			user := userstore.NewUser().SetID("persona-user").SetRole(userstore.USER_ROLE_USER)
			req = req.WithContext(context.WithValue(req.Context(), config.APIAuthenticatedUserContextKey{}, user))
			out := NewPersonaCreateController(application).Handler(httptest.NewRecorder(), req)
			response := decodePersonaResponse(t, out)
			if response.Status != "error" || response.Message != tc.expectedMessage {
				t.Errorf("response = (%q, %q), want error %q",
					response.Status, response.Message, tc.expectedMessage)
			}
		})
	}
}

func TestPersonaIDValidationAndNotFound(t *testing.T) {
	tests := []struct {
		name            string
		path            string
		body            string
		expectedMessage string
	}{
		{name: "find missing id", path: "/api/persona-find-by-id", body: `{}`, expectedMessage: "id is required"},
		{name: "update missing id", path: "/api/persona-update", body: `{}`, expectedMessage: "id is required"},
		{name: "delete missing id", path: "/api/persona-soft-delete", body: `{}`, expectedMessage: "id is required"},
		{name: "find missing row", path: "/api/persona-find-by-id", body: `{"id":"missing"}`, expectedMessage: "agent not found"},
		{name: "update missing row", path: "/api/persona-update", body: `{"id":"missing"}`, expectedMessage: "agent not found"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupPersonaTestApp()
			token := seedPersonaAuthToken(t, application)
			res := callPersonaEndpoint(application, tc.path, token, tc.body)
			response := decodePersonaResponse(t, res.Body.String())
			if response.Status != "error" || response.Message != tc.expectedMessage {
				t.Errorf("response = (%q, %q), want error %q",
					response.Status, response.Message, tc.expectedMessage)
			}
		})
	}
}

func TestPersonaControllersAgentStoreRequired(t *testing.T) {
	application := setupPersonaTestApp()
	application.SetAgentStore(nil)
	controllers := []struct {
		name    string
		handler func(http.ResponseWriter, *http.Request) string
	}{
		{name: "create", handler: NewPersonaCreateController(application).Handler},
		{name: "list", handler: NewPersonaListController(application).Handler},
		{name: "count", handler: NewPersonaCountController(application).Handler},
		{name: "find", handler: NewPersonaFindByIDController(application).Handler},
		{name: "update", handler: NewPersonaUpdateController(application).Handler},
		{name: "soft delete", handler: NewPersonaSoftDeleteController(application).Handler},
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

func TestPersonaLifecycleRoundTripPaginationAndSoftDelete(t *testing.T) {
	application := setupPersonaTestApp()
	token := seedPersonaAuthToken(t, application)
	modelID, promptID := seedPersonaCatalog(t, application)

	createPayload, _ := json.Marshal(map[string]any{
		"name":            "Alpha",
		"status":          "active",
		"description":     "first persona",
		"opening_message": "hello",
		"model_id":        modelID,
		"prompt_id":       promptID,
		"mcp_server_ids":  []string{"mcp-one", "mcp-two"},
	})
	createRes := callPersonaEndpoint(application, "/api/persona-create", token, string(createPayload))
	createResponse := decodePersonaResponse(t, createRes.Body.String())
	if createResponse.Status != "success" {
		t.Fatalf("create failed: %s", createRes.Body.String())
	}
	created := personaFromResponse(t, createResponse)
	personaID, _ := created["id"].(string)
	if personaID == "" {
		t.Fatal("created persona ID is empty")
	}
	assertPersonaRoundTrip(t, created, "Alpha", "hello", modelID, promptID, []string{"mcp-one", "mcp-two"})
	if created["created_at"] == "" || created["updated_at"] == "" {
		t.Errorf("timestamps missing: %#v", created)
	}

	for _, name := range []string{"Beta", "Gamma"} {
		fixture := agentstore.NewPersona()
		fixture.SetName(name)
		fixture.SetStatus(agentstore.STATUS_DRAFT)
		fixture.SetOwnerID("persona-user")
		if err := application.GetAgentStore().PersonaCreate(t.Context(), fixture); err != nil {
			t.Fatalf("create persona fixture %s: %v", name, err)
		}
	}

	listPayload := `{"order_by":"name asc","limit":1,"offset":1}`
	listResponse := decodePersonaResponse(
		t,
		callPersonaEndpoint(application, "/api/persona-list", token, listPayload).Body.String(),
	)
	if listResponse.Data["total"] != float64(3) {
		t.Errorf("list total = %v, want 3", listResponse.Data["total"])
	}
	items, ok := listResponse.Data["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("paginated list items = %#v, want one item", listResponse.Data["items"])
	}
	if item, ok := items[0].(map[string]any); !ok || item["name"] != "Beta" {
		t.Errorf("paginated item = %#v, want Beta", items[0])
	}

	countResponse := decodePersonaResponse(
		t,
		callPersonaEndpoint(application, "/api/persona-count", token, `{"query":"Alpha"}`).Body.String(),
	)
	if countResponse.Data["total"] != float64(1) {
		t.Errorf("filtered count = %v, want 1", countResponse.Data["total"])
	}

	findBody, _ := json.Marshal(map[string]string{"id": personaID})
	found := personaFromResponse(t, decodePersonaResponse(t,
		callPersonaEndpoint(application, "/api/persona-find-by-id", token, string(findBody)).Body.String()))
	assertPersonaRoundTrip(t, found, "Alpha", "hello", modelID, promptID, []string{"mcp-one", "mcp-two"})

	updatePayload, _ := json.Marshal(map[string]any{
		"id":              personaID,
		"name":            "Alpha updated",
		"status":          "inactive",
		"description":     "updated description",
		"opening_message": "hello updated",
		"model_id":        modelID,
		"prompt_id":       promptID,
		"mcp_server_ids":  []string{"mcp-three"},
	})
	updateRes := callPersonaEndpoint(application, "/api/persona-update", token, string(updatePayload))
	updateResponse := decodePersonaResponse(t, updateRes.Body.String())
	if updateResponse.Status != "success" {
		t.Fatalf("update failed: %s", updateRes.Body.String())
	}
	updated := personaFromResponse(t, updateResponse)
	assertPersonaRoundTrip(t, updated, "Alpha updated", "hello updated", modelID, promptID, []string{"mcp-three"})
	if updated["status"] != "inactive" || updated["description"] != "updated description" {
		t.Errorf("unexpected update response: %#v", updated)
	}

	// v1 treats opening_message and mcp_server_ids as always-present update
	// fields. Omitting them clears them; preserve that compatibility behavior.
	partialPayload, _ := json.Marshal(map[string]any{"id": personaID, "name": "Alpha partial"})
	callPersonaEndpoint(application, "/api/persona-update", token, string(partialPayload))
	reloaded := personaFromResponse(t, decodePersonaResponse(t,
		callPersonaEndpoint(application, "/api/persona-find-by-id", token, string(findBody)).Body.String()))
	if reloaded["opening_message"] != "" || len(reloaded["mcp_server_ids"].([]any)) != 0 {
		t.Errorf("v1 partial update clearing behavior not preserved: %#v", reloaded)
	}

	deleteRes := callPersonaEndpoint(application, "/api/persona-soft-delete", token, string(findBody))
	if response := decodePersonaResponse(t, deleteRes.Body.String()); response.Status != "success" {
		t.Fatalf("soft delete failed: %s", deleteRes.Body.String())
	}

	defaultCount := decodePersonaResponse(
		t,
		callPersonaEndpoint(application, "/api/persona-count", token, `{}`).Body.String(),
	)
	if defaultCount.Data["total"] != float64(2) {
		t.Errorf("count after soft delete = %v, want 2 active personas", defaultCount.Data["total"])
	}
	includeDeleted := decodePersonaResponse(
		t,
		callPersonaEndpoint(application, "/api/persona-count", token, `{"include_soft_deleted":true}`).Body.String(),
	)
	if includeDeleted.Data["total"] != float64(3) {
		t.Errorf("count including soft deleted = %v, want 3", includeDeleted.Data["total"])
	}
	findAfterDelete := decodePersonaResponse(
		t,
		callPersonaEndpoint(application, "/api/persona-find-by-id", token, string(findBody)).Body.String(),
	)
	deletedPersona := personaFromResponse(t, findAfterDelete)
	if deletedPersona["soft_deleted_at"] == "9999-12-31 23:59:59" {
		t.Errorf("soft-deleted persona still has active sentinel: %#v", deletedPersona)
	}
}

func TestPersonaUpdateRejectsInvalidReferences(t *testing.T) {
	application := setupPersonaTestApp()
	token := seedPersonaAuthToken(t, application)
	modelID, promptID := seedPersonaCatalog(t, application)

	persona := agentstore.NewPersona()
	persona.SetName("Referenced")
	persona.SetOwnerID("persona-user")
	persona.SetModelID(modelID)
	persona.SetPromptID(promptID)
	if err := application.GetAgentStore().PersonaCreate(t.Context(), persona); err != nil {
		t.Fatalf("create persona fixture: %v", err)
	}

	tests := []struct {
		name            string
		field           string
		expectedMessage string
	}{
		{name: "model", field: "model_id", expectedMessage: "model not found"},
		{name: "prompt", field: "prompt_id", expectedMessage: "prompt not found"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			payload, _ := json.Marshal(map[string]any{"id": persona.GetID(), tc.field: "missing"})
			res := callPersonaEndpoint(application, "/api/persona-update", token, string(payload))
			response := decodePersonaResponse(t, res.Body.String())
			if response.Status != "error" || response.Message != tc.expectedMessage {
				t.Errorf("response = (%q, %q), want error %q",
					response.Status, response.Message, tc.expectedMessage)
			}
		})
	}
}

func assertPersonaRoundTrip(
	t *testing.T,
	personaMap map[string]any,
	wantName string,
	wantOpening string,
	wantModelID string,
	wantPromptID string,
	wantMcpIDs []string,
) {
	t.Helper()
	if personaMap["name"] != wantName || personaMap["opening_message"] != wantOpening ||
		personaMap["model_id"] != wantModelID || personaMap["prompt_id"] != wantPromptID {
		t.Errorf("persona fields did not round-trip: %#v", personaMap)
	}
	values, ok := personaMap["mcp_server_ids"].([]any)
	if !ok {
		t.Errorf("mcp_server_ids is not an array: %#v", personaMap["mcp_server_ids"])
		return
	}
	if len(values) != len(wantMcpIDs) {
		t.Errorf("mcp_server_ids length = %d, want %d", len(values), len(wantMcpIDs))
		return
	}
	for i := range wantMcpIDs {
		if values[i] != wantMcpIDs[i] {
			t.Errorf("mcp_server_ids[%d] = %#v, want %q", i, values[i], wantMcpIDs[i])
		}
	}
}

func seedPersonaUserToken(t *testing.T, application app.AppInterface, userID string, administrator bool) string {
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

func TestPersonaOwnershipVisibilityAndMutationGuards(t *testing.T) {
	application := setupPersonaTestApp()
	ownerToken := seedPersonaUserToken(t, application, "persona-owner", false)
	otherToken := seedPersonaUserToken(t, application, "persona-other", false)
	adminToken := seedPersonaUserToken(t, application, "persona-admin", true)

	denied := decodePersonaResponse(t, callPersonaEndpoint(application, "/api/persona-create", ownerToken,
		`{"name":"Not global","is_global":true}`).Body.String())
	if denied.Status != "unauthorized" || denied.Message != "admin is required" {
		t.Errorf("ordinary global create = (%q,%q), want admin required", denied.Status, denied.Message)
	}

	createRes := callPersonaEndpoint(application, "/api/persona-create", ownerToken, `{"name":"Private persona"}`)
	created := personaFromResponse(t, decodePersonaResponse(t, createRes.Body.String()))
	if created["owner_id"] != "persona-owner" || created["is_global"] != false ||
		created["can_update"] != true || created["can_delete"] != true {
		t.Errorf("unexpected private create response: %#v", created)
	}
	privateID := created["id"].(string)

	global := agentstore.NewPersona()
	global.SetName("Global persona")
	global.SetOwnerID("persona-admin")
	global.SetIsGlobal(true)
	if err := application.GetAgentStore().PersonaCreate(t.Context(), global); err != nil {
		t.Fatalf("create global fixture: %v", err)
	}

	otherList := decodePersonaResponse(t, callPersonaEndpoint(application, "/api/persona-list", otherToken, `{}`).Body.String())
	items := otherList.Data["items"].([]any)
	if otherList.Data["total"] != float64(1) || len(items) != 1 {
		t.Fatalf("ordinary user visible list = %#v, want only the global persona", otherList.Data)
	}
	globalMap := items[0].(map[string]any)
	if globalMap["id"] != global.GetID() || globalMap["can_update"] != false || globalMap["can_delete"] != false {
		t.Errorf("ordinary user global permissions = %#v", globalMap)
	}

	for _, tc := range []struct {
		path    string
		id      string
		status  string
		message string
	}{
		{path: "/api/persona-find-by-id", id: privateID, status: "error", message: "agent not found"},
		{path: "/api/persona-update", id: privateID, status: "error", message: "agent not found"},
		{path: "/api/persona-update", id: global.GetID(), status: "unauthorized", message: "admin is required"},
		{path: "/api/persona-soft-delete", id: global.GetID(), status: "unauthorized", message: "admin is required"},
	} {
		response := decodePersonaResponse(t, callPersonaEndpoint(application, tc.path, otherToken, `{"id":"`+tc.id+`"}`).Body.String())
		if response.Status != tc.status || response.Message != tc.message {
			t.Errorf("%s = (%q,%q), want %s %q", tc.path, response.Status, response.Message, tc.status, tc.message)
		}
	}

	response := decodePersonaResponse(t, callPersonaEndpoint(application, "/api/persona-update", adminToken,
		`{"id":"`+global.GetID()+`","name":"admin updated"}`).Body.String())
	if response.Status != "success" {
		t.Errorf("admin global update failed: %#v", response)
	}
}
