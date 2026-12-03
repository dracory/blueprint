package agentstore

import (
	"context"
	"testing"
)

func TestStore_MigrateUpIdempotent(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	if err := st.MigrateUp(ctx); err != nil {
		t.Fatalf("first MigrateUp() error = %v", err)
	}
	if err := st.MigrateUp(ctx); err != nil {
		t.Fatalf("second MigrateUp() error = %v", err)
	}
}

func TestStore_RoundTrips(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	t.Run("model modalities and metadata", func(t *testing.T) {
		m := NewModel()
		m.SetName("Model One")
		m.SetProviderID("provider-1")
		m.SetProviderModelKey("model-one")
		m.SetStatus(STATUS_ACTIVE)
		m.SetInputModalities([]string{"text", "image"})
		m.SetOutputModalities([]string{"text"})
		m.SetProviderMetadata(map[string]interface{}{
			"architecture": "transformer",
			"nested":       map[string]interface{}{"a": "b"},
		})

		if err := st.ModelCreate(ctx, m); err != nil {
			t.Fatal(err)
		}

		found, err := st.ModelFindByID(ctx, m.GetID())
		if err != nil {
			t.Fatal(err)
		}
		if found == nil {
			t.Fatal("expected model")
		}

		input := found.GetInputModalities()
		if len(input) != 2 || input[0] != "text" || input[1] != "image" {
			t.Fatalf("unexpected input modalities: %#v", input)
		}
		output := found.GetOutputModalities()
		if len(output) != 1 || output[0] != "text" {
			t.Fatalf("unexpected output modalities: %#v", output)
		}
		meta := found.GetProviderMetadata()
		if meta["architecture"] != "transformer" {
			t.Fatalf("unexpected metadata: %#v", meta)
		}
		nested, ok := meta["nested"].(map[string]interface{})
		if !ok || nested["a"] != "b" {
			t.Fatalf("unexpected nested metadata: %#v", meta["nested"])
		}
	})

	t.Run("persona MCP server IDs", func(t *testing.T) {
		p := NewPersona()
		p.SetName("Persona One")
		p.SetStatus(STATUS_ACTIVE)
		p.SetMcpServerIDs([]string{"mcp-1", "mcp-2", "mcp-3"})

		if err := st.PersonaCreate(ctx, p); err != nil {
			t.Fatal(err)
		}

		found, err := st.PersonaFindByID(ctx, p.GetID())
		if err != nil {
			t.Fatal(err)
		}
		if found == nil {
			t.Fatal("expected persona")
		}

		ids := found.GetMcpServerIDs()
		if len(ids) != 3 || ids[0] != "mcp-1" || ids[1] != "mcp-2" || ids[2] != "mcp-3" {
			t.Fatalf("unexpected MCP server IDs: %#v", ids)
		}
	})

	t.Run("chat message list filtering and soft delete", func(t *testing.T) {
		m1 := NewChatMessage()
		m1.SetChatID("chat-x")
		m1.SetOwnerID("user-x")
		m1.SetRole("user")
		m1.SetContent("first")
		m1.SetStatus(STATUS_ACTIVE)
		if err := st.ChatMessageCreate(ctx, m1); err != nil {
			t.Fatal(err)
		}

		m2 := NewChatMessage()
		m2.SetChatID("chat-x")
		m2.SetOwnerID("user-x")
		m2.SetRole("assistant")
		m2.SetContent("second")
		m2.SetStatus(STATUS_ACTIVE)
		if err := st.ChatMessageCreate(ctx, m2); err != nil {
			t.Fatal(err)
		}

		other := NewChatMessage()
		other.SetChatID("chat-y")
		other.SetOwnerID("user-y")
		other.SetRole("user")
		other.SetContent("other")
		other.SetStatus(STATUS_ACTIVE)
		if err := st.ChatMessageCreate(ctx, other); err != nil {
			t.Fatal(err)
		}

		if err := st.ChatMessageSoftDeleteByID(ctx, m2.GetID()); err != nil {
			t.Fatal(err)
		}

		rows, total, err := st.ChatMessageList(ctx, ChatMessageQuery{ChatID: "chat-x"})
		if err != nil {
			t.Fatal(err)
		}
		if total != 1 || len(rows) != 1 || rows[0].GetID() != m1.GetID() {
			t.Fatalf("expected only m1, got total=%d rows=%d", total, len(rows))
		}

		rows, total, err = st.ChatMessageList(ctx, ChatMessageQuery{
			ChatID:             "chat-x",
			IncludeSoftDeleted: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		if total != 2 || len(rows) != 2 {
			t.Fatalf("expected both messages with soft-deleted included, got total=%d rows=%d",
				total, len(rows))
		}
	})
}
