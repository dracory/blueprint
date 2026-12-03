package api

import (
	"testing"

	"project/internal/testutils"
)

func TestRoutesIncludesAuthRoutes(t *testing.T) {
	application := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	routes := Routes(application)
	paths := map[string]bool{}
	for _, route := range routes {
		paths[route.GetPath()] = true
	}

	tests := []struct {
		path string
	}{
		{path: "/api/auth/login"},
		{path: "/api/auth/logout"},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			if !paths[tc.path] {
				t.Errorf("route %s is not registered", tc.path)
			}
		})
	}
}
