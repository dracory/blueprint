// Package apiauth contains the token-oriented API authentication flow.
package apiauth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"

	"project/internal/app"
	"project/internal/authadapters"
	"project/internal/helpers"

	"github.com/dracory/auth/types"
	"github.com/dracory/test"
	"github.com/dracory/userstore"
)

// TestEnvironmentEmail is the fixed email returned for the dracory test key.
// It is accepted only when the application environment is exactly "testing".
const TestEnvironmentEmail = "test@test.com"

var (
	// ErrOnceRequired indicates that the login request did not carry a once token.
	ErrOnceRequired = errors.New("once is required")
	// ErrOnceInvalid indicates that the once token could not be verified.
	ErrOnceInvalid = errors.New("once is invalid")
)

// LoginResult is the successful API login result.
type LoginResult struct {
	Token             string
	Email             string
	UserID            string
	NeedsRegistration bool
	IsAdmin           bool
}

// LoginService coordinates provider verification with the shared application
// post-authentication policy. Controllers stay thin and tests can inject a
// fake OnceEmailVerifier so no external AuthKnight call is required.
type LoginService struct {
	application app.AppInterface
	verifier    authadapters.OnceEmailVerifier
}

// NewLoginService constructs the API login service. A nil verifier uses the
// production AuthKnight wire-protocol verifier.
func NewLoginService(application app.AppInterface, verifier authadapters.OnceEmailVerifier) *LoginService {
	if verifier == nil {
		verifier = &authadapters.AuthKnightOnceVerifier{}
	}
	return &LoginService{application: application, verifier: verifier}
}

// Login verifies once, applies the shared allowlist/user/session policy, and
// returns a short-lived non-remember API session token.
func (s *LoginService) Login(ctx context.Context, once string, options types.UserAuthOptions) (*LoginResult, error) {
	if s == nil || s.application == nil {
		return nil, errors.New("application is required")
	}
	if s.application.IsDisabledUserStore() {
		return nil, authadapters.ErrUserStoreRequired
	}
	if s.application.IsDisabledSessionStore() {
		return nil, authadapters.ErrSessionStoreRequired
	}

	once = strings.TrimSpace(once)
	if once == "" {
		return nil, ErrOnceRequired
	}

	email, err := s.emailFromOnce(ctx, once)
	if err != nil {
		return nil, err
	}

	authResult, err := authadapters.AuthenticateVerifiedEmail(
		s.application,
		ctx,
		email,
		options,
	)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token:             authResult.Token,
		Email:             email,
		UserID:            authResult.UserID,
		NeedsRegistration: authResult.NeedsRegistration,
		IsAdmin:           s.isAdmin(ctx, authResult.UserID),
	}, nil
}

// isAdmin computes the cosmetic navigation flag for the static shell. It
// accepts either the direct user role field or the canonical active role
// assignment because legacy/test data exists in both forms. API authorization
// remains authoritative and does not depend on this value.
func (s *LoginService) isAdmin(ctx context.Context, userID string) bool {
	user, err := s.application.GetUserStore().UserFindByID(ctx, userID)
	if err != nil || user == nil {
		return false
	}
	if user.IsAdministrator() || user.IsSuperuser() {
		return true
	}
	return helpers.UserHasAnyActiveRole(ctx, s.application, user,
		userstore.USER_ROLE_ADMINISTRATOR,
		userstore.USER_ROLE_SUPERUSER,
	)
}

// emailFromOnce applies the testing-only dracory key shortcut before using
// the real verifier. The shortcut is impossible outside the testing
// environment because the environment check gates both the comparison and the
// fixed test email return.
func (s *LoginService) emailFromOnce(ctx context.Context, once string) (string, error) {
	cfg := s.application.GetConfig()
	if cfg != nil && cfg.IsEnvTesting() {
		expected := test.TestKey(
			cfg.GetDatabaseDriver(),
			cfg.GetDatabaseHost(),
			cfg.GetDatabasePort(),
			cfg.GetDatabaseName(),
			cfg.GetDatabaseUsername(),
			cfg.GetDatabasePassword(),
		)
		if subtle.ConstantTimeCompare([]byte(once), []byte(expected)) != 1 {
			return "", ErrOnceInvalid
		}
		return TestEnvironmentEmail, nil
	}

	email, err := s.verifier.Verify(ctx, once)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrOnceInvalid, err)
	}

	email = strings.TrimSpace(email)
	if email == "" {
		return "", fmt.Errorf("%w: provider returned an empty email", ErrOnceInvalid)
	}
	return email, nil
}
