package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/middlewares"
	"project/internal/testutils"

	"github.com/dracory/userstore"
)

func TestRegistrationCompleteTokenLifecycle(t *testing.T) {
	application := setupLoginTestApp()
	once := testutils.TestKey(application.GetConfig())
	payload, _ := json.Marshal(map[string]string{"once": once})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(payload))
	loginReq.Header.Set("Content-Type", "application/json")
	loginOut := NewLoginController(application).Handler(httptest.NewRecorder(), loginReq)

	var loginResponse loginAPIResponse
	if err := json.Unmarshal([]byte(loginOut), &loginResponse); err != nil {
		t.Fatalf("login response is not JSON: %v", err)
	}
	token, _ := loginResponse.Data["token"].(string)
	if token == "" {
		t.Fatalf("login did not return a token: %s", loginOut)
	}
	if loginResponse.Data["needs_registration"] != true {
		t.Fatalf("new user needs_registration = %v, want true", loginResponse.Data["needs_registration"])
	}
	if loginResponse.Data["is_admin"] != false {
		t.Fatalf("new user is_admin = %v, want false", loginResponse.Data["is_admin"])
	}

	protected := func() (*httptest.ResponseRecorder, bool) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		res := httptest.NewRecorder()
		called := false
		middlewares.NewAPIAuthMiddleware(application).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
		})).ServeHTTP(res, req)
		return res, called
	}

	res, called := protected()
	if called || !strings.Contains(res.Body.String(), "registration_incomplete") {
		t.Fatalf("incomplete token reached protected API: called=%v body=%s", called, res.Body.String())
	}

	completeBody, _ := json.Marshal(map[string]string{"first_name": "Ada", "last_name": "Lovelace"})
	completeReq := httptest.NewRequest(http.MethodPost, "/api/auth/registration-complete", bytes.NewReader(completeBody))
	completeReq.Header.Set("Content-Type", "application/json")
	completeReq.Header.Set("Authorization", "Bearer "+token)
	completeRes := httptest.NewRecorder()
	controller := NewRegistrationCompleteController(application)
	middlewares.NewAPIAuthMiddlewareWithOptions(application, middlewares.APIAuthMiddlewareOptions{
		AllowIncompleteRegistration: true,
	}).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(controller.Handler(w, r)))
	})).ServeHTTP(completeRes, completeReq)

	var completeResponse loginAPIResponse
	if err := json.Unmarshal(completeRes.Body.Bytes(), &completeResponse); err != nil {
		t.Fatalf("completion response is not JSON: %v; body %s", err, completeRes.Body.String())
	}
	if completeResponse.Status != "success" || completeResponse.Data["needs_registration"] != false {
		t.Fatalf("unexpected completion response: %s", completeRes.Body.String())
	}

	res, called = protected()
	if !called {
		t.Fatalf("completed token did not reach protected API immediately: %s", res.Body.String())
	}

	// The protected call populated the positive cache. Mutable user state is
	// still reloaded on cache hits: deactivating the user must reject the same
	// token without waiting for cache expiry.
	session, err := application.GetSessionStore().SessionFindByKey(context.Background(), token)
	if err != nil || session == nil {
		t.Fatalf("session lookup = (%v, %v)", session, err)
	}
	user, err := application.GetUserStore().UserFindByID(context.Background(), session.GetUserID())
	if err != nil || user == nil {
		t.Fatalf("user lookup = (%v, %v)", user, err)
	}
	user.SetStatus(userstore.USER_STATUS_INACTIVE)
	if err := application.GetUserStore().UserUpdate(context.Background(), user); err != nil {
		t.Fatalf("deactivate user: %v", err)
	}
	res, called = protected()
	if called || !strings.Contains(res.Body.String(), "User account is not active") {
		t.Fatalf("inactive cached token was not rejected: called=%v body=%s", called, res.Body.String())
	}
}

func TestRegistrationCompleteValidation(t *testing.T) {
	application := setupLoginTestApp()
	user, err := testutils.SeedCompletedUser(application.GetUserStore(), "USER_01")
	if err != nil {
		t.Fatal(err)
	}
	session, err := testutils.SeedSession(application.GetSessionStore(), httptest.NewRequest(http.MethodGet, "/", nil), user, 3600)
	if err != nil {
		t.Fatal(err)
	}

	for _, payload := range []string{
		`{"first_name":"","last_name":"User"}`,
		`{"first_name":"Test","last_name":""}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/registration-complete", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", session.GetKey())
		res := httptest.NewRecorder()
		controller := NewRegistrationCompleteController(application)
		middlewares.NewAPIAuthMiddlewareWithOptions(application, middlewares.APIAuthMiddlewareOptions{
			AllowIncompleteRegistration: true,
		}).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(controller.Handler(w, r)))
		})).ServeHTTP(res, req)
		if !strings.Contains(res.Body.String(), "required field") {
			t.Fatalf("payload %s produced %s", payload, res.Body.String())
		}
	}
}
