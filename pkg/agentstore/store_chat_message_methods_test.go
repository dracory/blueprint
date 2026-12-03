package agentstore

import (
	"context"
	"testing"
)

func TestStore_ChatMessageMetadataRoundTrip(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	t.Run("create + find persists metadata", func(t *testing.T) {
		m := NewChatMessage()
		m.SetChatID("chat-1")
		m.SetOwnerID("user-1")
		m.SetRole("user")
		m.SetContent("hello")
		m.SetStatus(STATUS_ACTIVE)
		m.SetMetadata(map[string]interface{}{
			"model_id":   "m1",
			"model_name": "Model One",
			"debug": map[string]interface{}{
				"a": "b",
			},
		})

		if err := st.ChatMessageCreate(ctx, m); err != nil {
			t.Fatal(err)
		}

		found, err := st.ChatMessageFindByID(ctx, m.GetID())
		if err != nil {
			t.Fatal(err)
		}
		if found == nil {
			t.Fatal("expected message")
		}

		meta := found.GetMetadata()
		if meta == nil {
			t.Fatal("expected metadata")
		}
		if meta["model_id"] != "m1" {
			t.Fatalf("expected model_id m1, got %#v", meta["model_id"])
		}
		if meta["model_name"] != "Model One" {
			t.Fatalf("expected model_name Model One, got %#v", meta["model_name"])
		}
		debug, ok := meta["debug"].(map[string]interface{})
		if !ok {
			t.Fatalf("expected debug map, got %#v", meta["debug"])
		}
		if debug["a"] != "b" {
			t.Fatalf("expected debug.a b, got %#v", debug["a"])
		}
	})

	t.Run("update persists metadata", func(t *testing.T) {
		m := NewChatMessage()
		m.SetChatID("chat-2")
		m.SetOwnerID("user-2")
		m.SetRole("assistant")
		m.SetContent("hi")
		m.SetStatus(STATUS_ACTIVE)
		m.SetMetadata(map[string]interface{}{"k": "v1"})

		if err := st.ChatMessageCreate(ctx, m); err != nil {
			t.Fatal(err)
		}

		m.SetMetadata(map[string]interface{}{"k": "v2"})
		if err := st.ChatMessageUpdate(ctx, m); err != nil {
			t.Fatal(err)
		}

		found, err := st.ChatMessageFindByID(ctx, m.GetID())
		if err != nil {
			t.Fatal(err)
		}
		if found == nil {
			t.Fatal("expected message")
		}
		if found.GetMetadata()["k"] != "v2" {
			t.Fatalf("expected k v2, got %#v", found.GetMetadata()["k"])
		}
	})
}
