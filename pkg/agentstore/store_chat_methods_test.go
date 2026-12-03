package agentstore

import (
	"context"
	"testing"
)

func TestStore_ChatList(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	seed := func(id, ownerID, agentID string) {
		ch := NewChat()
		ch.SetID(id)
		ch.SetOwnerID(ownerID)
		ch.SetAgentID(agentID)
		ch.SetTitle("title-" + id)
		ch.SetStatus(STATUS_ACTIVE)
		if err := st.ChatCreate(ctx, ch); err != nil {
			t.Fatalf("seed error: %v", err)
		}
	}

	seed("chat-1", "owner-1", "agent-1")
	seed("chat-2", "owner-1", "agent-2")
	seed("chat-3", "owner-2", "agent-1")

	rows, total, err := st.ChatList(ctx, ChatQuery{OwnerID: "owner-1"})
	if err != nil {
		t.Fatalf("ChatList() error = %v", err)
	}
	if total != 2 || len(rows) != 2 {
		t.Fatalf("expected 2 chats for owner-1, got total=%d len=%d", total, len(rows))
	}

	if err := st.ChatSoftDeleteByID(ctx, "chat-1"); err != nil {
		t.Fatalf("ChatSoftDeleteByID() error = %v", err)
	}

	rows2, total2, err := st.ChatList(ctx, ChatQuery{OwnerID: "owner-1"})
	if err != nil {
		t.Fatalf("ChatList() after soft delete error = %v", err)
	}
	if total2 != 1 || len(rows2) != 1 {
		t.Fatalf("expected 1 chat for owner-1 after soft delete, got total=%d len=%d", total2, len(rows2))
	}

	rowsAll, totalAll, err := st.ChatList(ctx, ChatQuery{OwnerID: "owner-1", IncludeSoftDeleted: true})
	if err != nil {
		t.Fatalf("ChatList() include soft deleted error = %v", err)
	}
	if totalAll != 2 || len(rowsAll) != 2 {
		t.Fatalf("expected 2 chats including soft deleted, got total=%d len=%d", totalAll, len(rowsAll))
	}
}

func TestStore_ChatCount(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	seed := func(id, ownerID, agentID string) {
		ch := NewChat()
		ch.SetID(id)
		ch.SetOwnerID(ownerID)
		ch.SetAgentID(agentID)
		ch.SetTitle("title-" + id)
		ch.SetStatus(STATUS_ACTIVE)
		if err := st.ChatCreate(ctx, ch); err != nil {
			t.Fatalf("seed error: %v", err)
		}
	}

	seed("count-chat-1", "owner-1", "agent-1")
	seed("count-chat-2", "owner-1", "agent-2")
	seed("count-chat-3", "owner-2", "agent-1")
	if err := st.ChatSoftDeleteByID(ctx, "count-chat-1"); err != nil {
		t.Fatalf("ChatSoftDeleteByID() seed error = %v", err)
	}

	total, err := st.ChatCount(ctx, ChatQuery{OwnerID: "owner-1"})
	if err != nil {
		t.Fatalf("ChatCount() error = %v", err)
	}
	if total != 1 {
		t.Fatalf("expected 1 chat for owner-1, got total=%d", total)
	}

	totalAll, err := st.ChatCount(ctx, ChatQuery{OwnerID: "owner-1", IncludeSoftDeleted: true})
	if err != nil {
		t.Fatalf("ChatCount() include soft deleted error = %v", err)
	}
	if totalAll != 2 {
		t.Fatalf("expected 2 chats including soft deleted, got total=%d", totalAll)
	}
}
