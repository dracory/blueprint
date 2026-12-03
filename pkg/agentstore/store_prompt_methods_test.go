package agentstore

import (
	"context"
	"testing"
	"time"
)

func TestStore_PromptCreate(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{PromptTableName: "prompts", AutomigrateEnabled: true})
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		p := NewPrompt()
		p.SetID("test-id")
		p.SetName("test-name")
		p.SetContent("test-content")

		if err := st.PromptCreate(ctx, p); err != nil {
			t.Fatalf("PromptCreate() error = %v", err)
		}
	})

	t.Run("error - nil prompt", func(t *testing.T) {
		err := st.PromptCreate(ctx, nil)
		if err == nil {
			t.Fatal("Expected error for nil prompt")
		}
		if err.Error() != "prompt is nil" {
			t.Fatalf("Unexpected error message: %v", err)
		}
	})
}

func TestStore_PromptFindByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{PromptTableName: "prompts", AutomigrateEnabled: true})
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		p := NewPrompt()
		p.SetID("find-id")
		p.SetName("find-name")
		p.SetContent("content")
		if err := st.PromptCreate(ctx, p); err != nil {
			t.Fatal(err)
		}

		found, err := st.PromptFindByID(ctx, "find-id")
		if err != nil {
			t.Fatal(err)
		}
		if found == nil {
			t.Fatal("expected to find prompt")
		}
		if found.GetName() != "find-name" {
			t.Fatalf("expected name 'find-name', got %s", found.GetName())
		}
	})

	t.Run("not found", func(t *testing.T) {
		found, err := st.PromptFindByID(ctx, "missing")
		if err != nil {
			t.Fatal(err)
		}
		if found != nil {
			t.Fatal("expected nil for missing prompt")
		}
	})

	t.Run("error - empty id", func(t *testing.T) {
		_, err := st.PromptFindByID(ctx, "")
		if err == nil {
			t.Fatal("expected error for empty id")
		}
		if err.Error() != "id is empty" {
			t.Fatalf("unexpected error message: %v", err)
		}
	})
}

func TestStore_PromptDeleteByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{PromptTableName: "prompts", AutomigrateEnabled: true})
	ctx := context.Background()

	p := NewPrompt()
	p.SetID("delete-id")
	if err := st.PromptCreate(ctx, p); err != nil {
		t.Fatal(err)
	}

	if err := st.PromptDeleteByID(ctx, "delete-id"); err != nil {
		t.Fatalf("PromptDeleteByID() error = %v", err)
	}

	found, err := st.PromptFindByID(ctx, "delete-id")
	if err != nil {
		t.Fatal(err)
	}
	if found != nil {
		t.Fatal("expected prompt to be deleted")
	}

	if err := st.PromptDeleteByID(ctx, ""); err == nil {
		t.Fatal("expected error for empty id")
	}
}

func TestStore_PromptList(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{PromptTableName: "prompts", AutomigrateEnabled: true})
	ctx := context.Background()

	seed := func(id, name string) {
		p := NewPrompt()
		p.SetID(id)
		p.SetName(name)
		if err := st.PromptCreate(ctx, p); err != nil {
			t.Fatalf("seed error: %v", err)
		}
	}

	seed("list-1", "alpha")
	seed("list-2", "bravo")

	prompts, err := st.PromptList(ctx)
	if err != nil {
		t.Fatalf("PromptList() error = %v", err)
	}
	if len(prompts) != 2 {
		t.Fatalf("expected 2 prompts, got %d", len(prompts))
	}
}

func TestStore_PromptSoftDeleteByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{PromptTableName: "prompts", AutomigrateEnabled: true})
	ctx := context.Background()

	p := NewPrompt()
	p.SetID("soft-id")
	if err := st.PromptCreate(ctx, p); err != nil {
		t.Fatal(err)
	}

	if err := st.PromptSoftDeleteByID(ctx, "soft-id"); err != nil {
		t.Fatalf("PromptSoftDeleteByID() error = %v", err)
	}
	time.Sleep(10 * time.Millisecond)

	stored, err := st.PromptFindByID(ctx, "soft-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected soft-deleted prompt to remain retrievable")
	}
	if stored.GetSoftDeletedAt().IsZero() {
		t.Fatal("expected soft_deleted_at to be set")
	}

	if err := st.PromptSoftDeleteByID(ctx, ""); err == nil {
		t.Fatal("expected error for empty id")
	}
}

func TestStore_PromptList_ExcludesSoftDeleted(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{PromptTableName: "prompts", AutomigrateEnabled: true})
	ctx := context.Background()

	seed := func(id, name string) {
		p := NewPrompt()
		p.SetID(id)
		p.SetName(name)
		if err := st.PromptCreate(ctx, p); err != nil {
			t.Fatalf("seed error: %v", err)
		}
	}

	seed("list-soft-1", "alpha")
	seed("list-soft-2", "bravo")

	if err := st.PromptSoftDeleteByID(ctx, "list-soft-1"); err != nil {
		t.Fatalf("PromptSoftDeleteByID() error = %v", err)
	}

	prompts, err := st.PromptList(ctx)
	if err != nil {
		t.Fatalf("PromptList() error = %v", err)
	}
	if len(prompts) != 1 {
		t.Fatalf("expected 1 prompt after soft delete, got %d", len(prompts))
	}
	if prompts[0].GetID() != "list-soft-2" {
		t.Fatalf("expected remaining prompt id 'list-soft-2', got %s", prompts[0].GetID())
	}
}

func TestStore_PromptUpdate(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{PromptTableName: "prompts", AutomigrateEnabled: true})
	ctx := context.Background()

	p := NewPrompt()
	p.SetID("update-id")
	p.SetName("original")
	p.SetContent("c1")
	if err := st.PromptCreate(ctx, p); err != nil {
		t.Fatal(err)
	}

	p.SetName("updated")
	p.SetContent("c2")
	if err := st.PromptUpdate(ctx, p); err != nil {
		t.Fatalf("PromptUpdate() error = %v", err)
	}

	stored, err := st.PromptFindByID(ctx, "update-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected updated prompt to exist")
	}
	if stored.GetName() != "updated" {
		t.Fatalf("expected name 'updated', got %s", stored.GetName())
	}
	if stored.GetContent() != "c2" {
		t.Fatalf("expected content 'c2', got %s", stored.GetContent())
	}

	if err := st.PromptUpdate(ctx, nil); err == nil {
		t.Fatal("expected error for nil prompt")
	}

	emptyID := NewPrompt()
	emptyID.SetID("")
	if err := st.PromptUpdate(ctx, emptyID); err == nil {
		t.Fatal("expected error for empty prompt id")
	}
}

func TestStore_PromptUpsert(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{PromptTableName: "prompts", AutomigrateEnabled: true})
	ctx := context.Background()

	p := NewPrompt()
	p.SetID("upsert-id")
	p.SetName("first")
	if err := st.PromptUpsert(ctx, p); err != nil {
		t.Fatalf("PromptUpsert() error = %v", err)
	}

	p.SetName("second")
	if err := st.PromptUpsert(ctx, p); err != nil {
		t.Fatalf("PromptUpsert() error on update = %v", err)
	}

	stored, err := st.PromptFindByID(ctx, "upsert-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected upserted prompt to exist")
	}
	if stored.GetName() != "second" {
		t.Fatalf("expected name 'second', got %s", stored.GetName())
	}

	if err := st.PromptUpsert(ctx, nil); err == nil {
		t.Fatal("expected error for nil prompt")
	}
}

func TestStore_PromptHistory_RoundTrip(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{PromptTableName: "prompts", AutomigrateEnabled: true})
	ctx := context.Background()

	p := NewPrompt()
	p.SetID("history-id")
	p.SetName("with history")
	p.SetContent("content")

	v1 := NewPromptVersion()
	v1.SetContent("v1")
	v1.SetCreatedAt(time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC))

	v2 := NewPromptVersion()
	v2.SetContent("v2")
	v2.SetCreatedAt(time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC))

	p.SetHistory([]PromptVersionInterface{v1, v2})

	if err := st.PromptCreate(ctx, p); err != nil {
		t.Fatalf("PromptCreate() error = %v", err)
	}

	stored, err := st.PromptFindByID(ctx, "history-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected to find prompt")
	}
	if len(stored.GetHistory()) != 2 {
		t.Fatalf("expected 2 history entries, got %d", len(stored.GetHistory()))
	}
	if stored.GetHistory()[0].GetContent() != "v1" {
		t.Fatalf("expected history[0] content 'v1', got %s", stored.GetHistory()[0].GetContent())
	}
	if stored.GetHistory()[1].GetContent() != "v2" {
		t.Fatalf("expected history[1] content 'v2', got %s", stored.GetHistory()[1].GetContent())
	}
}
