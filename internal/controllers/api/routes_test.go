package api

import (
	"testing"

	"project/internal/testutils"
)

func TestRoutesIncludesAuthCatalogAndChatRoutes(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	routes := Routes(application)
	if len(routes) != 39 {
		t.Fatalf("len(Routes) = %d, want 39", len(routes))
	}
	paths := map[string]bool{}
	for _, route := range routes {
		paths[route.GetPath()] = true
	}

	tests := []struct {
		path string
	}{
		{path: "/api/auth/login"},
		{path: "/api/auth/logout"},
		{path: "/api/provider-create"},
		{path: "/api/provider-list"},
		{path: "/api/provider-find-by-id"},
		{path: "/api/provider-update"},
		{path: "/api/provider-soft-delete"},
		{path: "/api/model-create"},
		{path: "/api/model-list"},
		{path: "/api/model-find-by-id"},
		{path: "/api/model-update"},
		{path: "/api/model-soft-delete"},
		{path: "/api/openrouter-sync-models"},
		{path: "/api/persona-create"},
		{path: "/api/persona-list"},
		{path: "/api/persona-count"},
		{path: "/api/persona-find-by-id"},
		{path: "/api/persona-update"},
		{path: "/api/persona-soft-delete"},
		{path: "/api/chat-create"},
		{path: "/api/chat-list"},
		{path: "/api/chat-count"},
		{path: "/api/chat-find-by-id"},
		{path: "/api/chat-update"},
		{path: "/api/chat-soft-delete"},
		{path: "/api/chat-message-create"},
		{path: "/api/chat-message-list"},
		{path: "/api/chat-message-update"},
		{path: "/api/chat-message-soft-delete"},
		{path: "/api/mcp-create"},
		{path: "/api/mcp-list"},
		{path: "/api/mcp-update"},
		{path: "/api/mcp-soft-delete"},
		{path: "/api/mcp-tool-list"},
		{path: "/api/mcp-tool-call"},
		{path: "/api/prompt-create"},
		{path: "/api/prompt-list"},
		{path: "/api/prompt-update"},
		{path: "/api/prompt-soft-delete"},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			if !paths[tc.path] {
				t.Errorf("route %s is not registered", tc.path)
			}
		})
	}

	for _, path := range []string{"/api/chat-completion", "/api/chat-message-regenerate"} {
		if paths[path] {
			t.Errorf("orchestration route %s must remain unregistered until T09", path)
		}
	}
}
