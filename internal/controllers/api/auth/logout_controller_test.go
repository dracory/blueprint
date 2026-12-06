package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"project/internal/controllers/auth/shared"
	"project/internal/middlewares"
	"project/internal/testutils"

	"github.com/dracory/test"
)

type logoutAPIResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"`
}

func TestLogoutControllerHandler(t *testing.T) {
	tests := []struct {
		name            string
		disableStore    bool
		seedSession     bool
		authorization   func(token string) string
		body            func(token string) string
		expectedStatus  string
		expectedMessage string
		expectExpired   bool
	}{
		{
			name:            "session store required",
			disableStore:    true,
			expectedStatus:  "error",
			expectedMessage: "session store is required",
		},
		{
			name:            "token required",
			expectedStatus:  "error",
			expectedMessage: "authorization token required",
		},
		{
			name: "unknown raw header token is idempotent success",
			authorization: func(token string) string {
				return "missing"
			},
			expectedStatus:  "success",
			expectedMessage: "success",
		},
		{
			name: "unknown bearer header token is idempotent success",
			authorization: func(token string) string {
				return "Bearer missing"
			},
			expectedStatus:  "success",
			expectedMessage: "success",
		},
		{
			name: "unknown JSON body token is idempotent success",
			body: func(token string) string {
				return `{"token":"missing"}`
			},
			expectedStatus:  "success",
			expectedMessage: "success",
		},
		{
			name:        "existing raw header token expires",
			seedSession: true,
			authorization: func(token string) string {
				return token
			},
			expectedStatus:  "success",
			expectedMessage: "success",
			expectExpired:   true,
		},
		{
			name:        "existing bearer header token expires",
			seedSession: true,
			authorization: func(token string) string {
				return "Bearer " + token
			},
			expectedStatus:  "success",
			expectedMessage: "success",
			expectExpired:   true,
		},
		{
			name:        "existing bearer JSON body token expires",
			seedSession: true,
			body: func(token string) string {
				payload, _ := json.Marshal(map[string]string{"token": "Bearer " + token})
				return string(payload)
			},
			expectedStatus:  "success",
			expectedMessage: "success",
			expectExpired:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := testutils.Setup(
				testutils.WithSessionStore(true),
				testutils.WithUserStore(true),
			)
			if tc.disableStore {
				application.SetSessionStore(nil)
			}

			token := ""
			if tc.seedSession {
				user, err := testutils.SeedCompletedUser(application.GetUserStore(), test.USER_01)
				if err != nil {
					t.Fatalf("seed user: %v", err)
				}
				session, err := testutils.SeedSession(
					application.GetSessionStore(),
					httptest.NewRequest(http.MethodGet, "/", nil),
					user,
					3600,
				)
				if err != nil {
					t.Fatalf("seed session: %v", err)
				}
				token = session.GetKey()
			}

			body := ""
			if tc.body != nil {
				body = tc.body(token)
			}
			req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", strings.NewReader(body))
			if body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			if tc.authorization != nil {
				req.Header.Set("Authorization", tc.authorization(token))
			}

			out := NewLogoutController(application).Handler(httptest.NewRecorder(), req)
			var response logoutAPIResponse
			if err := json.Unmarshal([]byte(out), &response); err != nil {
				t.Fatalf("response is not JSON: %v; body: %s", err, out)
			}
			if response.Status != tc.expectedStatus {
				t.Errorf("status = %q, want %q; body %s", response.Status, tc.expectedStatus, out)
			}
			if response.Message != tc.expectedMessage {
				t.Errorf("message = %q, want %q", response.Message, tc.expectedMessage)
			}

			if tc.expectExpired {
				session, err := application.GetSessionStore().SessionFindByKey(req.Context(), token)
				if err != nil {
					t.Fatalf("find logged-out session: %v", err)
				}
				// sessionstore implementations may either return an expired row
				// or treat it as absent. Both prove the token is no longer valid.
				if session != nil && !session.IsExpired() {
					t.Errorf("session = %v, want expired or absent session", session)
				}
			}
		})
	}
}

func TestLogoutControllerClearsMiddlewareCache(t *testing.T) {
	application := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
	user, err := testutils.SeedCompletedUser(application.GetUserStore(), test.USER_01)
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	session, err := testutils.SeedSession(
		application.GetSessionStore(),
		httptest.NewRequest(http.MethodGet, "/", nil),
		user,
		3600,
	)
	if err != nil {
		t.Fatalf("seed session: %v", err)
	}

	// Populate the positive middleware cache before logging out.
	application.GetMemoryCache().Set(
		shared.APIAuthCacheKey(session.GetKey()),
		struct{}{},
		time.Minute,
	)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer "+session.GetKey())
	out := NewLogoutController(application).Handler(httptest.NewRecorder(), req)
	if !strings.Contains(out, `"status":"success"`) {
		t.Fatalf("logout failed: %s", out)
	}

	if item := application.GetMemoryCache().Get(shared.APIAuthCacheKey(session.GetKey())); item != nil {
		t.Error("logout did not clear the API middleware cache entry")
	}

	protectedReq := httptest.NewRequest(http.MethodGet, "/api/protected", nil)
	protectedReq.Header.Set("Authorization", "Bearer "+session.GetKey())
	protectedRes := httptest.NewRecorder()
	nextCalled := false
	middlewares.NewAPIAuthMiddleware(application).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})).ServeHTTP(protectedRes, protectedReq)
	if nextCalled {
		t.Error("logged-out token still authenticated through the API middleware")
	}
}
