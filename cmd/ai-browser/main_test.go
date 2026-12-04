package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"project/cmd/server/background"
	"project/cmd/server/helpers"
	"project/internal/testutils"

	"github.com/dracory/sessionstore"
	"github.com/dracory/userstore"
)

func TestSetHardcodedEnv(t *testing.T) {
	setHardcodedEnv()

	expected := map[string]string{
		"APP_NAME":     "Blueprint",
		"APP_URL":      "http://127.0.0.1:34756",
		"APP_HOST":     "127.0.0.1",
		"APP_PORT":     "34756",
		"APP_ENV":      "testing",
		"APP_DEBUG":    "true",
		"DB_DRIVER":    "sqlite",
		"DB_DATABASE":  "tmp/ai-browser.db",
		"DB_SSL_MODE":  "disable",
		"MAIL_DRIVER":  "",
		"ENVENC_USED":  "no",
		"MCP_API_KEY":  "",
		"STRIPE_KEY_PRIVATE": "",
	}

	for key, want := range expected {
		if got := os.Getenv(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}

	// The vault store is enabled in the product configuration, so the sandbox
	// must supply an explicit disposable test-only key. The key is hardcoded
	// here because the sandbox database is disposable; it must never be a
	// real credential.
	vaultKey := os.Getenv("VAULT_STORE_KEY")
	if vaultKey == "" {
		t.Error("VAULT_STORE_KEY must be set for the sandbox: the vault store is enabled")
	}
	if !strings.HasPrefix(vaultKey, "ai-browser-") {
		t.Errorf("VAULT_STORE_KEY = %q, want a clearly test-only ai-browser- prefixed key", vaultKey)
	}

	// All external AI APIs must be disabled in the sandbox.
	for _, key := range []string{
		"ANTHROPIC_API_USED",
		"GEMINI_API_USED",
		"OPENAI_API_USED",
		"OPENROUTER_API_USED",
		"VERTEX_AI_API_USED",
	} {
		if got := os.Getenv(key); got != "no" {
			t.Errorf("%s = %q, want %q", key, got, "no")
		}
	}
}

func TestIsCliMode(t *testing.T) {
	original := os.Args
	defer func() { os.Args = original }()

	os.Args = []string{"ai-browser"}
	if helpers.IsCliMode() {
		t.Error("isCliMode() = true, want false with no extra args")
	}

	os.Args = []string{"ai-browser", "-admin"}
	if !helpers.IsCliMode() {
		t.Error("isCliMode() = false, want true with extra args")
	}
}

func TestBackgroundGroupRunsAndStops(t *testing.T) {
	group := background.NewBackgroundGroup(context.Background())

	started := make(chan struct{})
	group.Go(func(ctx context.Context) {
		close(started)
		<-ctx.Done()
	})

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("goroutine did not start")
	}

	group.Stop()

	select {
	case <-group.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("Done() channel was not closed after stop()")
	}
}

func TestBackgroundGroupNilParent(t *testing.T) {
	group := background.NewBackgroundGroup(nil)
	if group == nil {
		t.Fatal("newBackgroundGroup(nil) returned nil")
	}
	group.Stop()
}

func TestBackgroundGroupStopIsIdempotent(t *testing.T) {
	group := background.NewBackgroundGroup(context.Background())
	group.Stop()
	group.Stop() // must not panic or deadlock
}

func TestStartBackgroundProcessesNilApp(t *testing.T) {
	group := background.NewBackgroundGroup(context.Background())
	defer group.Stop()

	err := background.StartBackgroundProcesses(context.Background(), group, nil)
	if err == nil || !strings.Contains(err.Error(), "nil app") {
		t.Fatalf("expected nil app error, got %v", err)
	}
}

func TestStartBackgroundProcesses(t *testing.T) {
	app := testutils.Setup(
		testutils.WithSessionStore(true),
		testutils.WithTaskStore(true),
		testutils.WithCacheStore(true),
	)
	defer app.Close()

	group := background.NewBackgroundGroup(context.Background())
	defer group.Stop()

	if err := background.StartBackgroundProcesses(context.Background(), group, app); err != nil {
		t.Fatalf("startBackgroundProcesses failed: %v", err)
	}
}

func TestSeedUserAndSessionCreatesUser(t *testing.T) {
	app := testutils.Setup(
		testutils.WithUserStore(true),
		testutils.WithSessionStore(true),
		testutils.WithSubscriptionStore(true),
	)
	defer app.Close()

	email := "test-seed@example.com"
	if err := seedUserAndSession(app, email, true); err != nil {
		t.Fatalf("seedUserAndSession failed: %v", err)
	}

	ctx := context.Background()

	user, err := app.GetUserStore().UserFindByEmail(ctx, email)
	if err != nil {
		t.Fatalf("UserFindByEmail failed: %v", err)
	}
	if user == nil {
		t.Fatal("expected seeded user to exist")
	}
	if user.GetID() != aiBrowserUserID {
		t.Errorf("user ID = %q, want %q", user.GetID(), aiBrowserUserID)
	}

	roles, err := app.GetUserStore().UserRoles(ctx, user.GetID())
	if err != nil {
		t.Fatalf("UserRoles failed: %v", err)
	}
	foundAdmin := false
	for _, r := range roles {
		if r.GetHandle() == userstore.USER_ROLE_ADMINISTRATOR {
			foundAdmin = true
		}
	}
	if !foundAdmin {
		t.Error("expected administrator role to be assigned")
	}

	sessions, err := app.GetSessionStore().SessionList(ctx,
		sessionstore.NewSessionQuery().SetUserID(user.GetID()))
	if err != nil {
		t.Fatalf("SessionList failed: %v", err)
	}
	if len(sessions) == 0 {
		t.Fatal("expected at least one session for seeded user")
	}
	if sessions[0].IsExpired() {
		t.Error("expected seeded session to be unexpired")
	}
}

func TestSeedUserAndSessionIsIdempotent(t *testing.T) {
	app := testutils.Setup(
		testutils.WithUserStore(true),
		testutils.WithSessionStore(true),
	)
	defer app.Close()

	email := "test-idempotent@example.com"

	if err := seedUserAndSession(app, email, false); err != nil {
		t.Fatalf("first seedUserAndSession failed: %v", err)
	}
	if err := seedUserAndSession(app, email, false); err != nil {
		t.Fatalf("second seedUserAndSession failed: %v", err)
	}

	ctx := context.Background()
	user, err := app.GetUserStore().UserFindByEmail(ctx, email)
	if err != nil || user == nil {
		t.Fatalf("expected existing user to be found, err=%v", err)
	}

	sessions, err := app.GetSessionStore().SessionList(ctx,
		sessionstore.NewSessionQuery().SetUserID(user.GetID()))
	if err != nil {
		t.Fatalf("SessionList failed: %v", err)
	}
	if len(sessions) != 1 {
		t.Errorf("expected 1 session (reused), got %d", len(sessions))
	}
}

func TestSeedUserAndSessionFailsWithoutStores(t *testing.T) {
	app := testutils.Setup() // all stores disabled
	defer app.Close()

	err := seedUserAndSession(app, "x@example.com", false)
	if err == nil {
		t.Fatal("expected error when user store is disabled")
	}
}

// TestPrepareEnvironment_RefusesExternallySuppliedProduction proves the
// production refusal is reachable: when the operator supplies
// APP_ENV=production, prepareEnvironment must refuse BEFORE mutating the
// process environment. If the guard regresses, the hardcoded testing
// override would erase the production marker and the sandbox would start
// with the testing-only auth shortcut active.
func TestPrepareEnvironment_RefusesExternallySuppliedProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")

	err := prepareEnvironment()
	if err == nil {
		t.Fatal("expected prepareEnvironment to refuse externally supplied APP_ENV=production")
	}

	if !strings.Contains(err.Error(), "production") {
		t.Fatalf("expected refusal error to mention production, got %q", err.Error())
	}

	// The environment must NOT have been mutated: the production marker must
	// survive, proving the refusal happened before setHardcodedEnv ran.
	if got := os.Getenv("APP_ENV"); got != "production" {
		t.Fatalf("expected APP_ENV to remain %q after refusal, got %q — environment was mutated before the guard", "production", got)
	}
}

// TestPrepareEnvironment_AllowsNonProduction proves the intentional sandbox
// testing mode is preserved for non-production environments.
func TestPrepareEnvironment_AllowsNonProduction(t *testing.T) {
	cases := []string{"", "development", "local", "testing", "staging"}

	for _, value := range cases {
		t.Setenv("APP_ENV", value)

		if err := prepareEnvironment(); err != nil {
			t.Errorf("APP_ENV=%q: expected sandbox preparation to proceed, got refusal %v", value, err)
			continue
		}

		if got := os.Getenv("APP_ENV"); got != "testing" {
			t.Errorf("APP_ENV=%q: expected hardcoded testing mode after preparation, got %q", value, got)
		}
	}
}

// TestExternalProductionEnv verifies the guard's input detection.
func TestExternalProductionEnv(t *testing.T) {
	cases := []struct {
		value    string
		expected bool
	}{
		{"production", true},
		{"Production", true},
		{"PRODUCTION", true},
		{" production ", true},
		{"development", false},
		{"testing", false},
		{"", false},
	}

	for _, tc := range cases {
		t.Setenv("APP_ENV", tc.value)
		if got := externalProductionEnv(); got != tc.expected {
			t.Errorf("APP_ENV=%q: expected %v, got %v", tc.value, tc.expected, got)
		}
	}
}
