package model

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/app"
	"project/internal/tasks/openrouter_sync_models"
	"project/internal/testutils"

	basesession "github.com/dracory/base/session"
	"github.com/dracory/taskstore"
	"github.com/dracory/userstore"
)

// setupOpenRouterSyncTestApp builds an app with all stores the sync endpoint
// needs and registers the OpenRouter sync task definition so enqueuing works.
func setupOpenRouterSyncTestApp(t *testing.T) app.AppInterface {
	t.Helper()
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
		testutils.WithTaskStore(true),
	)
	err := application.GetTaskStore().TaskHandlerAdd(
		context.Background(),
		openrouter_sync_models.NewOpenRouterSyncModelsTask(application),
		true,
	)
	if err != nil {
		t.Fatalf("TaskHandlerAdd() error: %v", err)
	}
	return application
}

func seedAuthTokenWithRole(t *testing.T, application app.AppInterface, userID string, role string) string {
	t.Helper()
	user, err := testutils.SeedCompletedUser(application.GetUserStore(), userID)
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if role != "" {
		user.SetRole(role)
		if err := application.GetUserStore().UserUpdate(context.Background(), user); err != nil {
			t.Fatalf("update user role: %v", err)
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

func TestOpenRouterSyncEndpoint_RequiresAuthentication(t *testing.T) {
	application := setupOpenRouterSyncTestApp(t)
	res := callModelEndpoint(application, "/api/openrouter-sync-models", "", `{}`)
	if !strings.Contains(res.Body.String(), "Authorization token required") {
		t.Fatalf("expected auth error, got %q", res.Body.String())
	}
}

func TestOpenRouterSyncEndpoint_RejectsNonAdministrator(t *testing.T) {
	application := setupOpenRouterSyncTestApp(t)
	token := seedAuthTokenWithRole(t, application, "sync-plain-user", userstore.USER_ROLE_USER)

	res := callModelEndpoint(application, "/api/openrouter-sync-models", token, `{}`)
	response := decodeModelResponse(t, res.Body.String())
	if response.Status != "unauthorized" {
		t.Fatalf("expected unauthorized status, got %q", res.Body.String())
	}
	if response.Message != "this action is reserved for Administrators only" {
		t.Fatalf("unexpected message %q", response.Message)
	}
}

func TestOpenRouterSyncEndpoint_AllowsAdministrator(t *testing.T) {
	application := setupOpenRouterSyncTestApp(t)
	token := seedAuthTokenWithRole(t, application, "sync-admin-user", userstore.USER_ROLE_ADMINISTRATOR)

	res := callModelEndpoint(application, "/api/openrouter-sync-models", token, `{}`)
	response := decodeModelResponse(t, res.Body.String())
	if response.Status != "success" {
		t.Fatalf("expected success status, got %q", res.Body.String())
	}
	if !strings.Contains(response.Message, "queued") {
		t.Fatalf("expected queued message, got %q", response.Message)
	}
}

func TestOpenRouterSyncEndpoint_AllowsSuperuser(t *testing.T) {
	application := setupOpenRouterSyncTestApp(t)
	token := seedAuthTokenWithRole(t, application, "sync-super-user", userstore.USER_ROLE_SUPERUSER)

	res := callModelEndpoint(application, "/api/openrouter-sync-models", token, `{}`)
	response := decodeModelResponse(t, res.Body.String())
	if response.Status != "success" {
		t.Fatalf("expected success status, got %q", res.Body.String())
	}
}

func TestOpenRouterSyncEndpoint_EnqueuesTask(t *testing.T) {
	application := setupOpenRouterSyncTestApp(t)
	token := seedAuthTokenWithRole(t, application, "sync-admin-user", userstore.USER_ROLE_ADMINISTRATOR)

	res := callModelEndpoint(application, "/api/openrouter-sync-models", token, `{}`)
	response := decodeModelResponse(t, res.Body.String())
	if response.Status != "success" {
		t.Fatalf("expected success status, got %q", res.Body.String())
	}

	definition, err := application.GetTaskStore().TaskDefinitionFindByAlias(context.Background(), "OpenRouterSyncModelsTask")
	if err != nil {
		t.Fatalf("TaskDefinitionFindByAlias() error: %v", err)
	}
	if definition == nil {
		t.Fatalf("expected OpenRouterSyncModelsTask definition to exist")
	}

	queuedTasks, err := application.GetTaskStore().TaskQueueList(
		context.Background(),
		taskstore.TaskQueueQuery().SetTaskID(definition.GetID()),
	)
	if err != nil {
		t.Fatalf("TaskQueueList() error: %v", err)
	}
	if len(queuedTasks) == 0 {
		t.Fatalf("expected an enqueued OpenRouterSyncModelsTask")
	}
}

func TestOpenRouterSyncController_TaskStoreRequired(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	user, err := testutils.SeedCompletedUser(application.GetUserStore(), "sync-admin-no-taskstore")
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	user.SetRole(userstore.USER_ROLE_ADMINISTRATOR)
	if err := application.GetUserStore().UserUpdate(context.Background(), user); err != nil {
		t.Fatalf("update user role: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/openrouter-sync-models", strings.NewReader(`{}`))
	ctx := context.WithValue(req.Context(), basesession.APIAuthenticatedUserContextKey{}, user)
	req = req.WithContext(ctx)
	out := NewOpenRouterSyncController(application).Handler(httptest.NewRecorder(), req)
	response := decodeModelResponse(t, out)
	if response.Status != "error" || response.Message != "task store is required" {
		t.Fatalf("response = (%q, %q), want error 'task store is required'", response.Status, response.Message)
	}
}

func TestOpenRouterSyncController_UserRequired(t *testing.T) {
	application := setupOpenRouterSyncTestApp(t)
	req := httptest.NewRequest(http.MethodPost, "/api/openrouter-sync-models", strings.NewReader(`{}`))
	out := NewOpenRouterSyncController(application).Handler(httptest.NewRecorder(), req)
	response := decodeModelResponse(t, out)
	if response.Status != "unauthorized" || response.Message != "user is required" {
		t.Fatalf("response = (%q, %q), want unauthorized 'user is required'", response.Status, response.Message)
	}
}

func TestOpenRouterSyncController_AppRequired(t *testing.T) {
	controller := NewOpenRouterSyncController(nil)
	req := httptest.NewRequest(http.MethodPost, "/api/openrouter-sync-models", strings.NewReader(`{}`))
	out := controller.Handler(httptest.NewRecorder(), req)
	response := decodeModelResponse(t, out)
	if response.Status != "error" || response.Message != "app is required" {
		t.Fatalf("response = (%q, %q), want error 'app is required'", response.Status, response.Message)
	}
}
