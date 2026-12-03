package agentstore

import (
	"context"
	"testing"
	"time"
)

func TestStore_AgentCreate(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{PersonaTableName: "personas"})
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		persona := NewPersona()
		persona.SetID("test-id")
		persona.SetName("test-name")

		if err := st.PersonaCreate(ctx, persona); err != nil {
			t.Fatalf("PersonaCreate() error = %v", err)
		}
	})

	t.Run("error - nil agent", func(t *testing.T) {
		err := st.PersonaCreate(ctx, nil)
		if err == nil {
			t.Fatal("Expected error for nil persona")
		}
		if err.Error() != "persona is nil" {
			t.Fatalf("Unexpected error message: %v", err)
		}
	})
}

func TestStore_AgentFindByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		persona := NewPersona()
		persona.SetID("find-id")
		persona.SetName("find-name")
		if err := st.PersonaCreate(ctx, persona); err != nil {
			t.Fatal(err)
		}

		found, err := st.PersonaFindByID(ctx, "find-id")
		if err != nil {
			t.Fatal(err)
		}
		if found == nil {
			t.Fatal("expected to find persona")
		}
		if found.GetName() != "find-name" {
			t.Fatalf("expected name 'find-name', got %s", found.GetName())
		}
	})

	t.Run("not found", func(t *testing.T) {
		found, err := st.PersonaFindByID(ctx, "missing")
		if err != nil {
			t.Fatal(err)
		}
		if found != nil {
			t.Fatal("expected nil for missing persona")
		}
	})

	t.Run("error - empty id", func(t *testing.T) {
		_, err := st.PersonaFindByID(ctx, "")
		if err == nil {
			t.Fatal("expected error for empty id")
		}
		if err.Error() != "id is empty" {
			t.Fatalf("unexpected error message: %v", err)
		}
	})
}

func TestStore_AgentFindByName(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		persona := NewPersona()
		persona.SetName("match")
		if err := st.PersonaCreate(ctx, persona); err != nil {
			t.Fatal(err)
		}

		found, err := st.PersonaFindByName(ctx, "match")
		if err != nil {
			t.Fatal(err)
		}
		if found == nil || found.GetName() != "match" {
			t.Fatalf("expected to find persona named 'match'")
		}
	})

	t.Run("not found", func(t *testing.T) {
		found, err := st.PersonaFindByName(ctx, "missing")
		if err != nil {
			t.Fatal(err)
		}
		if found != nil {
			t.Fatal("expected nil for missing persona")
		}
	})

	t.Run("error - empty name", func(t *testing.T) {
		_, err := st.PersonaFindByName(ctx, "")
		if err == nil {
			t.Fatal("expected error for empty name")
		}
		if err.Error() != "name is empty" {
			t.Fatalf("unexpected error message: %v", err)
		}
	})
}

func TestStore_AgentDeleteByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		persona := NewPersona()
		persona.SetID("delete-id")
		if err := st.PersonaCreate(ctx, persona); err != nil {
			t.Fatal(err)
		}

		if err := st.PersonaDeleteByID(ctx, "delete-id"); err != nil {
			t.Fatalf("PersonaDeleteByID() error = %v", err)
		}

		found, err := st.PersonaFindByID(ctx, "delete-id")
		if err != nil {
			t.Fatal(err)
		}
		if found != nil {
			t.Fatal("expected persona to be deleted")
		}
	})

	t.Run("error - empty id", func(t *testing.T) {
		if err := st.PersonaDeleteByID(ctx, ""); err == nil {
			t.Fatal("expected error for empty id")
		}
	})
}

func TestStore_AgentList(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	seed := func(id, name, status string) {
		persona := NewPersona()
		persona.SetID(id)
		persona.SetName(name)
		persona.SetStatus(status)
		if err := st.PersonaCreate(ctx, persona); err != nil {
			t.Fatalf("seed error: %v", err)
		}
	}

	seed("list-1", "alpha", STATUS_ACTIVE)
	seed("list-2", "bravo", STATUS_ARCHIVED)
	seed("list-3", "charlie", STATUS_ACTIVE)
	if err := st.PersonaSoftDeleteByID(ctx, "list-1"); err != nil {
		t.Fatalf("PersonaSoftDeleteByID() seed error = %v", err)
	}

	rows, total, err := st.PersonaList(ctx, PersonaQuery{Status: STATUS_ACTIVE})
	if err != nil {
		t.Fatalf("PersonaList() error = %v", err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("expected 1 active persona, got total=%d len=%d", total, len(rows))
	}

	rowsAll, totalAll, err := st.PersonaList(ctx, PersonaQuery{Status: STATUS_ACTIVE, IncludeSoftDeleted: true})
	if err != nil {
		t.Fatalf("PersonaList() include soft deleted error = %v", err)
	}
	if totalAll != 2 || len(rowsAll) != 2 {
		t.Fatalf("expected 2 active personas including soft deleted, got total=%d len=%d", totalAll, len(rowsAll))
	}
}

func TestStore_AgentCount(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	seed := func(id, name, status string) {
		persona := NewPersona()
		persona.SetID(id)
		persona.SetName(name)
		persona.SetStatus(status)
		if err := st.PersonaCreate(ctx, persona); err != nil {
			t.Fatalf("seed error: %v", err)
		}
	}

	seed("count-1", "alpha", STATUS_ACTIVE)
	seed("count-2", "bravo", STATUS_ARCHIVED)
	seed("count-3", "charlie", STATUS_ACTIVE)
	if err := st.PersonaSoftDeleteByID(ctx, "count-1"); err != nil {
		t.Fatalf("PersonaSoftDeleteByID() seed error = %v", err)
	}

	total, err := st.PersonaCount(ctx, PersonaQuery{Status: STATUS_ACTIVE})
	if err != nil {
		t.Fatalf("PersonaCount() error = %v", err)
	}
	if total != 1 {
		t.Fatalf("expected 1 active persona, got total=%d", total)
	}

	totalAll, err := st.PersonaCount(ctx, PersonaQuery{Status: STATUS_ACTIVE, IncludeSoftDeleted: true})
	if err != nil {
		t.Fatalf("PersonaCount() include soft deleted error = %v", err)
	}
	if totalAll != 2 {
		t.Fatalf("expected 2 active personas including soft deleted, got total=%d", totalAll)
	}
}

func TestStore_AgentSoftDeleteByID(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	persona := NewPersona()
	persona.SetID("soft-id")
	if err := st.PersonaCreate(ctx, persona); err != nil {
		t.Fatal(err)
	}

	if err := st.PersonaSoftDeleteByID(ctx, "soft-id"); err != nil {
		t.Fatalf("PersonaSoftDeleteByID() error = %v", err)
	}
	time.Sleep(1 * time.Second)

	stored, err := st.PersonaFindByID(ctx, "soft-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected soft-deleted persona to remain retrievable")
	}
	if !stored.IsSoftDeleted() {
		t.Fatal("expected persona to be marked as soft deleted")
	}

	if err := st.PersonaSoftDeleteByID(ctx, ""); err == nil {
		t.Fatal("expected error for empty id")
	}
}

func TestStore_AgentUpdate(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	persona := NewPersona()
	persona.SetID("update-id")
	persona.SetName("original")
	if err := st.PersonaCreate(ctx, persona); err != nil {
		t.Fatal(err)
	}

	persona.SetName("updated")
	if err := st.PersonaUpdate(ctx, persona); err != nil {
		t.Fatalf("PersonaUpdate() error = %v", err)
	}

	stored, err := st.PersonaFindByID(ctx, "update-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected updated persona to exist")
	}
	if stored.GetName() != "updated" {
		t.Fatalf("expected name 'updated', got %s", stored.GetName())
	}

	if err := st.PersonaUpdate(ctx, nil); err == nil {
		t.Fatal("expected error for nil persona")
	}

	emptyID := NewPersona()
	emptyID.SetID("")
	if err := st.PersonaUpdate(ctx, emptyID); err == nil {
		t.Fatal("expected error for empty persona id")
	}
}

func TestStore_AgentUpsert(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	persona := NewPersona()
	persona.SetID("upsert-id")
	persona.SetName("first")
	if err := st.PersonaUpsert(ctx, persona); err != nil {
		t.Fatalf("PersonaUpsert() error = %v", err)
	}

	persona.SetName("second")
	if err := st.PersonaUpsert(ctx, persona); err != nil {
		t.Fatalf("PersonaUpsert() error on update = %v", err)
	}

	stored, err := st.PersonaFindByID(ctx, "upsert-id")
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil {
		t.Fatal("expected upserted persona to exist")
	}
	if stored.GetName() != "second" {
		t.Fatalf("expected name 'second', got %s", stored.GetName())
	}

	if err := st.PersonaUpsert(ctx, nil); err == nil {
		t.Fatal("expected error for nil persona")
	}
}
