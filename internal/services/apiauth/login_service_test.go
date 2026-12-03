package apiauth

import (
	"context"
	"errors"
	"testing"

	"project/internal/app"
	"project/internal/authadapters"
	"project/internal/testutils"

	"github.com/dracory/auth/types"
	"github.com/dracory/userstore"
)

type fakeOnceVerifier struct {
	email string
	err   error
	calls int
}

func (f *fakeOnceVerifier) Verify(ctx context.Context, once string) (string, error) {
	f.calls++
	return f.email, f.err
}

func setupServiceTestApp(t *testing.T, environment string) app.AppInterface {
	t.Helper()
	cfg := testutils.DefaultConf()
	cfg.SetAppEnv(environment)
	return testutils.Setup(
		testutils.WithCfg(cfg),
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
}

func TestLoginServiceLogin(t *testing.T) {
	tests := []struct {
		name          string
		environment   string
		once          func(application app.AppInterface) string
		verifier      *fakeOnceVerifier
		expectedEmail string
		expectedError error
		expectedCalls int
	}{
		{
			name:        "testing environment accepts dracory test key without external verifier",
			environment: "testing",
			once: func(application app.AppInterface) string {
				return testutils.TestKey(application.GetConfig())
			},
			verifier:      &fakeOnceVerifier{err: errors.New("external verifier must not be called")},
			expectedEmail: TestEnvironmentEmail,
			expectedCalls: 0,
		},
		{
			name:          "testing environment rejects invalid once without external verifier",
			environment:   "testing",
			once:          func(application app.AppInterface) string { return "invalid" },
			verifier:      &fakeOnceVerifier{email: "external@example.com"},
			expectedError: ErrOnceInvalid,
			expectedCalls: 0,
		},
		{
			name:          "production delegates once verification",
			environment:   "production",
			once:          func(application app.AppInterface) string { return "provider-once" },
			verifier:      &fakeOnceVerifier{email: "person@example.com"},
			expectedEmail: "person@example.com",
			expectedCalls: 1,
		},
		{
			name:        "production test key has no special meaning",
			environment: "production",
			once: func(application app.AppInterface) string {
				return testutils.TestKey(application.GetConfig())
			},
			verifier:      &fakeOnceVerifier{err: errors.New("provider rejected token")},
			expectedError: ErrOnceInvalid,
			expectedCalls: 1,
		},
		{
			name:          "provider verifier failure maps to invalid once",
			environment:   "production",
			once:          func(application app.AppInterface) string { return "provider-once" },
			verifier:      &fakeOnceVerifier{err: errors.New("provider unavailable")},
			expectedError: ErrOnceInvalid,
			expectedCalls: 1,
		},
		{
			name:          "provider empty email maps to invalid once",
			environment:   "production",
			once:          func(application app.AppInterface) string { return "provider-once" },
			verifier:      &fakeOnceVerifier{email: "  "},
			expectedError: ErrOnceInvalid,
			expectedCalls: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupServiceTestApp(t, tc.environment)
			service := NewLoginService(application, tc.verifier)
			result, err := service.Login(context.Background(), tc.once(application), types.UserAuthOptions{})

			if tc.expectedError != nil {
				if !errors.Is(err, tc.expectedError) {
					t.Fatalf("error = %v, want errors.Is %v", err, tc.expectedError)
				}
			} else if err != nil {
				t.Fatalf("Login error = %v, want nil", err)
			}

			if tc.verifier.calls != tc.expectedCalls {
				t.Errorf("verifier calls = %d, want %d", tc.verifier.calls, tc.expectedCalls)
			}
			if tc.expectedError == nil {
				if result == nil {
					t.Fatal("result is nil")
				}
				if result.Email != tc.expectedEmail {
					t.Errorf("email = %q, want %q", result.Email, tc.expectedEmail)
				}
				if result.Token == "" {
					t.Error("token is empty")
				}
			}
		})
	}
}

func TestLoginServiceSharedPolicyErrors(t *testing.T) {
	tests := []struct {
		name          string
		configure     func(application app.AppInterface)
		expectedError error
		expectDenied  bool
	}{
		{
			name: "user store required",
			configure: func(application app.AppInterface) {
				application.SetUserStore(nil)
			},
			expectedError: authadapters.ErrUserStoreRequired,
		},
		{
			name: "session store required",
			configure: func(application app.AppInterface) {
				application.SetSessionStore(nil)
			},
			expectedError: authadapters.ErrSessionStoreRequired,
		},
		{
			name: "allowlist denial uses shared rule",
			configure: func(application app.AppInterface) {
				application.GetConfig().SetEmailsAllowedAccess([]string{"allowed@example.com"})
			},
			expectDenied: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupServiceTestApp(t, "testing")
			tc.configure(application)
			service := NewLoginService(application, &fakeOnceVerifier{})
			once := testutils.TestKey(application.GetConfig())

			_, err := service.Login(context.Background(), once, types.UserAuthOptions{})
			if tc.expectDenied {
				var denied *authadapters.EmailNotAllowedError
				if !errors.As(err, &denied) {
					t.Fatalf("error = %v, want EmailNotAllowedError", err)
				}
				return
			}
			if !errors.Is(err, tc.expectedError) {
				t.Fatalf("error = %v, want errors.Is %v", err, tc.expectedError)
			}
		})
	}
}

func TestLoginServiceOnceRequired(t *testing.T) {
	application := setupServiceTestApp(t, "testing")
	service := NewLoginService(application, &fakeOnceVerifier{})
	_, err := service.Login(context.Background(), "  ", types.UserAuthOptions{})
	if !errors.Is(err, ErrOnceRequired) {
		t.Fatalf("error = %v, want ErrOnceRequired", err)
	}
}

func TestLoginServiceInactiveUserRejected(t *testing.T) {
	application := setupServiceTestApp(t, "testing")
	service := NewLoginService(application, &fakeOnceVerifier{})
	once := testutils.TestKey(application.GetConfig())

	first, err := service.Login(context.Background(), once, types.UserAuthOptions{})
	if err != nil {
		t.Fatalf("initial Login error = %v", err)
	}
	user, err := application.GetUserStore().UserFindByID(context.Background(), first.UserID)
	if err != nil || user == nil {
		t.Fatalf("created user lookup = (%v, %v)", user, err)
	}
	user.SetStatus(userstore.USER_STATUS_INACTIVE)
	if err := application.GetUserStore().UserUpdate(context.Background(), user); err != nil {
		t.Fatalf("deactivate user: %v", err)
	}

	_, err = service.Login(context.Background(), once, types.UserAuthOptions{})
	if !errors.Is(err, authadapters.ErrUserInactive) {
		t.Fatalf("error = %v, want ErrUserInactive", err)
	}
}
