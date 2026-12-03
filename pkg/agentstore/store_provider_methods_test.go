package agentstore

import (
	"context"
	"testing"
	"time"
)

func TestStore_ProviderCreate(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ProviderTableName: "providers", AutomigrateEnabled: true})
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		p := NewProvider()
		p.SetID("test-id")
		p.SetName("test-name")
		p.SetAPIUrl("https://api.example.com")

		if err := st.ProviderCreate(ctx, p); err != nil {
			t.Fatalf("ProviderCreate() error = %v", err)
		}
	})

	t.Run("error - nil provider", func(t *testing.T) {
		err := st.ProviderCreate(ctx, nil)
		if err == nil {
			t.Fatal("Expected error for nil provider")
		}
		if err.Error() != "provider is nil" {
			t.Fatalf("Unexpected error message: %v", err)
		}
	})
}

func TestStore_ProviderFindByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ProviderTableName: "providers", AutomigrateEnabled: true})
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		p := NewProvider()
		p.SetID("find-id")
		p.SetName("find-name")
		p.SetAPIUrl("https://api.example.com")
		if err := st.ProviderCreate(ctx, p); err != nil {
			t.Fatal(err)
		}

		found, err := st.ProviderFindByID(ctx, "find-id")
		if err != nil {
			t.Fatal(err)
		}
		if found == nil {
			t.Fatal("expected to find provider")
		}
		if found.GetName() != "find-name" {
			t.Fatalf("expected name 'find-name', got %s", found.GetName())
		}
	})

	t.Run("not found", func(t *testing.T) {
		found, err := st.ProviderFindByID(ctx, "missing")
		if err != nil {
			t.Fatal(err)
		}
		if found != nil {
			t.Fatal("expected nil for missing provider")
		}
	})

	t.Run("error - empty id", func(t *testing.T) {
		_, err := st.ProviderFindByID(ctx, "")
		if err == nil {
			t.Fatal("expected error for empty id")
		}
		if err.Error() != "id is empty" {
			t.Fatalf("unexpected error message: %v", err)
		}
	})
}

func TestStore_ProviderDeleteByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ProviderTableName: "providers", AutomigrateEnabled: true})
	ctx := context.Background()

	p := NewProvider()
	p.SetID("delete-id")
	if err := st.ProviderCreate(ctx, p); err != nil {
		t.Fatal(err)
	}

	if err := st.ProviderDeleteByID(ctx, "delete-id"); err != nil {
		t.Fatalf("ProviderDeleteByID() error = %v", err)
	}

	found, err := st.ProviderFindByID(ctx, "delete-id")
	if err != nil {
		t.Fatal(err)
	}
	if found != nil {
		t.Fatal("expected provider to be deleted")
	}

	if err := st.ProviderDeleteByID(ctx, ""); err == nil {
		t.Fatal("expected error for empty id")
	}
}

func TestStore_ProviderList(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ProviderTableName: "providers", AutomigrateEnabled: true})
	ctx := context.Background()

	seed := func(id, name string) {
		p := NewProvider()
		p.SetID(id)
		p.SetName(name)
		if err := st.ProviderCreate(ctx, p); err != nil {
			t.Fatalf("seed error: %v", err)
		}
	}

	seed("list-1", "alpha")
	seed("list-2", "bravo")

	providers, err := st.ProviderList(ctx)
	if err != nil {
		t.Fatalf("ProviderList() error = %v", err)
	}
	if len(providers) != 2 {
		t.Fatalf("expected 2 providers, got %d", len(providers))
	}
}

func TestStore_ProviderSoftDeleteByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ProviderTableName: "providers", AutomigrateEnabled: true})
	ctx := context.Background()

	p := NewProvider()
	p.SetID("soft-id")
	if err := st.ProviderCreate(ctx, p); err != nil {
		t.Fatal(err)
	}

	if err := st.ProviderSoftDeleteByID(ctx, "soft-id"); err != nil {
		t.Fatalf("ProviderSoftDeleteByID() error = %v", err)
	}
	time.Sleep(10 * time.Millisecond)

	stored, err := st.ProviderFindByID(ctx, "soft-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected soft-deleted provider to remain retrievable")
	}
	if stored.GetSoftDeletedAt() == "" || stored.GetSoftDeletedAtCarbon().IsZero() {
		t.Fatal("expected soft_deleted_at to be set")
	}

	if err := st.ProviderSoftDeleteByID(ctx, ""); err == nil {
		t.Fatal("expected error for empty id")
	}
}

func TestStore_ProviderList_ExcludesSoftDeleted(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ProviderTableName: "providers", AutomigrateEnabled: true})
	ctx := context.Background()

	seed := func(id, name string) {
		p := NewProvider()
		p.SetID(id)
		p.SetName(name)
		if err := st.ProviderCreate(ctx, p); err != nil {
			t.Fatalf("seed error: %v", err)
		}
	}

	seed("list-soft-1", "alpha")
	seed("list-soft-2", "bravo")

	if err := st.ProviderSoftDeleteByID(ctx, "list-soft-1"); err != nil {
		t.Fatalf("ProviderSoftDeleteByID() error = %v", err)
	}

	providers, err := st.ProviderList(ctx)
	if err != nil {
		t.Fatalf("ProviderList() error = %v", err)
	}
	if len(providers) != 1 {
		t.Fatalf("expected 1 provider after soft delete, got %d", len(providers))
	}
	if providers[0].GetID() != "list-soft-2" {
		t.Fatalf("expected remaining provider id 'list-soft-2', got %s", providers[0].GetID())
	}
}

func TestStore_ProviderUpdate(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ProviderTableName: "providers", AutomigrateEnabled: true})
	ctx := context.Background()

	p := NewProvider()
	p.SetID("update-id")
	p.SetName("original")
	if err := st.ProviderCreate(ctx, p); err != nil {
		t.Fatal(err)
	}

	p.SetName("updated")
	if err := st.ProviderUpdate(ctx, p); err != nil {
		t.Fatalf("ProviderUpdate() error = %v", err)
	}

	stored, err := st.ProviderFindByID(ctx, "update-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected updated provider to exist")
	}
	if stored.GetName() != "updated" {
		t.Fatalf("expected name 'updated', got %s", stored.GetName())
	}

	if err := st.ProviderUpdate(ctx, nil); err == nil {
		t.Fatal("expected error for nil provider")
	}

	emptyID := NewProvider()
	emptyID.SetID("")
	if err := st.ProviderUpdate(ctx, emptyID); err == nil {
		t.Fatal("expected error for empty provider id")
	}
}

func TestStore_ProviderUpsert(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{ProviderTableName: "providers", AutomigrateEnabled: true})
	ctx := context.Background()

	p := NewProvider()
	p.SetID("upsert-id")
	p.SetName("first")
	if err := st.ProviderUpsert(ctx, p); err != nil {
		t.Fatalf("ProviderUpsert() error = %v", err)
	}

	p.SetName("second")
	if err := st.ProviderUpsert(ctx, p); err != nil {
		t.Fatalf("ProviderUpsert() error on update = %v", err)
	}

	stored, err := st.ProviderFindByID(ctx, "upsert-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected upserted provider to exist")
	}
	if stored.GetName() != "second" {
		t.Fatalf("expected name 'second', got %s", stored.GetName())
	}

	if err := st.ProviderUpsert(ctx, nil); err == nil {
		t.Fatal("expected error for nil provider")
	}
}
