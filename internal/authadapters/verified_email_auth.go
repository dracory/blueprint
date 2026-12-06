package authadapters

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"project/internal/app"

	"github.com/dracory/auth"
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
	UserID            string
	Token             string
	Session           types.SessionInterface
	NeedsRegistration bool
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

	if hooks.UserFindByEmailOrCreate == nil {
		return nil, fmt.Errorf("%w: user find-or-create hook is missing", ErrVerifiedEmailAuthFailed)
	}
	if hooks.SessionCreate == nil {
		return nil, fmt.Errorf("%w: session create hook is missing", ErrVerifiedEmailAuthFailed)
	}

	result, err := auth.PostAuth(ctx, email, options, hooks)
	if err != nil {
		return nil, verifiedEmailPostAuthError(err)
	}
	if result == nil || result.UserID == "" {
		return nil, ErrUserNotFound
	}
	if result.Session == nil || result.Token == "" {
		return nil, ErrSessionCreateFailed
	}

	return &VerifiedEmailAuthResult{
		UserID:            result.UserID,
		Token:             result.Token,
		Session:           result.Session,
		NeedsRegistration: result.NeedsRegistration,
	}, nil
}

// verifiedEmailPostAuthError maps the exported pipeline's staged errors back
// onto the API adapter's stable sentinel errors. This keeps the v1 public
// error mapping intact while the upstream pipeline owns the policy ordering.
func verifiedEmailPostAuthError(err error) error {
	stage, ok := types.PostAuthErrorStage(err)
	if !ok {
		return fmt.Errorf("%w: %v", ErrVerifiedEmailAuthFailed, err)
	}

	var postAuthErr *types.PostAuthError
	_ = errors.As(err, &postAuthErr)
	cause := error(nil)
	if postAuthErr != nil {
		cause = postAuthErr.Unwrap()
	}

	switch stage {
	case types.PostAuthStageEmailAllowed:
		return &EmailNotAllowedError{DenyMessage: err.Error()}
	case types.PostAuthStageUserFindOrCreate:
		if cause != nil {
			return fmt.Errorf("%w: %v", ErrUserFindOrCreateFailed, cause)
		}
		return ErrUserFindOrCreateFailed
	case types.PostAuthStageUserActive:
		return ErrUserInactive
	case types.PostAuthStageSessionCreate:
		if cause != nil {
			return fmt.Errorf("%w: %v", ErrSessionCreateFailed, cause)
		}
		return ErrSessionCreateFailed
	default:
		return fmt.Errorf("%w: %v", ErrVerifiedEmailAuthFailed, err)
	}
}
