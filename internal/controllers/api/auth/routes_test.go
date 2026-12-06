package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/testutils"

	"github.com/dracory/rtr"
)

func TestRoutes(t *testing.T) {
	application := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	routes := Routes(application)
	if len(routes) != 3 {
		t.Fatalf("len(Routes) = %d, want 3", len(routes))
	}

	tests := []struct {
		name   string
		path   string
		method string
	}{
		{name: "API > Auth > Login", path: "/api/auth/login", method: http.MethodPost},
		{name: "API > Auth > Logout", path: "/api/auth/logout", method: http.MethodPost},
		{name: "API > Auth > Registration Complete", path: "/api/auth/registration-complete", method: http.MethodPost},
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
			expectedMiddlewares := 1
			if tc.path == "/api/auth/registration-complete" {
				expectedMiddlewares = 2
			}
			if len(route.GetBeforeMiddlewares()) != expectedMiddlewares {
				t.Errorf("auth route has %d before middlewares, want %d", len(route.GetBeforeMiddlewares()), expectedMiddlewares)
			}
		})
	}
}

func TestRegistrationCompleteRouteIsWiredForIncompleteBearerUsers(t *testing.T) {
	application := testutils.Setup(
		testutils.WithCacheStore(true),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	user, err := testutils.SeedUser(application.GetUserStore(), "incomplete-route-user")
	if err != nil {
		t.Fatal(err)
	}
	session, err := testutils.SeedSession(
		application.GetSessionStore(),
		httptest.NewRequest(http.MethodGet, "/", nil),
		user,
		3600,
	)
	if err != nil {
		t.Fatal(err)
	}

	router := rtr.NewRouter()
	router.AddRoutes(Routes(application))
	req := httptest.NewRequest(http.MethodPost, "/api/auth/registration-complete",
		strings.NewReader("{\"first_name\":\"Route\",\"last_name\":\"User\"}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+session.GetKey())
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	if !strings.Contains(res.Body.String(), "\"status\":\"success\"") {
		t.Fatalf("registration completion route failed: status %d body %s", res.Code, res.Body.String())
	}
	reloaded, err := application.GetUserStore().UserFindByID(context.Background(), user.GetID())
	if err != nil || reloaded == nil {
		t.Fatalf("reload user = (%v, %v)", reloaded, err)
	}
	if reloaded.GetFirstName() != "Route" || reloaded.GetLastName() != "User" {
		t.Fatalf("names = %q/%q", reloaded.GetFirstName(), reloaded.GetLastName())
	}
}

func TestLoginRouteHasEndpointSpecificRateLimit(t *testing.T) {
	application := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	router := rtr.NewRouter()
	router.AddRoutes(Routes(application))

	var last *httptest.ResponseRecorder
	for i := 0; i < 11; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader("{\"once\":\"invalid\"}"))
		req.Header.Set("Content-Type", "application/json")
		last = httptest.NewRecorder()
		router.ServeHTTP(last, req)
	}
	if last.Code != http.StatusTooManyRequests {
		t.Fatalf("11th login status = %d, want 429; body %s", last.Code, last.Body.String())
	}
	if last.Header().Get("Retry-After") == "" {
		t.Fatal("429 response missing Retry-After")
	}
	if !strings.Contains(last.Body.String(), "Too many requests") {
		t.Fatalf("unexpected 429 body: %s", last.Body.String())
	}
}
