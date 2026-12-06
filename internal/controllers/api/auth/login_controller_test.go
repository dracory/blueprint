package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"project/internal/app"
	"project/internal/middlewares"
	"project/internal/testutils"

	"github.com/dracory/api"
	"github.com/dracory/sessionstore"
	"github.com/dracory/userstore"
)

type loginAPIResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"`
}

type failingUserCreateStore struct {
	userstore.StoreInterface
	err error
}

func (s failingUserCreateStore) UserCreate(ctx context.Context, user userstore.UserInterface) error {
	return s.err
}

type failingSessionCreateStore struct {
	sessionstore.StoreInterface
	err error
}

func (s failingSessionCreateStore) SessionCreate(ctx context.Context, session sessionstore.SessionInterface) error {
	return s.err
}

func setupLoginTestApp() app.AppInterface {
	return testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
}

func TestLoginControllerHandler(t *testing.T) {
	tests := []struct {
		name            string
		configure       func(application app.AppInterface)
		body            func(application app.AppInterface) string
		contentType     string
		expectedStatus  string
		expectedMessage string
		expectedEmail   string
		expectToken     bool
	}{
		{
			name: "user store required",
			configure: func(application app.AppInterface) {
				application.SetUserStore(nil)
			},
			body:            func(application app.AppInterface) string { return `{}` },
			contentType:     "application/json",
			expectedStatus:  "error",
			expectedMessage: "user store is required",
		},
		{
			name: "session store required",
			configure: func(application app.AppInterface) {
				application.SetSessionStore(nil)
			},
			body:            func(application app.AppInterface) string { return `{}` },
			contentType:     "application/json",
			expectedStatus:  "error",
			expectedMessage: "session store is required",
		},
		{
			name:            "once required",
			body:            func(application app.AppInterface) string { return `{}` },
			contentType:     "application/json",
			expectedStatus:  "error",
			expectedMessage: "once is required",
		},
		{
			name:            "invalid once rejected in testing without external call",
			body:            func(application app.AppInterface) string { return `{"once":"invalid"}` },
			contentType:     "application/json",
			expectedStatus:  "error",
			expectedMessage: "once is invalid",
		},
		{
			name: "valid JSON test key returns token and test email",
			body: func(application app.AppInterface) string {
				once := testutils.TestKey(application.GetConfig())
				payload, _ := json.Marshal(map[string]string{"once": once})
				return string(payload)
			},
			contentType:     "application/json",
			expectedStatus:  "success",
			expectedMessage: "success",
			expectedEmail:   "test@test.com",
			expectToken:     true,
		},
		{
			name: "valid form test key returns token and test email",
			body: func(application app.AppInterface) string {
				once := testutils.TestKey(application.GetConfig())
				return "once=" + url.QueryEscape(once)
			},
			contentType:     "application/x-www-form-urlencoded",
			expectedStatus:  "success",
			expectedMessage: "success",
			expectedEmail:   "test@test.com",
			expectToken:     true,
		},
		{
			name: "user creation failure maps to v1 error",
			configure: func(application app.AppInterface) {
				application.SetUserStore(failingUserCreateStore{
					StoreInterface: application.GetUserStore(),
					err:            errors.New("insert failed"),
				})
			},
			body: func(application app.AppInterface) string {
				once := testutils.TestKey(application.GetConfig())
				payload, _ := json.Marshal(map[string]string{"once": once})
				return string(payload)
			},
			contentType:     "application/json",
			expectedStatus:  "error",
			expectedMessage: "failed to create user",
		},
		{
			name: "session creation failure maps to v1 error",
			configure: func(application app.AppInterface) {
				application.SetSessionStore(failingSessionCreateStore{
					StoreInterface: application.GetSessionStore(),
					err:            errors.New("insert failed"),
				})
			},
			body: func(application app.AppInterface) string {
				once := testutils.TestKey(application.GetConfig())
				payload, _ := json.Marshal(map[string]string{"once": once})
				return string(payload)
			},
			contentType:     "application/json",
			expectedStatus:  "error",
			expectedMessage: "failed to create session",
		},
		{
			name: "shared email allowlist denies test email",
			configure: func(application app.AppInterface) {
				application.GetConfig().SetEmailsAllowedAccess([]string{"allowed@example.com"})
			},
			body: func(application app.AppInterface) string {
				once := testutils.TestKey(application.GetConfig())
				payload, _ := json.Marshal(map[string]string{"once": once})
				return string(payload)
			},
			contentType:     "application/json",
			expectedStatus:  "error",
			expectedMessage: "Your email is not permitted to access this application",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupLoginTestApp()
			if tc.configure != nil {
				tc.configure(application)
			}

			body := ""
			if tc.body != nil {
				body = tc.body(application)
			}
			req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body))
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			res := httptest.NewRecorder()

			out := NewLoginController(application).Handler(res, req)
			var response loginAPIResponse
			if err := json.Unmarshal([]byte(out), &response); err != nil {
				t.Fatalf("response is not JSON: %v; body: %s", err, out)
			}

			if response.Status != tc.expectedStatus {
				t.Errorf("status = %q, want %q; body %s", response.Status, tc.expectedStatus, out)
			}
			if response.Message != tc.expectedMessage {
				t.Errorf("message = %q, want %q", response.Message, tc.expectedMessage)
			}
			if tc.expectedEmail != "" && response.Data["email"] != tc.expectedEmail {
				t.Errorf("email = %v, want %q", response.Data["email"], tc.expectedEmail)
			}
			if tc.expectToken {
				token, _ := response.Data["token"].(string)
				if token == "" {
					t.Fatal("expected a non-empty session token")
				}
				session, err := application.GetSessionStore().SessionFindByKey(req.Context(), token)
				if err != nil || session == nil {
					t.Fatalf("session lookup = (%v, %v), want persisted session", session, err)
				}
			}
		})
	}
}

func TestLoginControllerTokenLifecycle(t *testing.T) {
	application := setupLoginTestApp()
	once := testutils.TestKey(application.GetConfig())
	payload, err := json.Marshal(map[string]string{"once": once})
	if err != nil {
		t.Fatalf("marshal login payload: %v", err)
	}

	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(payload))
	loginReq.Header.Set("Content-Type", "application/json")
	loginOut := NewLoginController(application).Handler(httptest.NewRecorder(), loginReq)

	var loginResponse loginAPIResponse
	if err := json.Unmarshal([]byte(loginOut), &loginResponse); err != nil {
		t.Fatalf("login response is not JSON: %v", err)
	}
	if loginResponse.Status != "success" {
		t.Fatalf("login failed: %s", loginOut)
	}
	token, _ := loginResponse.Data["token"].(string)
	if token == "" {
		t.Fatal("login did not return a token")
	}

	session, err := application.GetSessionStore().SessionFindByKey(loginReq.Context(), token)
	if err != nil || session == nil {
		t.Fatalf("session lookup = (%v, %v), want persisted session", session, err)
	}

	// The token exists before registration completion, but protected APIs
	// must hard-block it until first/last names are present.
	incompleteReq := httptest.NewRequest(http.MethodGet, "/protected", nil)
	incompleteReq.Header.Set("Authorization", token)
	incompleteRes := httptest.NewRecorder()
	incompleteCalled := false
	middlewares.NewAPIAuthMiddleware(application).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		incompleteCalled = true
	})).ServeHTTP(incompleteRes, incompleteReq)
	if incompleteCalled || !strings.Contains(incompleteRes.Body.String(), "registration_incomplete") {
		t.Fatalf("incomplete user was not hard-blocked: called=%v body=%s", incompleteCalled, incompleteRes.Body.String())
	}

	user, err := application.GetUserStore().UserFindByID(loginReq.Context(), session.GetUserID())
	if err != nil || user == nil {
		t.Fatalf("user lookup = (%v, %v), want persisted user", user, err)
	}
	user.SetFirstName("Test")
	user.SetLastName("User")
	if err := application.GetUserStore().UserUpdate(loginReq.Context(), user); err != nil {
		t.Fatalf("complete registration: %v", err)
	}

	expiresIn := time.Until(session.GetExpiresAtCarbon().StdTime())
	if expiresIn < 115*time.Minute || expiresIn > 125*time.Minute {
		t.Errorf("testing session lifetime = %v, want approximately 2h", expiresIn)
	}

	authTests := []struct {
		name   string
		header string
	}{
		{name: "raw token", header: token},
		{name: "bearer token", header: "Bearer " + token},
	}

	for _, tc := range authTests {
		t.Run("middleware accepts "+tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			req.Header.Set("Authorization", tc.header)
			res := httptest.NewRecorder()
			called := false

			middlewares.NewAPIAuthMiddleware(application).GetHandler()(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					called = true
					w.WriteHeader(http.StatusOK)
				}),
			).ServeHTTP(res, req)

			if !called {
				t.Fatalf("protected handler was not called; body %s", res.Body.String())
			}
		})
	}

	logoutReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logoutReq.Header.Set("Authorization", "Bearer "+token)
	logoutOut := NewLogoutController(application).Handler(httptest.NewRecorder(), logoutReq)
	if logoutOut != api.Success("success").ToString() {
		t.Fatalf("logout response = %q, want success", logoutOut)
	}

	reqAfterLogout := httptest.NewRequest(http.MethodGet, "/protected", nil)
	reqAfterLogout.Header.Set("Authorization", token)
	resAfterLogout := httptest.NewRecorder()
	calledAfterLogout := false
	middlewares.NewAPIAuthMiddleware(application).GetHandler()(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calledAfterLogout = true
		}),
	).ServeHTTP(resAfterLogout, reqAfterLogout)

	if calledAfterLogout {
		t.Fatal("logged-out token still authenticated the protected endpoint")
	}
	expected := api.Error("Invalid or expired token").ToString()
	if resAfterLogout.Body.String() != expected {
		t.Errorf("post-logout body = %q, want %q", resAfterLogout.Body.String(), expected)
	}
}

func TestLoginControllerDoesNotLogCredentials(t *testing.T) {
	application := setupLoginTestApp()
	var logs bytes.Buffer
	application.SetLogger(slog.New(slog.NewTextHandler(&logs, nil)))

	once := testutils.TestKey(application.GetConfig())
	payload, err := json.Marshal(map[string]string{"once": once})
	if err != nil {
		t.Fatalf("marshal login payload: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	out := NewLoginController(application).Handler(httptest.NewRecorder(), req)
	var response loginAPIResponse
	if err := json.Unmarshal([]byte(out), &response); err != nil {
		t.Fatalf("login response is not JSON: %v", err)
	}
	token, _ := response.Data["token"].(string)
	if token == "" {
		t.Fatalf("login did not return a token: %s", out)
	}

	logOutput := logs.String()
	if strings.Contains(logOutput, token) {
		t.Error("logs contain the session token")
	}
	if strings.Contains(logOutput, once) {
		t.Error("logs contain the once credential")
	}
}
