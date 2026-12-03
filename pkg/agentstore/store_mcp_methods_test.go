package agentstore

import (
	"context"
	"testing"
)

func TestStore_McpCreate(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	mcp := NewMcpServer()
	mcp.SetName("Server One")
	mcp.SetTransport("streamable-http")
	mcp.SetBaseURL("http://127.0.0.1:8080")
	mcp.SetEnabled(true)

	if err := st.McpCreate(ctx, mcp); err != nil {
		t.Fatal(err)
	}

	found, err := st.McpFindByID(ctx, mcp.GetID())
	if err != nil {
		t.Fatal(err)
	}
	if found == nil {
		t.Fatal("expected MCP server")
	}
	if found.GetName() != "Server One" {
		t.Fatalf("expected name Server One, got %q", found.GetName())
	}
	if !found.GetEnabled() {
		t.Fatal("expected enabled true")
	}
}

func TestStore_McpUpdate(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	mcp := NewMcpServer()
	mcp.SetName("Original")
	if err := st.McpCreate(ctx, mcp); err != nil {
		t.Fatal(err)
	}

	mcp.SetName("Updated")
	mcp.SetEnabled(true)
	if err := st.McpUpdate(ctx, mcp); err != nil {
		t.Fatal(err)
	}

	found, err := st.McpFindByID(ctx, mcp.GetID())
	if err != nil {
		t.Fatal(err)
	}
	if found.GetName() != "Updated" {
		t.Fatalf("expected Updated, got %q", found.GetName())
	}
	if !found.GetEnabled() {
		t.Fatal("expected enabled true after update")
	}
}

func TestStore_McpUpsert(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	mcp := NewMcpServer()
	mcp.SetName("Original")
	if err := st.McpUpsert(ctx, mcp); err != nil {
		t.Fatal(err)
	}

	mcp.SetName("Upserted")
	if err := st.McpUpsert(ctx, mcp); err != nil {
		t.Fatal(err)
	}

	found, err := st.McpFindByID(ctx, mcp.GetID())
	if err != nil {
		t.Fatal(err)
	}
	if found.GetName() != "Upserted" {
		t.Fatalf("expected Upserted, got %q", found.GetName())
	}
}

func TestStore_McpList(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	m1 := NewMcpServer()
	m1.SetName("One")
	m2 := NewMcpServer()
	m2.SetName("Two")
	m3 := NewMcpServer()
	m3.SetName("Three")

	for _, m := range []McpServerInterface{m1, m2, m3} {
		if err := st.McpCreate(ctx, m); err != nil {
			t.Fatal(err)
		}
	}

	if err := st.McpSoftDeleteByID(ctx, m3.GetID()); err != nil {
		t.Fatal(err)
	}

	list, err := st.McpList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 non-soft-deleted servers, got %d", len(list))
	}
}

func TestStore_McpFindByIDNotFound(t *testing.T) {
	st := NewTestStore(t, NewStoreOptions{})
	ctx := context.Background()

	found, err := st.McpFindByID(ctx, "does-not-exist")
	if err != nil {
		t.Fatal(err)
	}
	if found != nil {
		t.Fatalf("expected nil, got %#v", found)
	}
}
