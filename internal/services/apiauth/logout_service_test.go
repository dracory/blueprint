package apiauth

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"project/internal/app"
	"project/internal/authadapters"
	"project/internal/testutils"

	"github.com/dracory/sessionstore"
	dracorytest "github.com/dracory/test"
)

type failingSessionFindStore struct {
	sessionstore.StoreInterface
	err error
}

func (s failingSessionFindStore) SessionFindByKey(
	ctx context.Context,
	key string,
	options ...sessionstore.SessionOptionsInterface,
) (sessionstore.SessionInterface, error) {
	return nil, s.err
}

type failingSessionUpdateStore struct {
	sessionstore.StoreInterface
	err error
}

func (s failingSessionUpdateStore) SessionUpdate(
	ctx context.Context,
	session sessionstore.SessionInterface,
) error {
	return s.err
}

func TestLogoutServiceLogoutErrors(t *testing.T) {
	tests := []struct {
		name          string
		configure     func(application app.AppInterface)
		token         string
		seedSession   bool
		expectedError error
	}{
		{
			name: "session store required",
			configure: func(application app.AppInterface) {
				application.SetSessionStore(nil)
			},
			token:         "token",
			expectedError: authadapters.ErrSessionStoreRequired,
		},
		{
			name:          "token required",
			token:         " ",
			expectedError: ErrAuthorizationTokenRequired,
		},
		{
			name: "session lookup failure",
			configure: func(application app.AppInterface) {
				application.SetSessionStore(failingSessionFindStore{
					StoreInterface: application.GetSessionStore(),
					err:            errors.New("database unavailable"),
				})
			},
			token:         "token",
			expectedError: ErrTokenValidationFailed,
		},
		{
			name:        "session update failure",
			seedSession: true,
			configure: func(application app.AppInterface) {
				application.SetSessionStore(failingSessionUpdateStore{
					StoreInterface: application.GetSessionStore(),
					err:            errors.New("update failed"),
				})
			},
			expectedError: ErrLogoutFailed,
		},
		{
			name:  "unknown token succeeds idempotently",
			token: "missing",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			application := testutils.Setup(
				testutils.WithSessionStore(true),
				testutils.WithUserStore(true),
			)

			token := tc.token
			if tc.seedSession {
				user, err := testutils.SeedUser(application.GetUserStore(), dracorytest.USER_01)
				if err != nil {
					t.Fatalf("seed user: %v", err)
				}
				session, err := testutils.SeedSession(
					application.GetSessionStore(),
					httptest.NewRequest("GET", "/", nil),
					user,
					3600,
				)
				if err != nil {
					t.Fatalf("seed session: %v", err)
				}
				token = session.GetKey()
			}

			if tc.configure != nil {
				tc.configure(application)
			}

			err := NewLogoutService(application).Logout(context.Background(), token)
			if tc.expectedError == nil {
				if err != nil {
					t.Fatalf("Logout error = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tc.expectedError) {
				t.Fatalf("error = %v, want errors.Is %v", err, tc.expectedError)
			}
		})
	}
}
