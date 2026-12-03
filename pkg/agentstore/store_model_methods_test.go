package agentstore

import (
	"context"
	"testing"
	"time"
)

func TestStore_ModelCreate(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ModelTableName: "models", AutomigrateEnabled: true})
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		model := NewModel()
		model.SetID("test-id")
		model.SetName("test-name")
		model.SetProviderID("provider-1")
		model.SetInputPrice(0.000001)
		model.SetOutputPrice(0.000002)
		model.SetContext(8192)

		if err := st.ModelCreate(ctx, model); err != nil {
			t.Fatalf("ModelCreate() error = %v", err)
		}
	})

	t.Run("error - nil model", func(t *testing.T) {
		err := st.ModelCreate(ctx, nil)
		if err == nil {
			t.Fatal("Expected error for nil model")
		}
		if err.Error() != "model is nil" {
			t.Fatalf("Unexpected error message: %v", err)
		}
	})
}

func TestStore_ModelFindByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ModelTableName: "models", AutomigrateEnabled: true})
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		model := NewModel()
		model.SetID("find-id")
		model.SetName("find-name")
		model.SetProviderID("provider-1")
		model.SetInputPrice(0.000001)
		model.SetOutputPrice(0.000002)
		model.SetContext(8192)
		if err := st.ModelCreate(ctx, model); err != nil {
			t.Fatal(err)
		}

		found, err := st.ModelFindByID(ctx, "find-id")
		if err != nil {
			t.Fatal(err)
		}
		if found == nil {
			t.Fatal("expected to find model")
		}
		if found.GetName() != "find-name" {
			t.Fatalf("expected name 'find-name', got %s", found.GetName())
		}
		if found.GetInputPrice() != 0.000001 {
			t.Fatalf("expected input price %v, got %v", 0.000001, found.GetInputPrice())
		}
		if found.GetOutputPrice() != 0.000002 {
			t.Fatalf("expected output price %v, got %v", 0.000002, found.GetOutputPrice())
		}
		if found.GetContext() != 8192 {
			t.Fatalf("expected context %d, got %d", int64(8192), found.GetContext())
		}
	})

	t.Run("not found", func(t *testing.T) {
		found, err := st.ModelFindByID(ctx, "missing")
		if err != nil {
			t.Fatal(err)
		}
		if found != nil {
			t.Fatal("expected nil for missing model")
		}
	})

	t.Run("error - empty id", func(t *testing.T) {
		_, err := st.ModelFindByID(ctx, "")
		if err == nil {
			t.Fatal("expected error for empty id")
		}
		if err.Error() != "id is empty" {
			t.Fatalf("unexpected error message: %v", err)
		}
	})
}

func TestStore_ModelDeleteByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ModelTableName: "models", AutomigrateEnabled: true})
	ctx := context.Background()

	model := NewModel()
	model.SetID("delete-id")
	model.SetProviderID("provider-1")
	model.SetInputPrice(0.000001)
	model.SetOutputPrice(0.000002)
	model.SetContext(8192)
	if err := st.ModelCreate(ctx, model); err != nil {
		t.Fatal(err)
	}

	if err := st.ModelDeleteByID(ctx, "delete-id"); err != nil {
		t.Fatalf("ModelDeleteByID() error = %v", err)
	}

	found, err := st.ModelFindByID(ctx, "delete-id")
	if err != nil {
		t.Fatal(err)
	}
	if found != nil {
		t.Fatal("expected model to be deleted")
	}

	if err := st.ModelDeleteByID(ctx, ""); err == nil {
		t.Fatal("expected error for empty id")
	}
}

func TestStore_ModelList(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ModelTableName: "models", AutomigrateEnabled: true})
	ctx := context.Background()

	seed := func(id, name string) {
		m := NewModel()
		m.SetID(id)
		m.SetName(name)
		m.SetProviderID("provider-1")
		if err := st.ModelCreate(ctx, m); err != nil {
			t.Fatalf("seed error: %v", err)
		}
	}

	seed("list-1", "alpha")
	seed("list-2", "bravo")

	models, err := st.ModelList(ctx)
	if err != nil {
		t.Fatalf("ModelList() error = %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}
}

func TestStore_ModelSoftDeleteByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ModelTableName: "models", AutomigrateEnabled: true})
	ctx := context.Background()

	model := NewModel()
	model.SetID("soft-id")
	model.SetProviderID("provider-1")
	model.SetInputPrice(0.000001)
	model.SetOutputPrice(0.000002)
	model.SetContext(8192)
	if err := st.ModelCreate(ctx, model); err != nil {
		t.Fatal(err)
	}

	if err := st.ModelSoftDeleteByID(ctx, "soft-id"); err != nil {
		t.Fatalf("ModelSoftDeleteByID() error = %v", err)
	}
	time.Sleep(10 * time.Millisecond)

	stored, err := st.ModelFindByID(ctx, "soft-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected soft-deleted model to remain retrievable")
	}
	if stored.GetSoftDeletedAt() == "" || stored.GetSoftDeletedAtCarbon().IsZero() {
		t.Fatal("expected soft_deleted_at to be set")
	}

	if err := st.ModelSoftDeleteByID(ctx, ""); err == nil {
		t.Fatal("expected error for empty id")
	}
}

func TestStore_ModelUpdate(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ModelTableName: "models", AutomigrateEnabled: true})
	ctx := context.Background()

	model := NewModel()
	model.SetID("update-id")
	model.SetName("original")
	model.SetProviderID("provider-1")
	model.SetInputPrice(0.000001)
	model.SetOutputPrice(0.000002)
	model.SetContext(8192)
	if err := st.ModelCreate(ctx, model); err != nil {
		t.Fatal(err)
	}

	model.SetName("updated")
	model.SetInputPrice(0.000003)
	model.SetOutputPrice(0.000004)
	model.SetContext(16384)
	if err := st.ModelUpdate(ctx, model); err != nil {
		t.Fatalf("ModelUpdate() error = %v", err)
	}

	stored, err := st.ModelFindByID(ctx, "update-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected updated model to exist")
	}
	if stored.GetName() != "updated" {
		t.Fatalf("expected name 'updated', got %s", stored.GetName())
	}
	if stored.GetInputPrice() != 0.000003 {
		t.Fatalf("expected input price %v, got %v", 0.000003, stored.GetInputPrice())
	}
	if stored.GetOutputPrice() != 0.000004 {
		t.Fatalf("expected output price %v, got %v", 0.000004, stored.GetOutputPrice())
	}
	if stored.GetContext() != 16384 {
		t.Fatalf("expected context %d, got %d", int64(16384), stored.GetContext())
	}

	if err := st.ModelUpdate(ctx, nil); err == nil {
		t.Fatal("expected error for nil model")
	}

	emptyID := NewModel()
	emptyID.SetID("")
	if err := st.ModelUpdate(ctx, emptyID); err == nil {
		t.Fatal("expected error for empty model id")
	}
}

func TestStore_ModelUpsert(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ModelTableName: "models", AutomigrateEnabled: true})
	ctx := context.Background()

	model := NewModel()
	model.SetID("upsert-id")
	model.SetName("first")
	model.SetProviderID("provider-1")
	if err := st.ModelUpsert(ctx, model); err != nil {
		t.Fatalf("ModelUpsert() error = %v", err)
	}

	model.SetName("second")
	if err := st.ModelUpsert(ctx, model); err != nil {
		t.Fatalf("ModelUpsert() error on update = %v", err)
	}

	stored, err := st.ModelFindByID(ctx, "upsert-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected upserted model to exist")
	}
	if stored.GetName() != "second" {
		t.Fatalf("expected name 'second', got %s", stored.GetName())
	}

	if err := st.ModelUpsert(ctx, nil); err == nil {
		t.Fatal("expected error for nil model")
	}
}
