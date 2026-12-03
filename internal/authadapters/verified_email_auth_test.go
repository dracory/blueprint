package authadapters

import (
	"context"
	"errors"
	"testing"
	"time"

	"project/internal/app"
	"project/internal/testutils"

	"github.com/dracory/auth/types"
	"github.com/dracory/auth/utils"
)

func setupVerifiedEmailTestApp() app.AppInterface {
	return testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithUserStore(true),
	)
}

func TestAuthenticateVerifiedEmail(t *testing.T) {
	tests := []struct {
		name          string
		configure     func(application app.AppInterface)
		email         string
		expectedError error
		expectDenied  bool
	}{
		{
			name:  "success creates user and non-remember session",
			email: "person@example.com",
		},
		{
			name: "user store required",
			configure: func(application app.AppInterface) {
				application.SetUserStore(nil)
			},
			email:         "person@example.com",
			expectedError: ErrUserStoreRequired,
		},
		{
			name: "session store required",
			configure: func(application app.AppInterface) {
				application.SetSessionStore(nil)
			},
			email:         "person@example.com",
			expectedError: ErrSessionStoreRequired,
		},
		{
			name: "shared allowlist denies email",
			configure: func(application app.AppInterface) {
				application.GetConfig().SetEmailsAllowedAccess([]string{"allowed@example.com"})
			},
			email:        "person@example.com",
			expectDenied: true,
		},
		{
			name:          "empty email rejected",
			email:         " ",
			expectedError: ErrVerifiedEmailAuthFailed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := setupVerifiedEmailTestApp()
			if tc.configure != nil {
				tc.configure(application)
			}

			result, err := AuthenticateVerifiedEmail(
				application,
				context.Background(),
				tc.email,
				types.UserAuthOptions{UserIp: "127.0.0.1", UserAgent: "test-agent"},
			)

			if tc.expectDenied {
				var denied *EmailNotAllowedError
				if !errors.As(err, &denied) {
					t.Fatalf("error = %v, want EmailNotAllowedError", err)
				}
				return
			}
			if tc.expectedError != nil {
				if !errors.Is(err, tc.expectedError) {
					t.Fatalf("error = %v, want errors.Is %v", err, tc.expectedError)
				}
				return
			}
			if err != nil {
				t.Fatalf("AuthenticateVerifiedEmail error = %v", err)
			}
			if result == nil {
				t.Fatal("result is nil")
			}
			if result.UserID == "" || result.Token == "" {
				t.Fatalf("result credentials empty: %+v", result)
			}

			user, err := application.GetUserStore().UserFindByID(context.Background(), result.UserID)
			if err != nil || user == nil {
				t.Fatalf("created user lookup = (%v, %v), want user", user, err)
			}

			storedSession, err := application.GetSessionStore().SessionFindByKey(context.Background(), result.Token)
			if err != nil || storedSession == nil {
				t.Fatalf("created session lookup = (%v, %v), want session", storedSession, err)
			}
			if storedSession.GetValue() == utils.RememberSessionMarker {
				t.Error("API session must not be a remember-me session")
			}
			if storedSession.GetUserID() != result.UserID {
				t.Errorf("session user ID = %q, want %q", storedSession.GetUserID(), result.UserID)
			}
			if storedSession.GetIPAddress() != "127.0.0.1" {
				t.Errorf("session IP = %q, want 127.0.0.1", storedSession.GetIPAddress())
			}
			if storedSession.GetUserAgent() != "test-agent" {
				t.Errorf("session user agent = %q, want test-agent", storedSession.GetUserAgent())
			}

			expiresIn := time.Until(result.Session.GetExpiresAt())
			if expiresIn < 115*time.Minute || expiresIn > 125*time.Minute {
				t.Errorf("session lifetime = %v, want approximately 2h", expiresIn)
			}
		})
	}
}
