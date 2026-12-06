package model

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

type modelAPIResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"`
}

func setupModelTestApp() app.AppInterface {
	return testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
}

func seedModelAuthToken(t *testing.T, application app.AppInterface) string {
	t.Helper()
	user, err := testutils.SeedCompletedUser(application.GetUserStore(), "model-user")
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

func seedModelProvider(t *testing.T, application app.AppInterface) string {
	t.Helper()
	provider := agentstore.NewProvider()
	provider.SetName("Test provider")
	provider.SetStatus(agentstore.PROVIDER_STATUS_ACTIVE)
	if err := application.GetAgentStore().ProviderCreate(t.Context(), provider); err != nil {
		t.Fatalf("create provider fixture: %v", err)
	}
	return provider.GetID()
}

func modelRouter(application app.AppInterface) http.Handler {
	router := rtr.NewRouter()
	for _, route := range Routes(application) {
		router.AddRoute(route)
	}
	return router
}

func callModelEndpoint(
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
	modelRouter(application).ServeHTTP(res, req)
	return res
}

func decodeModelResponse(t *testing.T, body string) modelAPIResponse {
	t.Helper()
	response := modelAPIResponse{}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("response is not JSON: %v; body: %s", err, body)
	}
	return response
}

func modelFromResponse(t *testing.T, response modelAPIResponse) map[string]any {
	t.Helper()
	modelMap, ok := response.Data["model"].(map[string]any)
	if !ok {
		t.Fatalf("model missing from response data: %#v", response.Data)
	}
	return modelMap
}

func TestRoutes(t *testing.T) {
	application := setupModelTestApp()
	routes := Routes(application)
	if len(routes) != 6 {
		t.Fatalf("len(Routes) = %d, want 6", len(routes))
	}

	tests := []struct {
		name string
		path string
	}{
		{name: "API > Model List", path: "/api/model-list"},
		{name: "API > Model Find By ID", path: "/api/model-find-by-id"},
		{name: "API > Model Create", path: "/api/model-create"},
		{name: "API > Model Update", path: "/api/model-update"},
		{name: "API > Model Soft Delete", path: "/api/model-soft-delete"},
		{name: "API > OpenRouter Sync Models", path: "/api/openrouter-sync-models"},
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

func TestModelEndpointsRequireAuthentication(t *testing.T) {
	application := setupModelTestApp()
	tests := []struct{ path string }{
		{path: "/api/model-create"},
		{path: "/api/model-list"},
		{path: "/api/model-find-by-id"},
		{path: "/api/model-update"},
		{path: "/api/model-soft-delete"},
	}

	expected := api.Error("Authorization token required").ToString()
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			res := callModelEndpoint(application, tc.path, "", `{}`)
			if res.Body.String() != expected {
				t.Errorf("body = %q, want %q", res.Body.String(), expected)
			}
		})
	}
}

func TestModelControllerValidation(t *testing.T) {
	tests := []struct {
		name            string
		body            string
		expectedMessage string
	}{
		{name: "invalid json keeps v1 missing-field behavior", body: `{invalid`, expectedMessage: "name is required"},
		{name: "missing name", body: `{}`, expectedMessage: "name is required"},
		{name: "missing provider id", body: `{"name":"M"}`, expectedMessage: "provider_id is required"},
		{
			name:            "missing provider model key",
			body:            `{"name":"M","provider_id":"p"}`,
			expectedMessage: "provider_model_key is required",
		},
		{
			name:            "provider reference must exist",
			body:            `{"name":"M","provider_id":"missing","provider_model_key":"m"}`,
			expectedMessage: "provider not found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupModelTestApp()
			req := httptest.NewRequest(http.MethodPost, "/api/model-create", strings.NewReader(tc.body))
			admin := userstore.NewUser().SetID("model-admin").SetRole(userstore.USER_ROLE_ADMINISTRATOR)
			req = req.WithContext(context.WithValue(req.Context(), config.APIAuthenticatedUserContextKey{}, admin))
			out := NewModelCreateController(application).Handler(httptest.NewRecorder(), req)
			response := decodeModelResponse(t, out)
			if response.Status != "error" || response.Message != tc.expectedMessage {
				t.Errorf("response = (%q, %q), want error %q",
					response.Status, response.Message, tc.expectedMessage)
			}
		})
	}
}

func TestModelIDValidationAndNotFound(t *testing.T) {
	tests := []struct {
		name            string
		path            string
		body            string
		expectedMessage string
	}{
		{name: "find missing id", path: "/api/model-find-by-id", body: `{}`, expectedMessage: "id is required"},
		{name: "update missing id", path: "/api/model-update", body: `{}`, expectedMessage: "id is required"},
		{name: "delete missing id", path: "/api/model-soft-delete", body: `{}`, expectedMessage: "id is required"},
		{name: "find missing row", path: "/api/model-find-by-id", body: `{"id":"missing"}`, expectedMessage: "model not found"},
		{name: "update missing row", path: "/api/model-update", body: `{"id":"missing"}`, expectedMessage: "model not found"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupModelTestApp()
			token := seedModelAuthToken(t, application)
			res := callModelEndpoint(application, tc.path, token, tc.body)
			response := decodeModelResponse(t, res.Body.String())
			if response.Status != "error" || response.Message != tc.expectedMessage {
				t.Errorf("response = (%q, %q), want error %q",
					response.Status, response.Message, tc.expectedMessage)
			}
		})
	}
}

func TestModelControllersAgentStoreRequired(t *testing.T) {
	application := setupModelTestApp()
	application.SetAgentStore(nil)
	controllers := []struct {
		name    string
		handler func(http.ResponseWriter, *http.Request) string
	}{
		{name: "create", handler: NewModelCreateController(application).Handler},
		{name: "list", handler: NewModelListController(application).Handler},
		{name: "find", handler: NewModelFindByIDController(application).Handler},
		{name: "update", handler: NewModelUpdateController(application).Handler},
		{name: "soft delete", handler: NewModelSoftDeleteController(application).Handler},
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

func TestModelLifecycleRoundTripAndSoftDelete(t *testing.T) {
	application := setupModelTestApp()
	token := seedModelAuthToken(t, application)
	providerID := seedModelProvider(t, application)

	createPayload, _ := json.Marshal(map[string]any{
		"name":               "Vision model",
		"description":        "vision description",
		"provider_id":        providerID,
		"provider_model_key": "vision-large",
		"input_modalities":   []string{"text", "image"},
		"output_modalities":  []string{"text"},
		"input_price":        "0.15",
		"output_price":       0.6,
		"context":            "8192",
		"status":             "active",
		"metadata": map[string]any{
			"openrouter_api_data": map[string]any{"id": "vendor/vision", "moderated": true},
		},
		"source": agentstore.SOURCE_OPENROUTER_API,
	})
	createRes := callModelEndpoint(application, "/api/model-create", token, string(createPayload))
	createResponse := decodeModelResponse(t, createRes.Body.String())
	if createResponse.Status != "success" {
		t.Fatalf("create failed: %s", createRes.Body.String())
	}
	created := modelFromResponse(t, createResponse)
	modelID, _ := created["id"].(string)
	if modelID == "" {
		t.Fatal("created model ID is empty")
	}
	assertModelRoundTripFields(t, created, []string{"text", "image"}, []string{"text"}, 0.15, 0.6, 8192)
	if created["source"] != agentstore.SOURCE_OPENROUTER_API {
		t.Errorf("source = %v, want %q", created["source"], agentstore.SOURCE_OPENROUTER_API)
	}
	metadata, ok := created["metadata"].(map[string]any)
	if !ok || metadata["openrouter_api_data"] == nil {
		t.Errorf("metadata did not round-trip: %#v", created["metadata"])
	}

	findBody, _ := json.Marshal(map[string]string{"id": modelID})
	findRes := callModelEndpoint(application, "/api/model-find-by-id", token, string(findBody))
	found := modelFromResponse(t, decodeModelResponse(t, findRes.Body.String()))
	assertModelRoundTripFields(t, found, []string{"text", "image"}, []string{"text"}, 0.15, 0.6, 8192)

	updatePayload, _ := json.Marshal(map[string]any{
		"id":                 modelID,
		"name":               "Vision model updated",
		"input_modalities":   []string{"text", "image", "file"},
		"output_modalities":  []string{"text", "json"},
		"input_price":        "1.25",
		"output_price":       "2.50",
		"context":            float64(16384),
		"status":             "inactive",
		"metadata":           map[string]any{"openrouter_api_data": map[string]any{"id": "vendor/vision-v2"}},
		"provider_model_key": "vision-large-v2",
	})
	updateRes := callModelEndpoint(application, "/api/model-update", token, string(updatePayload))
	updateResponse := decodeModelResponse(t, updateRes.Body.String())
	if updateResponse.Status != "success" {
		t.Fatalf("update failed: %s", updateRes.Body.String())
	}
	updated := modelFromResponse(t, updateResponse)
	assertModelRoundTripFields(t, updated,
		[]string{"text", "image", "file"}, []string{"text", "json"}, 1.25, 2.5, 16384)
	if updated["name"] != "Vision model updated" || updated["status"] != "inactive" {
		t.Errorf("unexpected update response: %#v", updated)
	}

	reloaded := modelFromResponse(t, decodeModelResponse(t,
		callModelEndpoint(application, "/api/model-find-by-id", token, string(findBody)).Body.String()))
	assertModelRoundTripFields(t, reloaded,
		[]string{"text", "image", "file"}, []string{"text", "json"}, 1.25, 2.5, 16384)
	metadata, ok = reloaded["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("reloaded metadata is not an object: %#v", reloaded["metadata"])
	}
	raw, ok := metadata["openrouter_api_data"].(map[string]any)
	if !ok || raw["id"] != "vendor/vision-v2" {
		t.Errorf("nested metadata did not round-trip: %#v", metadata)
	}

	listResponse := decodeModelResponse(t, callModelEndpoint(application, "/api/model-list", token, `{}`).Body.String())
	if listResponse.Data["total"] != float64(1) {
		t.Errorf("list total = %v, want 1", listResponse.Data["total"])
	}

	deleteRes := callModelEndpoint(application, "/api/model-soft-delete", token, string(findBody))
	if response := decodeModelResponse(t, deleteRes.Body.String()); response.Status != "success" {
		t.Fatalf("soft delete failed: %s", deleteRes.Body.String())
	}
	listAfterDelete := decodeModelResponse(
		t,
		callModelEndpoint(application, "/api/model-list", token, `{}`).Body.String(),
	)
	if listAfterDelete.Data["total"] != float64(0) {
		t.Errorf("list total after soft delete = %v, want 0", listAfterDelete.Data["total"])
	}
	findAfterDelete := decodeModelResponse(
		t,
		callModelEndpoint(application, "/api/model-find-by-id", token, string(findBody)).Body.String(),
	)
	deletedModel := modelFromResponse(t, findAfterDelete)
	if deletedModel["soft_deleted_at"] == "9999-12-31 23:59:59" {
		t.Errorf("soft-deleted model still has active sentinel: %#v", deletedModel)
	}
}

func TestModelUpdateRejectsInvalidProviderReference(t *testing.T) {
	application := setupModelTestApp()
	token := seedModelAuthToken(t, application)
	providerID := seedModelProvider(t, application)

	model := agentstore.NewModel()
	model.SetName("Referenced model")
	model.SetProviderID(providerID)
	model.SetProviderModelKey("referenced-model")
	if err := application.GetAgentStore().ModelCreate(t.Context(), model); err != nil {
		t.Fatalf("create model fixture: %v", err)
	}

	payload, _ := json.Marshal(map[string]any{"id": model.GetID(), "provider_id": "missing"})
	res := callModelEndpoint(application, "/api/model-update", token, string(payload))
	response := decodeModelResponse(t, res.Body.String())
	if response.Status != "error" || response.Message != "provider not found" {
		t.Errorf("response = (%q, %q), want provider not found", response.Status, response.Message)
	}
}

func TestModelCreateRejectsSoftDeletedProviderReference(t *testing.T) {
	application := setupModelTestApp()
	providerID := seedModelProvider(t, application)
	if err := application.GetAgentStore().ProviderSoftDeleteByID(t.Context(), providerID); err != nil {
		t.Fatalf("soft-delete provider fixture: %v", err)
	}

	payload, _ := json.Marshal(map[string]any{
		"name":               "M",
		"provider_id":        providerID,
		"provider_model_key": "m",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/model-create", strings.NewReader(string(payload)))
	admin := userstore.NewUser().SetID("model-admin").SetRole(userstore.USER_ROLE_ADMINISTRATOR)
	req = req.WithContext(context.WithValue(req.Context(), config.APIAuthenticatedUserContextKey{}, admin))
	out := NewModelCreateController(application).Handler(httptest.NewRecorder(), req)
	response := decodeModelResponse(t, out)
	if response.Status != "error" || response.Message != "provider not found" {
		t.Errorf("response = (%q, %q), want provider not found", response.Status, response.Message)
	}
}

func assertModelRoundTripFields(
	t *testing.T,
	modelMap map[string]any,
	wantInput []string,
	wantOutput []string,
	wantInputPrice float64,
	wantOutputPrice float64,
	wantContext int64,
) {
	t.Helper()
	assertStringSliceField(t, modelMap, "input_modalities", wantInput)
	assertStringSliceField(t, modelMap, "output_modalities", wantOutput)
	if modelMap["input_price"] != wantInputPrice {
		t.Errorf("input_price = %#v, want %#v", modelMap["input_price"], wantInputPrice)
	}
	if modelMap["output_price"] != wantOutputPrice {
		t.Errorf("output_price = %#v, want %#v", modelMap["output_price"], wantOutputPrice)
	}
	if modelMap["context"] != float64(wantContext) {
		t.Errorf("context = %#v, want %d", modelMap["context"], wantContext)
	}
	if modelMap["created_at"] == "" || modelMap["updated_at"] == "" {
		t.Errorf("timestamps missing: %#v", modelMap)
	}
}

func assertStringSliceField(t *testing.T, modelMap map[string]any, field string, want []string) {
	t.Helper()
	values, ok := modelMap[field].([]any)
	if !ok {
		t.Errorf("%s is not an array: %#v", field, modelMap[field])
		return
	}
	if len(values) != len(want) {
		t.Errorf("%s length = %d, want %d", field, len(values), len(want))
		return
	}
	for i := range want {
		if values[i] != want[i] {
			t.Errorf("%s[%d] = %#v, want %q", field, i, values[i], want[i])
		}
	}
}

func TestModelMutationsRequireAdministrator(t *testing.T) {
	application := setupModelTestApp()
	user, err := testutils.SeedCompletedUser(application.GetUserStore(), "model-ordinary")
	if err != nil {
		t.Fatalf("seed ordinary user: %v", err)
	}
	session, err := testutils.SeedSession(application.GetSessionStore(), httptest.NewRequest(http.MethodGet, "/", nil), user, 3600)
	if err != nil {
		t.Fatalf("seed ordinary session: %v", err)
	}
	token := session.GetKey()

	for _, path := range []string{"/api/model-create", "/api/model-update", "/api/model-soft-delete"} {
		response := decodeModelResponse(t, callModelEndpoint(application, path, token, `{"id":"x","name":"x"}`).Body.String())
		if response.Status != "unauthorized" || response.Message != "admin is required" {
			t.Errorf("%s = (%q,%q), want admin required", path, response.Status, response.Message)
		}
	}
	response := decodeModelResponse(t, callModelEndpoint(application, "/api/model-list", token, `{}`).Body.String())
	if response.Status != "success" {
		t.Errorf("ordinary user list failed: %#v", response)
	}
}
