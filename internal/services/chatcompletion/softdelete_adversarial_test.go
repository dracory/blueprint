package chatcompletion

import (
	"context"
	"testing"
)

type softDeletedCatalogCase struct {
	name            string
	entity          string
	expectedMessage string
	globalPromptSet bool
}

func softDeletedCatalogCases() []softDeletedCatalogCase {
	return []softDeletedCatalogCase{
		{name: "private persona", entity: "persona", expectedMessage: "agent not found"},
		{name: "global persona", entity: "persona", expectedMessage: "agent not found", globalPromptSet: true},
		{name: "private prompt", entity: "prompt", expectedMessage: "prompt not found"},
		{name: "global prompt", entity: "prompt", expectedMessage: "prompt not found", globalPromptSet: true},
		{name: "model", entity: "model", expectedMessage: "model not found"},
		{name: "provider", entity: "provider", expectedMessage: "provider not found"},
	}
}

func makeFixtureCatalogGlobal(t *testing.T, fixture *testFixture) {
	t.Helper()
	ctx := context.Background()
	fixture.prompt.SetIsGlobal(true)
	if err := fixture.store.PromptUpdate(ctx, fixture.prompt); err != nil {
		t.Fatalf("mark prompt global: %v", err)
	}
	fixture.persona.SetIsGlobal(true)
	if err := fixture.store.PersonaUpdate(ctx, fixture.persona); err != nil {
		t.Fatalf("mark persona global: %v", err)
	}
}

func softDeleteFixtureEntity(t *testing.T, fixture *testFixture, entity string) {
	t.Helper()
	ctx := context.Background()
	var err error
	switch entity {
	case "persona":
		err = fixture.store.PersonaSoftDeleteByID(ctx, fixture.persona.GetID())
	case "prompt":
		err = fixture.store.PromptSoftDeleteByID(ctx, fixture.prompt.GetID())
	case "model":
		err = fixture.store.ModelSoftDeleteByID(ctx, fixture.model.GetID())
	case "provider":
		err = fixture.store.ProviderSoftDeleteByID(ctx, fixture.provider.GetID())
	default:
		t.Fatalf("unknown entity %q", entity)
	}
	if err != nil {
		t.Fatalf("soft-delete %s fixture: %v", entity, err)
	}
}

func TestCompleteRejectsSoftDeletedCatalogRecordsBeforeLLM(t *testing.T) {
	for _, tc := range softDeletedCatalogCases() {
		t.Run(tc.name, func(t *testing.T) {
			generator := &fakeGenerator{outputs: []string{"must not be generated"}}
			service, fixture := newTestService(t, generator, nil)
			if tc.globalPromptSet {
				makeFixtureCatalogGlobal(t, fixture)
			}
			softDeleteFixtureEntity(t, fixture, tc.entity)

			input := completionInput(fixture, []Message{{Role: "user", Content: "hi"}})
			if _, err := service.Complete(context.Background(), input); err == nil ||
				err.Error() != tc.expectedMessage {
				t.Fatalf("expected %q, got %v", tc.expectedMessage, err)
			}
			if generator.calls != 0 {
				t.Fatalf("LLM was invoked %d times for soft-deleted %s", generator.calls, tc.entity)
			}
		})
	}
}

func TestRegenerateRejectsSoftDeletedCatalogRecordsBeforeLLM(t *testing.T) {
	for _, tc := range softDeletedCatalogCases() {
		t.Run(tc.name, func(t *testing.T) {
			generator := &fakeGenerator{outputs: []string{"must not be generated"}}
			service, fixture := newTestService(t, generator, nil)
			if tc.globalPromptSet {
				makeFixtureCatalogGlobal(t, fixture)
			}

			seedMessage(t, fixture, "user", "original question")
			original := seedMessage(t, fixture, "assistant", "original answer")
			softDeleteFixtureEntity(t, fixture, tc.entity)

			_, err := service.Regenerate(context.Background(), RegenerateInput{
				OwnerID:   fixture.ownerID,
				MessageID: original.GetID(),
			})
			if err == nil || err.Error() != tc.expectedMessage {
				t.Fatalf("expected %q, got %v", tc.expectedMessage, err)
			}
			if generator.calls != 0 {
				t.Fatalf("LLM was invoked %d times for soft-deleted %s", generator.calls, tc.entity)
			}

			reloaded, loadErr := fixture.store.ChatMessageFindByID(context.Background(), original.GetID())
			if loadErr != nil || reloaded == nil {
				t.Fatalf("reload original message: %v", loadErr)
			}
			if isSoftDeleted(reloaded.GetSoftDeletedAt()) {
				t.Fatal("original assistant message was soft-deleted even though regeneration must fail first")
			}
		})
	}
}
