package provider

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

	"github.com/dracory/api"
	"github.com/dracory/rtr"
	"github.com/dracory/userstore"
)

type providerAPIResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"`
}

func setupProviderTestApp() app.AppInterface {
	return testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
}

func seedProviderAuthToken(t *testing.T, application app.AppInterface) string {
	t.Helper()
	user, err := testutils.SeedCompletedUser(application.GetUserStore(), "provider-user")
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	user.SetRole(userstore.USER_ROLE_ADMINISTRATOR)
	if err := application.GetUserStore().UserUpdate(context.Background(), user); err != nil {
		t.Fatalf("promote user: %v", err)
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

func providerRouter(application app.AppInterface) http.Handler {
	router := rtr.NewRouter()
	for _, route := range Routes(application) {
		router.AddRoute(route)
	}
	return router
}

func callProviderEndpoint(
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
	providerRouter(application).ServeHTTP(res, req)
	return res
}

func decodeProviderResponse(t *testing.T, body string) providerAPIResponse {
	t.Helper()
	response := providerAPIResponse{}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("response is not JSON: %v; body: %s", err, body)
	}
	return response
}

func providerFromResponse(t *testing.T, response providerAPIResponse) map[string]any {
	t.Helper()
	providerMap, ok := response.Data["provider"].(map[string]any)
	if !ok {
		t.Fatalf("provider missing from response data: %#v", response.Data)
	}
	return providerMap
}

func TestRoutes(t *testing.T) {
	application := setupProviderTestApp()
	routes := Routes(application)
	if len(routes) != 5 {
		t.Fatalf("len(Routes) = %d, want 5", len(routes))
	}

	tests := []struct {
		name string
		path string
	}{
		{name: "API > Provider List", path: "/api/provider-list"},
		{name: "API > Provider Find By ID", path: "/api/provider-find-by-id"},
		{name: "API > Provider Create", path: "/api/provider-create"},
		{name: "API > Provider Update", path: "/api/provider-update"},
		{name: "API > Provider Soft Delete", path: "/api/provider-soft-delete"},
	}

	for i, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			route := routes[i]
			if route.GetName() != tc.name {
				t.Errorf("name = %q, want %q", route.GetName(), tc.name)
			}
			if route.GetPath() != tc.path {
				t.Errorf("path = %q, want %q", route.GetPath(), tc.path)
			}
			if route.GetMethod() != http.MethodPost {
				t.Errorf("method = %q, want POST", route.GetMethod())
			}
			if len(route.GetBeforeMiddlewares()) != 1 {
				t.Errorf("before middlewares = %d, want 1", len(route.GetBeforeMiddlewares()))
			}
		})
	}
}

func TestProviderEndpointsRequireAuthentication(t *testing.T) {
	application := setupProviderTestApp()
	tests := []struct{ path string }{
		{path: "/api/provider-create"},
		{path: "/api/provider-list"},
		{path: "/api/provider-find-by-id"},
		{path: "/api/provider-update"},
		{path: "/api/provider-soft-delete"},
	}

	expected := api.Error("Authorization token required").ToString()
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			res := callProviderEndpoint(application, tc.path, "", `{}`)
			if res.Body.String() != expected {
				t.Errorf("body = %q, want %q", res.Body.String(), expected)
			}
		})
	}
}

func TestProviderControllerValidation(t *testing.T) {
	tests := []struct {
		name            string
		body            string
		handler         func(app.AppInterface) func(http.ResponseWriter, *http.Request) string
		expectedMessage string
	}{
		{
			name: "create missing name",
			body: `{}`,
			handler: func(application app.AppInterface) func(http.ResponseWriter, *http.Request) string {
				return NewProviderCreateController(application).Handler
			},
			expectedMessage: "name is required",
		},
		{
			name: "create invalid json keeps v1 missing-field behavior",
			body: `{invalid`,
			handler: func(application app.AppInterface) func(http.ResponseWriter, *http.Request) string {
				return NewProviderCreateController(application).Handler
			},
			expectedMessage: "name is required",
		},
		{
			name: "find missing id",
			body: `{}`,
			handler: func(application app.AppInterface) func(http.ResponseWriter, *http.Request) string {
				return NewProviderFindByIDController(application).Handler
			},
			expectedMessage: "id is required",
		},
		{
			name: "update missing id",
			body: `{}`,
			handler: func(application app.AppInterface) func(http.ResponseWriter, *http.Request) string {
				return NewProviderUpdateController(application).Handler
			},
			expectedMessage: "id is required",
		},
		{
			name: "soft delete missing id",
			body: `{}`,
			handler: func(application app.AppInterface) func(http.ResponseWriter, *http.Request) string {
				return NewProviderSoftDeleteController(application).Handler
			},
			expectedMessage: "id is required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupProviderTestApp()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			admin := userstore.NewUser().SetID("provider-admin").SetRole(userstore.USER_ROLE_ADMINISTRATOR)
			req = req.WithContext(context.WithValue(req.Context(), config.APIAuthenticatedUserContextKey{}, admin))
			out := tc.handler(application)(httptest.NewRecorder(), req)
			response := decodeProviderResponse(t, out)
			if response.Status != "error" || response.Message != tc.expectedMessage {
				t.Errorf("response = (%q, %q), want error %q",
					response.Status, response.Message, tc.expectedMessage)
			}
		})
	}
}

func TestProviderControllersAgentStoreRequired(t *testing.T) {
	application := setupProviderTestApp()
	application.SetAgentStore(nil)

	controllers := []struct {
		name    string
		handler func(http.ResponseWriter, *http.Request) string
	}{
		{name: "create", handler: NewProviderCreateController(application).Handler},
		{name: "list", handler: NewProviderListController(application).Handler},
		{name: "find", handler: NewProviderFindByIDController(application).Handler},
		{name: "update", handler: NewProviderUpdateController(application).Handler},
		{name: "soft delete", handler: NewProviderSoftDeleteController(application).Handler},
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

func TestProviderLifecycleRoundTripSoftDeleteAndSecretRedaction(t *testing.T) {
	application := setupProviderTestApp()
	token := seedProviderAuthToken(t, application)
	secret := "sk-live-secret-should-never-leak"
	replacementSecret := "sk-replacement-secret"

	createBody := `{
		"name":"OpenAI",
		"type":"openai",
		"base_url":"https://api.openai.com/v1",
		"api_key":"` + secret + `",
		"status":"active"
	}`
	createRes := callProviderEndpoint(application, "/api/provider-create", token, createBody)
	if strings.Contains(createRes.Body.String(), secret) {
		t.Fatalf("create response leaked provider API key: %s", createRes.Body.String())
	}
	createResponse := decodeProviderResponse(t, createRes.Body.String())
	if createResponse.Status != "success" {
		t.Fatalf("create failed: %s", createRes.Body.String())
	}
	created := providerFromResponse(t, createResponse)
	if created["api_key"] != "" {
		t.Errorf("create api_key = %v, want blank redacted value", created["api_key"])
	}
	if created["description"] != "openai" || created["api_url"] != "https://api.openai.com/v1" ||
		created["status"] != "active" {
		t.Errorf("provider configuration did not round-trip: %#v", created)
	}
	if created["created_at"] == "" || created["updated_at"] == "" {
		t.Errorf("timestamps missing: %#v", created)
	}
	providerID, _ := created["id"].(string)
	if providerID == "" {
		t.Fatal("created provider ID is empty")
	}

	findBody, _ := json.Marshal(map[string]string{"id": providerID})
	findRes := callProviderEndpoint(application, "/api/provider-find-by-id", token, string(findBody))
	if strings.Contains(findRes.Body.String(), secret) {
		t.Fatalf("find response leaked provider API key: %s", findRes.Body.String())
	}
	found := providerFromResponse(t, decodeProviderResponse(t, findRes.Body.String()))
	if found["api_key"] != "" || found["name"] != "OpenAI" {
		t.Errorf("unexpected find response: %#v", found)
	}

	updateBody, _ := json.Marshal(map[string]any{
		"id":          providerID,
		"name":        "OpenAI updated",
		"type":        "responses",
		"base_url":    "https://api.example.test/v1",
		"api_key":     replacementSecret,
		"status":      "inactive",
		"description": "custom description",
	})
	updateRes := callProviderEndpoint(application, "/api/provider-update", token, string(updateBody))
	if strings.Contains(updateRes.Body.String(), replacementSecret) {
		t.Fatalf("update response leaked provider API key: %s", updateRes.Body.String())
	}
	updated := providerFromResponse(t, decodeProviderResponse(t, updateRes.Body.String()))
	if updated["api_key"] != "" || updated["name"] != "OpenAI updated" ||
		updated["description"] != "custom description" ||
		updated["api_url"] != "https://api.example.test/v1" || updated["status"] != "inactive" {
		t.Errorf("unexpected update response: %#v", updated)
	}

	// The dashboard receives a blank secret and submits blank when unchanged.
	// That blank value must preserve the stored key rather than erasing it.
	blankUpdateBody, _ := json.Marshal(map[string]any{
		"id":      providerID,
		"api_key": "",
	})
	callProviderEndpoint(application, "/api/provider-update", token, string(blankUpdateBody))
	stored, err := application.GetAgentStore().ProviderFindByID(t.Context(), providerID)
	if err != nil || stored == nil {
		t.Fatalf("stored provider lookup = (%v, %v)", stored, err)
	}
	if stored.GetAPIKey() != replacementSecret {
		t.Errorf("stored API key changed after blank update")
	}

	listRes := callProviderEndpoint(application, "/api/provider-list", token, `{}`)
	if strings.Contains(listRes.Body.String(), replacementSecret) {
		t.Fatalf("list response leaked provider API key: %s", listRes.Body.String())
	}
	listResponse := decodeProviderResponse(t, listRes.Body.String())
	items, ok := listResponse.Data["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("list items = %#v, want one item", listResponse.Data["items"])
	}
	listed, ok := items[0].(map[string]any)
	if !ok || listed["api_key"] != "" {
		t.Errorf("listed provider is not redacted: %#v", items[0])
	}

	deleteRes := callProviderEndpoint(
		application,
		"/api/provider-soft-delete",
		token,
		string(findBody),
	)
	if response := decodeProviderResponse(t, deleteRes.Body.String()); response.Status != "success" {
		t.Fatalf("soft delete failed: %s", deleteRes.Body.String())
	}

	listAfterDelete := decodeProviderResponse(
		t,
		callProviderEndpoint(application, "/api/provider-list", token, `{}`).Body.String(),
	)
	if listAfterDelete.Data["total"] != float64(0) {
		t.Errorf("list total after soft delete = %v, want 0", listAfterDelete.Data["total"])
	}

	findAfterDelete := decodeProviderResponse(
		t,
		callProviderEndpoint(application, "/api/provider-find-by-id", token, string(findBody)).Body.String(),
	)
	deletedProvider := providerFromResponse(t, findAfterDelete)
	if deletedProvider["soft_deleted_at"] == "9999-12-31 23:59:59" {
		t.Errorf("soft-deleted provider still has the active sentinel: %#v", deletedProvider)
	}
}

func TestProviderFindAndUpdateNotFound(t *testing.T) {
	application := setupProviderTestApp()
	token := seedProviderAuthToken(t, application)
	body := `{"id":"missing"}`

	tests := []struct {
		path            string
		expectedMessage string
	}{
		{path: "/api/provider-find-by-id", expectedMessage: "provider not found"},
		{path: "/api/provider-update", expectedMessage: "provider not found"},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			response := decodeProviderResponse(t, callProviderEndpoint(application, tc.path, token, body).Body.String())
			if response.Status != "error" || response.Message != tc.expectedMessage {
				t.Errorf("response = (%q, %q), want error %q",
					response.Status, response.Message, tc.expectedMessage)
			}
		})
	}
}

func TestProviderMutationsRequireAdministrator(t *testing.T) {
	application := setupProviderTestApp()
	user, err := testutils.SeedCompletedUser(application.GetUserStore(), "provider-ordinary")
	if err != nil {
		t.Fatalf("seed ordinary user: %v", err)
	}
	session, err := testutils.SeedSession(application.GetSessionStore(), httptest.NewRequest(http.MethodGet, "/", nil), user, 3600)
	if err != nil {
		t.Fatalf("seed ordinary session: %v", err)
	}
	token := session.GetKey()

	for _, path := range []string{"/api/provider-create", "/api/provider-update", "/api/provider-soft-delete"} {
		response := decodeProviderResponse(t, callProviderEndpoint(application, path, token, `{"id":"x","name":"x"}`).Body.String())
		if response.Status != "unauthorized" || response.Message != "admin is required" {
			t.Errorf("%s = (%q,%q), want admin required", path, response.Status, response.Message)
		}
	}
	response := decodeProviderResponse(t, callProviderEndpoint(application, "/api/provider-list", token, `{}`).Body.String())
	if response.Status != "success" {
		t.Errorf("ordinary user list failed: %#v", response)
	}
}
