package api

import (
	"testing"

	"project/internal/testutils"
)

func TestRoutesIncludesAuthAndCatalogRoutes(t *testing.T) {
	application := testutils.Setup(
		testutils.WithAgentStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	routes := Routes(application)
	if len(routes) != 22 {
		t.Fatalf("len(Routes) = %d, want 22", len(routes))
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
		{path: "/api/persona-create"},
		{path: "/api/persona-list"},
		{path: "/api/persona-count"},
		{path: "/api/persona-find-by-id"},
		{path: "/api/persona-update"},
		{path: "/api/persona-soft-delete"},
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
}
