package tasks

import (
	"context"
	"testing"

	"project/internal/tasks/constants"
	"project/internal/testutils"
)

func TestRegisterTasks(t *testing.T) {
	// Test with nil app - this will panic
	defer func() {
		if r := recover(); r != nil {
			t.Log("RegisterTasks() panicked as expected with nil app")
		}
	}()
	RegisterTasks(nil)
}

func TestRegisterTasks_WithoutTaskStore(t *testing.T) {
	// Test with app without task store
	app := testutils.Setup()
	RegisterTasks(app)
	// Should not panic (returns early when task store is nil)
}

func TestRegisterTasks_WithTaskStore(t *testing.T) {
	// Test with app with task store
	app := testutils.Setup(testutils.WithTaskStore(true))
	RegisterTasks(app)
	// Should not panic
}

func TestRegisterTasks_RegistersOpenRouterSyncOnlyWithAgentStore(t *testing.T) {
	ctx := context.Background()

	// Without the agent store, the OpenRouter sync task must not be registered
	appNoAgent := testutils.Setup(testutils.WithTaskStore(true))
	RegisterTasks(appNoAgent)
	definition, err := appNoAgent.GetTaskStore().TaskDefinitionFindByAlias(ctx, constants.OpenRouterSyncModelsTaskAlias)
	if err != nil {
		t.Fatalf("TaskDefinitionFindByAlias() error: %v", err)
	}
	if definition != nil {
		t.Fatalf("expected no OpenRouter sync task without agent store, got %q", definition.GetAlias())
	}

	// With the agent store enabled, the OpenRouter sync task must be registered
	appWithAgent := testutils.Setup(testutils.WithTaskStore(true), testutils.WithAgentStore(true))
	RegisterTasks(appWithAgent)
	definition, err = appWithAgent.GetTaskStore().TaskDefinitionFindByAlias(ctx, constants.OpenRouterSyncModelsTaskAlias)
	if err != nil {
		t.Fatalf("TaskDefinitionFindByAlias() error: %v", err)
	}
	if definition == nil {
		t.Fatalf("expected OpenRouter sync task to be registered with agent store enabled")
	}
}
