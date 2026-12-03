package apiauth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"project/internal/app"
	"project/internal/authadapters"
	"project/internal/controllers/auth/shared"

	"github.com/dromara/carbon/v2"
)

var (
	// ErrAuthorizationTokenRequired indicates logout did not receive a token.
	ErrAuthorizationTokenRequired = errors.New("authorization token required")
	// ErrTokenValidationFailed indicates the session store lookup failed.
	ErrTokenValidationFailed = errors.New("failed to validate token")
	// ErrLogoutFailed indicates the session could not be expired.
	ErrLogoutFailed = errors.New("failed to logout")
)

// LogoutService expires API session tokens. Logout is intentionally
// idempotent: unknown or already-expired tokens are successful no-ops.
type LogoutService struct {
	application app.AppInterface
}

// NewLogoutService constructs an API logout service.
func NewLogoutService(application app.AppInterface) *LogoutService {
	return &LogoutService{application: application}
}

// Logout expires token when it exists. It also removes the middleware's
// positive cache entry so the explicit logout takes effect immediately rather
// than after the cache TTL. The token is never logged or included in errors.
func (s *LogoutService) Logout(ctx context.Context, token string) error {
	if s == nil || s.application == nil {
		return errors.New("application is required")
	}
	if s.application.IsDisabledSessionStore() {
		return authadapters.ErrSessionStoreRequired
	}

	token = strings.TrimSpace(token)
	if token == "" {
		return ErrAuthorizationTokenRequired
	}

	session, err := s.application.GetSessionStore().SessionFindByKey(ctx, token)
	if err != nil {
		return fmt.Errorf("%w", ErrTokenValidationFailed)
	}

	if cache := s.application.GetMemoryCache(); cache != nil {
		cache.Delete(shared.APIAuthCacheKey(token))
	}

	if session == nil {
		return nil
	}

	session.SetExpiresAt(carbon.Now(carbon.UTC).AddSeconds(-1).ToDateTimeString(carbon.UTC))
	if err := s.application.GetSessionStore().SessionUpdate(ctx, session); err != nil {
		return fmt.Errorf("%w", ErrLogoutFailed)
	}

	return nil
}
