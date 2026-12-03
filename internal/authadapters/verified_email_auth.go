package authadapters

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"project/internal/app"

	"github.com/dracory/auth/types"
)

// Errors returned by AuthenticateVerifiedEmail. They are wrapped with the
// underlying cause where useful, so callers should use errors.Is/As rather
// than comparing error strings.
var (
	ErrUserStoreRequired       = errors.New("user store is required")
	ErrSessionStoreRequired    = errors.New("session store is required")
	ErrUserFindOrCreateFailed  = errors.New("user find or create failed")
	ErrUserNotFound            = errors.New("user not found")
	ErrUserInactive            = errors.New(types.MsgUserInactive)
	ErrSessionCreateFailed     = errors.New("session create failed")
	ErrVerifiedEmailAuthFailed = errors.New("verified email authentication failed")
)

// EmailNotAllowedError carries the user-safe denial message produced by the
// shared email allowlist rule.
type EmailNotAllowedError struct {
	DenyMessage string
}

// Error returns the user-safe allowlist denial message.
func (e *EmailNotAllowedError) Error() string {
	if e == nil || strings.TrimSpace(e.DenyMessage) == "" {
		return types.MsgInvalidCredentials
	}
	return e.DenyMessage
}

// VerifiedEmailAuthResult is the credential material issued after a verified
// email passes the shared post-authentication policy pipeline.
type VerifiedEmailAuthResult struct {
	UserID  string
	Token   string
	Session types.SessionInterface
}

// AuthenticateVerifiedEmail runs the project's shared post-authentication
// policy for an email whose ownership has already been verified by an external
// provider: allowlist, find-or-create user, active-user check, and short-lived
// non-remember session creation.
//
// The hooks are the same closures used by the browser authentication flows.
// Unlike the browser pipeline this function deliberately does not write
// cookies or compute redirects; token-based API callers need the session key
// instead. Remember-me sessions are never issued here.
func AuthenticateVerifiedEmail(application app.AppInterface, ctx context.Context, email string, options types.UserAuthOptions) (*VerifiedEmailAuthResult, error) {
	if application == nil {
		return nil, errors.New("application is required")
	}
	if application.IsDisabledUserStore() {
		return nil, ErrUserStoreRequired
	}
	if application.IsDisabledSessionStore() {
		return nil, ErrSessionStoreRequired
	}

	email = strings.TrimSpace(email)
	if email == "" {
		return nil, fmt.Errorf("%w: email is required", ErrVerifiedEmailAuthFailed)
	}

	sessions := &SessionStoreAdapter{Store: application.GetSessionStore()}
	hooks := postAuthHooks(application, sessions)

	if hooks.EmailAllowed != nil {
		allowed, denyMessage := hooks.EmailAllowed(ctx, email)
		if !allowed {
			return nil, &EmailNotAllowedError{DenyMessage: denyMessage}
		}
	}

	if hooks.UserFindByEmailOrCreate == nil {
		return nil, fmt.Errorf("%w: user find-or-create hook is missing", ErrVerifiedEmailAuthFailed)
	}

	userID, err := hooks.UserFindByEmailOrCreate(ctx, email, options)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUserFindOrCreateFailed, err)
	}
	if userID == "" {
		return nil, ErrUserNotFound
	}

	if hooks.UserIsActive != nil && !hooks.UserIsActive(ctx, userID, options) {
		return nil, ErrUserInactive
	}

	if hooks.SessionCreate == nil {
		return nil, fmt.Errorf("%w: session create hook is missing", ErrVerifiedEmailAuthFailed)
	}

	session, err := hooks.SessionCreate(ctx, userID, options)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSessionCreateFailed, err)
	}
	if session == nil || session.GetKey() == "" {
		return nil, ErrSessionCreateFailed
	}

	return &VerifiedEmailAuthResult{
		UserID:  userID,
		Token:   session.GetKey(),
		Session: session,
	}, nil
}
