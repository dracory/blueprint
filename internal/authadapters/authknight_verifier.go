package authadapters

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/dracory/auth/authknight"
)

const defaultHTTPTimeout = 10 * time.Second

// OnceEmailVerifier verifies a provider-issued one-time token and returns the
// verified email address.
type OnceEmailVerifier interface {
	Verify(ctx context.Context, once string) (string, error)
}

// AuthKnightOnceVerifier adapts the exported dracory/auth AuthKnight verifier
// to the small interface used by the API login service. BaseURL and
// HTTPClient remain injectable so tests can use httptest servers; zero-value
// fields use the production provider and bounded timeout.
type AuthKnightOnceVerifier struct {
	BaseURL    string
	HTTPClient *http.Client
	Timeout    time.Duration
}

// Verify exchanges once with AuthKnight and returns the verified email. The
// wire protocol and form encoding are owned by the upstream authknight
// package rather than duplicated here.
func (v *AuthKnightOnceVerifier) Verify(ctx context.Context, once string) (string, error) {
	if v == nil {
		v = &AuthKnightOnceVerifier{}
	}

	timeout := v.Timeout
	if timeout <= 0 {
		timeout = defaultHTTPTimeout
	}

	options := []authknight.Option{authknight.WithHTTPTimeout(timeout)}
	if strings.TrimSpace(v.BaseURL) != "" {
		options = append(options, authknight.WithBaseURL(v.BaseURL))
	}
	if v.HTTPClient != nil {
		options = append(options, authknight.WithHTTPClient(v.HTTPClient))
	}

	identity, err := authknight.NewVerifier(options...).VerifyToken(ctx, once)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(identity.Email), nil
}
