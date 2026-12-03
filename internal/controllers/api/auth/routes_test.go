package auth

import (
	"net/http"
	"testing"

	"project/internal/testutils"
)

func TestRoutes(t *testing.T) {
	application := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	routes := Routes(application)
	if len(routes) != 2 {
		t.Fatalf("len(Routes) = %d, want 2", len(routes))
	}

	tests := []struct {
		name   string
		path   string
		method string
	}{
		{name: "API > Auth > Login", path: "/api/auth/login", method: http.MethodPost},
		{name: "API > Auth > Logout", path: "/api/auth/logout", method: http.MethodPost},
	}

	for i, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			route := routes[i]
			if route.GetName() != tc.name {
				t.Errorf("name = %q, want %q", route.GetName(), tc.name)
			}
			if route.GetPath() != tc.path {
				t.Errorf("path = %q, want %q", route.GetPath(), tc.path)
			}
			if route.GetMethod() != tc.method {
				t.Errorf("method = %q, want %q", route.GetMethod(), tc.method)
			}
			if route.GetJSONHandler() == nil {
				t.Error("JSON handler is nil")
			}
			if len(route.GetBeforeMiddlewares()) != 0 {
				t.Errorf("public auth route has %d before middlewares", len(route.GetBeforeMiddlewares()))
			}
		})
	}
}
