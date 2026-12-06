package middlewares

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	apppkg "project/internal/app"
	"project/internal/config"
	"project/internal/testutils"

	"github.com/dracory/api"
	"github.com/dracory/sessionstore"
	"github.com/dracory/test"
	"github.com/dracory/userstore"
)

func seedCompletedAPIUser(t *testing.T, app apppkg.AppInterface, userID string) userstore.UserInterface {
	t.Helper()
	user, err := testutils.SeedUser(app.GetUserStore(), userID)
	if err != nil {
		t.Fatalf("failed to seed user: %v", err)
	}
	user.SetFirstName("Test")
	user.SetLastName("User")
	if err := app.GetUserStore().UserUpdate(context.Background(), user); err != nil {
		t.Fatalf("failed to complete user registration: %v", err)
	}
	return user
}

func TestAPIAuthMiddleware_MissingAuthorizationHeader(t *testing.T) {
	app := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	middleware := NewAPIAuthMiddleware(app).GetHandler()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	res := httptest.NewRecorder()
	nextCalled := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	middleware(next).ServeHTTP(res, req)

	if nextCalled {
		t.Error("next handler should not be called when token is missing")
	}
	expected := api.Error("Authorization token required").ToString()
	if res.Body.String() != expected {
		t.Errorf("Expected body '%s', got '%s'", expected, res.Body.String())
	}
}

func TestAPIAuthMiddleware_InvalidToken(t *testing.T) {
	app := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	middleware := NewAPIAuthMiddleware(app).GetHandler()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "invalid-token")
	res := httptest.NewRecorder()
	nextCalled := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	middleware(next).ServeHTTP(res, req)

	if nextCalled {
		t.Error("next handler should not be called for invalid token")
	}
	expected := api.Error("Invalid or expired token").ToString()
	if res.Body.String() != expected {
		t.Errorf("Expected body '%s', got '%s'", expected, res.Body.String())
	}
}

func TestAPIAuthMiddleware_ExpiredSession(t *testing.T) {
	app := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	user := seedCompletedAPIUser(t, app, test.USER_01)

	session, err := testutils.SeedSession(app.GetSessionStore(), httptest.NewRequest(http.MethodGet, "/", nil), user, -60)
	if err != nil {
		t.Fatalf("failed to seed session: %v", err)
	}

	middleware := NewAPIAuthMiddleware(app).GetHandler()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", session.GetKey())
	res := httptest.NewRecorder()
	nextCalled := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	middleware(next).ServeHTTP(res, req)

	if nextCalled {
		t.Error("next handler should not be called for expired session")
	}
	expected := api.Error("Invalid or expired token").ToString()
	if res.Body.String() != expected {
		t.Errorf("Expected body '%s', got '%s'", expected, res.Body.String())
	}
}

func TestAPIAuthMiddleware_SessionMissingUser(t *testing.T) {
	app := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	baseReq := httptest.NewRequest(http.MethodGet, "/", nil)
	session := sessionstore.NewSession().
		SetUserID("").
		SetUserAgent(baseReq.UserAgent()).
		SetIPAddress("127.0.0.1").
		SetExpiresAt(time.Now().Add(time.Hour).UTC().Format("2006-01-02 15:04:05"))

	sessionStore := app.GetSessionStore()
	if sessionStore == nil {
		t.Fatal("session store is nil")
	}
	if err := sessionStore.SessionCreate(baseReq.Context(), session); err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	middleware := NewAPIAuthMiddleware(app).GetHandler()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", session.GetKey())
	res := httptest.NewRecorder()
	nextCalled := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	middleware(next).ServeHTTP(res, req)

	if nextCalled {
		t.Error("next handler should not be called when session is missing user")
	}
	expected := api.Error("Session missing user").ToString()
	if res.Body.String() != expected {
		t.Errorf("Expected body '%s', got '%s'", expected, res.Body.String())
	}
}

func TestAPIAuthMiddleware_UserNotFound(t *testing.T) {
	app := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	userStore := app.GetUserStore()
	user, err := testutils.SeedUser(userStore, test.USER_01)
	if err != nil {
		t.Fatalf("failed to seed user: %v", err)
	}

	session, err := testutils.SeedSession(app.GetSessionStore(), httptest.NewRequest(http.MethodGet, "/", nil), user, 3600)
	if err != nil {
		t.Fatalf("failed to seed session: %v", err)
	}

	if err := userStore.UserDelete(context.Background(), user); err != nil {
		t.Fatalf("failed to delete user: %v", err)
	}

	middleware := NewAPIAuthMiddleware(app).GetHandler()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", session.GetKey())
	res := httptest.NewRecorder()
	nextCalled := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	middleware(next).ServeHTTP(res, req)

	if nextCalled {
		t.Error("next handler should not be called when user is missing")
	}
	expected := api.Error("User not found").ToString()
	if res.Body.String() != expected {
		t.Errorf("Expected body '%s', got '%s'", expected, res.Body.String())
	}
}

func TestAPIAuthMiddleware_Success(t *testing.T) {
	app := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	user := seedCompletedAPIUser(t, app, test.USER_01)

	session, err := testutils.SeedSession(app.GetSessionStore(), httptest.NewRequest(http.MethodGet, "/", nil), user, 3600)
	if err != nil {
		t.Fatalf("failed to seed session: %v", err)
	}

	middleware := NewAPIAuthMiddleware(app).GetHandler()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", session.GetKey())
	res := httptest.NewRecorder()
	nextCalled := false
	var ctxSession sessionstore.SessionInterface
	var ctxUser userstore.UserInterface

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		var ok bool
		ctxSession, ok = r.Context().Value(config.APIAuthenticatedSessionContextKey{}).(sessionstore.SessionInterface)
		if !ok {
			t.Error("session should be in request context")
		}
		ctxUser, ok = r.Context().Value(config.APIAuthenticatedUserContextKey{}).(userstore.UserInterface)
		if !ok {
			t.Error("user should be in request context")
		}
		w.WriteHeader(http.StatusOK)
	})

	middleware(next).ServeHTTP(res, req)

	if !nextCalled {
		t.Error("next handler should be called when authentication succeeds")
	}
	if ctxSession != nil {
		if session.GetKey() != ctxSession.GetKey() {
			t.Errorf("context session key should match: expected %s, got %s", session.GetKey(), ctxSession.GetKey())
		}
	}
	if ctxUser != nil {
		if user.GetID() != ctxUser.GetID() {
			t.Errorf("context user id should match: expected %s, got %s", user.GetID(), ctxUser.GetID())
		}
	}
	if res.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, res.Result().StatusCode)
	}
}

func TestAPIAuthMiddleware_RememberSessionRejected(t *testing.T) {
	app := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)

	user, err := testutils.SeedUser(app.GetUserStore(), test.USER_01)
	if err != nil {
		t.Fatalf("failed to seed user: %v", err)
	}

	// Remember sessions must never act as API tokens.
	session := seedRememberSession(t, app, user, 30*24*3600)

	middleware := NewAPIAuthMiddleware(app).GetHandler()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", session.GetKey())
	res := httptest.NewRecorder()
	nextCalled := false

	middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})).ServeHTTP(res, req)

	if nextCalled {
		t.Error("next handler should not be called for a remember session token")
	}
	expected := api.Error("Invalid or expired token").ToString()
	if res.Body.String() != expected {
		t.Errorf("Expected body '%s', got '%s'", expected, res.Body.String())
	}
}

func TestAPIAuthMiddleware_DisabledStoresRejected(t *testing.T) {
	tests := []struct {
		name            string
		configure       func(application apppkg.AppInterface)
		expectedMessage string
	}{
		{
			name: "session store disabled",
			configure: func(application apppkg.AppInterface) {
				application.SetSessionStore(nil)
			},
			expectedMessage: "session store is required",
		},
		{
			name: "user store disabled",
			configure: func(application apppkg.AppInterface) {
				application.SetUserStore(nil)
			},
			expectedMessage: "user store is required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := testutils.Setup(
				testutils.WithSessionStore(true),
				testutils.WithUserStore(true),
			)
			tc.configure(app)

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", "token")
			res := httptest.NewRecorder()
			nextCalled := false

			NewAPIAuthMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
			})).ServeHTTP(res, req)

			if nextCalled {
				t.Error("next handler should not be called when a required store is disabled")
			}
			expected := api.Error(tc.expectedMessage).ToString()
			if res.Body.String() != expected {
				t.Errorf("body = %q, want %q", res.Body.String(), expected)
			}
		})
	}
}

func TestAPIAuthMiddleware_AuthorizationTokenForms(t *testing.T) {
	tests := []struct {
		name          string
		authorization func(token string) string
		wantAllowed   bool
	}{
		{
			name: "raw token accepted",
			authorization: func(token string) string {
				return token
			},
			wantAllowed: true,
		},
		{
			name: "bearer token accepted",
			authorization: func(token string) string {
				return "Bearer " + token
			},
			wantAllowed: true,
		},
		{
			name: "lowercase bearer scheme accepted",
			authorization: func(token string) string {
				return "bearer " + token
			},
			wantAllowed: true,
		},
		{
			name: "bearer token with surrounding whitespace accepted",
			authorization: func(token string) string {
				return "  Bearer   " + token + "  "
			},
			wantAllowed: true,
		},
		{
			name: "empty bearer token rejected",
			authorization: func(token string) string {
				return "Bearer "
			},
			wantAllowed: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := testutils.Setup(
				testutils.WithSessionStore(true),
				testutils.WithUserStore(true),
			)

			user := seedCompletedAPIUser(t, app, test.USER_01)
			session, err := testutils.SeedSession(
				app.GetSessionStore(),
				httptest.NewRequest(http.MethodGet, "/", nil),
				user,
				3600,
			)
			if err != nil {
				t.Fatalf("failed to seed session: %v", err)
			}

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", tc.authorization(session.GetKey()))
			res := httptest.NewRecorder()
			nextCalled := false

			NewAPIAuthMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusOK)
			})).ServeHTTP(res, req)

			if nextCalled != tc.wantAllowed {
				t.Errorf("next called = %v, want %v; body %s", nextCalled, tc.wantAllowed, res.Body.String())
			}
		})
	}
}
