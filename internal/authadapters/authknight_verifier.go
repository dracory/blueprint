package authadapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultAuthKnightBaseURL = "https://authknight.com"
	authKnightWhoPath        = "/api/who"
	defaultHTTPTimeout       = 10 * time.Second
)

// OnceEmailVerifier verifies a provider-issued one-time token and returns the
// verified email address.
type OnceEmailVerifier interface {
	Verify(ctx context.Context, once string) (string, error)
}

// AuthKnightOnceVerifier implements the AuthKnight /api/who wire protocol.
// The base URL and client are fields so tests can use httptest servers; the
// zero-value fields default to the real provider and a bounded HTTP client.
type AuthKnightOnceVerifier struct {
	BaseURL    string
	HTTPClient *http.Client
	Timeout    time.Duration
}

type authKnightWhoResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Email string `json:"email"`
	} `json:"data"`
}

// Verify exchanges once with AuthKnight and returns the verified email. The
// credential is sent only in the POST form, matching the dracory/auth browser
// flow and avoiding v1's unnecessary credential-bearing query string.
func (v *AuthKnightOnceVerifier) Verify(ctx context.Context, once string) (string, error) {
	baseURL := strings.TrimRight(v.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultAuthKnightBaseURL
	}

	timeout := v.Timeout
	if timeout <= 0 {
		timeout = defaultHTTPTimeout
	}

	client := v.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}

	form := url.Values{}
	form.Set("once", once)
	endpoint := baseURL + authKnightWhoPath

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create authentication provider request: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := client.Do(request)
	if err != nil {
		// Keep provider transport details out of the returned error. Callers
		// may log errors, and authentication transport errors must never be a
		// credential-disclosure side channel.
		return "", errors.New("authentication provider request failed")
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("authentication provider returned status %d", response.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("failed to read authentication provider response: %w", err)
	}

	var decoded authKnightWhoResponse
	if err := json.Unmarshal(body, &decoded); err != nil {
		return "", fmt.Errorf("failed to decode authentication provider response: %w", err)
	}
	if decoded.Status != "success" {
		return "", errors.New("authentication provider rejected the once token")
	}

	email := strings.TrimSpace(decoded.Data.Email)
	if email == "" {
		return "", errors.New("email missing in authentication provider response")
	}

	return email, nil
}
