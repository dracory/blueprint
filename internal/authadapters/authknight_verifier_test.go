package authadapters

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dracory/auth/authknight"
)

func TestAuthKnightOnceVerifierVerify(t *testing.T) {
	tests := []struct {
		name          string
		statusCode    int
		response      any
		rawResponse   string
		expectedEmail string
		expectError   bool
	}{
		{
			name:       "success returns email",
			statusCode: http.StatusOK,
			response: map[string]any{
				"status":  "success",
				"message": "success",
				"data":    map[string]any{"email": "person@example.com"},
			},
			expectedEmail: "person@example.com",
		},
		{
			name:       "provider rejection errors",
			statusCode: http.StatusOK,
			response: map[string]any{
				"status":  "error",
				"message": "invalid",
				"data":    map[string]any{},
			},
			expectError: true,
		},
		{
			name:        "non-200 status errors",
			statusCode:  http.StatusBadGateway,
			response:    map[string]any{},
			expectError: true,
		},
		{
			name:        "invalid JSON errors",
			statusCode:  http.StatusOK,
			rawResponse: `{invalid`,
			expectError: true,
		},
		{
			name:       "missing email errors",
			statusCode: http.StatusOK,
			response: map[string]any{
				"status": "success",
				"data":   map[string]any{},
			},
			expectError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != authknight.WhoEndpoint {
					t.Errorf("provider path = %q, want %q", r.URL.Path, authknight.WhoEndpoint)
				}
				if got := r.URL.Query().Get("once"); got != "" {
					t.Errorf("query once = %q, want empty so credentials stay out of URLs", got)
				}
				if err := r.ParseForm(); err != nil {
					t.Errorf("ParseForm: %v", err)
				}
				if got := r.FormValue("once"); got != "test-once" {
					t.Errorf("form once = %q, want test-once", got)
				}

				w.WriteHeader(tc.statusCode)
				if tc.rawResponse != "" {
					_, _ = w.Write([]byte(tc.rawResponse))
					return
				}
				payload, _ := json.Marshal(tc.response)
				_, _ = w.Write(payload)
			}))
			defer server.Close()

			verifier := &AuthKnightOnceVerifier{BaseURL: server.URL}
			email, err := verifier.Verify(context.Background(), "test-once")
			if tc.expectError {
				if err == nil {
					t.Fatal("error = nil, want verifier error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Verify error = %v, want nil", err)
			}
			if email != tc.expectedEmail {
				t.Errorf("email = %q, want %q", email, tc.expectedEmail)
			}
		})
	}
}
