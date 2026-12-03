// Package mcptools contains reusable MCP credential resolution and invocation
// logic shared by the API controllers and the future chat completion service.
// It deliberately delegates all JSON-RPC HTTP behavior to internal/mcpclient.
package mcptools

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"project/internal/app"
	"project/internal/mcpclient"
	"project/pkg/agentstore"
)

// Credentials contains the decrypted headers needed for one upstream call
// plus the secret values that must be redacted before upstream errors are
// exposed to API clients.
type Credentials struct {
	Headers map[string]string
	Secrets []string
}

// CredentialError is a safe public credential-resolution failure. Err is the
// internal cause when one exists; PublicMessage is the v1-compatible API
// error string and contains no secret material.
type CredentialError struct {
	PublicMessage string
	Err           error
}

func (e *CredentialError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.PublicMessage
}

func (e *CredentialError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// RedactedError exposes only the sanitized message while preserving the
// original cause for errors.Is/errors.As inspection (notably context
// cancellation and deadline errors).
type RedactedError struct {
	Message string
	Err     error
}

func (e *RedactedError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func (e *RedactedError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// LoadServerCredentials decrypts custom headers and the optional API key.
// Malformed stored header JSON intentionally resolves to no custom headers,
// matching v1. The API key becomes Authorization only when the custom headers
// do not already contain Authorization in any letter case.
//
// Custom headers and the API key are resolved independently: a failure in
// one does not discard or prevent the other. When a resolution fails the
// returned error is the first failure in v1 order (headers before API key)
// with the v1-safe public message, while the returned Credentials still
// carry every independently resolvable value. Callers that only use the
// credentials when err == nil (the invocation path) observe exactly the
// same error behavior as before; callers that scrub secrets (the chat
// completion preload) must use the partial credentials even when err is
// non-nil, because the resolvable values are real secrets that can be
// echoed by other servers.
func LoadServerCredentials(
	ctx context.Context,
	application app.AppInterface,
	server agentstore.McpServerInterface,
) (Credentials, error) {
	credentials := Credentials{Headers: map[string]string{}}
	if application == nil || server == nil {
		return credentials, &CredentialError{PublicMessage: "mcp server is invalid"}
	}
	vaultKey := ""
	if application.GetConfig() != nil {
		vaultKey = strings.TrimSpace(application.GetConfig().GetVaultStoreKey())
	}

	vaultUnavailable := func() error {
		if application.IsDisabledVaultStore() {
			return &CredentialError{PublicMessage: "vault store is required"}
		}
		if vaultKey == "" {
			return &CredentialError{PublicMessage: "vault store key is required"}
		}
		return nil
	}

	// firstErr records the first resolution failure in v1 order; resolution
	// of the sibling credential continues regardless.
	var firstErr error
	fail := func(err error) {
		if firstErr == nil {
			firstErr = err
		}
	}

	headersToken := strings.TrimSpace(server.GetHeadersToken())
	if headersToken != "" {
		if err := vaultUnavailable(); err != nil {
			fail(err)
		} else {
			value, err := application.GetVaultStore().TokenRead(ctx, headersToken, vaultKey)
			if err != nil {
				fail(&CredentialError{PublicMessage: "failed to read headers", Err: err})
			} else {
				_ = json.Unmarshal([]byte(value), &credentials.Headers)
				for _, value := range credentials.Headers {
					if strings.TrimSpace(value) != "" {
						credentials.Secrets = append(credentials.Secrets, value)
					}
				}
			}
		}
	}

	apiKeyToken := strings.TrimSpace(server.GetAPIKeyToken())
	if apiKeyToken != "" {
		if err := vaultUnavailable(); err != nil {
			fail(err)
		} else {
			apiKey, err := application.GetVaultStore().TokenRead(ctx, apiKeyToken, vaultKey)
			if err != nil {
				fail(&CredentialError{PublicMessage: "failed to read api key", Err: err})
			} else {
				apiKey = strings.TrimSpace(apiKey)
				if apiKey != "" {
					credentials.Secrets = append(credentials.Secrets, apiKey)
				}
				hasAuthorization := false
				for key := range credentials.Headers {
					if strings.EqualFold(strings.TrimSpace(key), "Authorization") {
						hasAuthorization = true
						break
					}
				}
				if !hasAuthorization && apiKey != "" {
					credentials.Headers["Authorization"] = "Bearer " + apiKey
				}
			}
		}
	}

	return credentials, firstErr
}

// RedactSecretValues removes known credential material from upstream MCP
// error text. Error text can be controlled by the remote MCP server, so
// propagation must not blindly echo secrets when a malicious server reflects
// them.
func RedactSecretValues(message string, credentials Credentials) string {
	secrets := append([]string{}, credentials.Secrets...)
	for _, value := range credentials.Headers {
		if strings.TrimSpace(value) != "" {
			secrets = append(secrets, value)
		}
	}
	sort.SliceStable(secrets, func(i, j int) bool { return len(secrets[i]) > len(secrets[j]) })
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		message = strings.ReplaceAll(message, secret, "[redacted]")
	}
	return message
}

// Invoker invokes MCP tools using the shared JSON-RPC HTTP client. No HTTP
// logic is duplicated here; the service only resolves credentials, constructs
// the reusable client, and redacts upstream errors.
type Invoker struct {
	app           app.AppInterface
	clientTimeout time.Duration
}

// NewInvoker constructs an invoker. A non-positive timeout uses mcpclient's
// default timeout behavior through a zero value, so callers that need the v1
// behavior should pass 20 seconds explicitly.
func NewInvoker(application app.AppInterface, clientTimeout time.Duration) *Invoker {
	return &Invoker{app: application, clientTimeout: clientTimeout}
}

// ListTools resolves server credentials and calls tools/list. Credential
// failures are returned as *CredentialError; transport/JSON-RPC failures are
// redacted before return.
func (i *Invoker) ListTools(
	ctx context.Context,
	server agentstore.McpServerInterface,
) ([]mcpclient.Tool, error) {
	credentials, err := LoadServerCredentials(ctx, i.app, server)
	if err != nil {
		return nil, err
	}
	client := mcpclient.NewHttpClient(i.clientTimeout)
	tools, err := client.ListTools(ctx, strings.TrimSpace(server.GetBaseURL()), credentials.Headers)
	if err != nil {
		return nil, &RedactedError{Message: RedactSecretValues(err.Error(), credentials), Err: err}
	}
	return tools, nil
}

// CallTool resolves server credentials and calls tools/call. Credential
// failures are returned as *CredentialError; transport/JSON-RPC failures are
// redacted before return.
func (i *Invoker) CallTool(
	ctx context.Context,
	server agentstore.McpServerInterface,
	toolName string,
	arguments json.RawMessage,
) (mcpclient.CallToolResult, error) {
	credentials, err := LoadServerCredentials(ctx, i.app, server)
	if err != nil {
		return mcpclient.CallToolResult{}, err
	}
	client := mcpclient.NewHttpClient(i.clientTimeout)
	result, err := client.CallTool(
		ctx,
		strings.TrimSpace(server.GetBaseURL()),
		credentials.Headers,
		toolName,
		arguments,
	)
	if err != nil {
		return mcpclient.CallToolResult{}, &RedactedError{
			Message: RedactSecretValues(err.Error(), credentials),
			Err:     err,
		}
	}
	return result, nil
}
