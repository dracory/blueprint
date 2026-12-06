package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"project/cmd/server/background"
	"project/database/migrations"
	"project/internal/app"
	"project/internal/config"
	"project/internal/routes"
	"project/internal/tasks"

	"github.com/dracory/base/cfmt"
	"github.com/dracory/websrv"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	var withUser string
	var isAdmin bool
	flag.StringVar(&withUser, "with-user", "", "Auto-seed a test user with the given email")
	flag.BoolVar(&isAdmin, "admin", false, "Assign administrator role to the auto-seeded user")
	flag.Parse()

	if err := prepareEnvironment(); err != nil {
		fmt.Println("ERROR:", err.Error())
		os.Exit(1)
	}

	email := withUser
	if email == "" {
		email = aiBrowserDefaultEmail
	}

	// Restrict the allowlist to the seeded email plus the fixed testing-only
	// email so the sandbox only ever authenticates its own fixture users.
	// The testing email is required for the T04 test-key API login flow,
	// which is active here because the sandbox runs in the testing
	// environment; it has no meaning outside it.
	_ = os.Setenv("AUTH_EMAILS_ALLOWED_ACCESS", email+","+"test@test.com")

	cfg, err := config.NewFromEnv()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		return
	}

	if cfg.IsEnvProduction() {
		fmt.Println("ERROR: AI browser must not run in production environment. Exiting.")
		return
	}

	appInstance, err := app.New(cfg)
	if err != nil {
		fmt.Printf("Failed to initialize app: %v\n", err)
		return
	}

	defer func() {
		if err := appInstance.Close(); err != nil {
			cfmt.Errorf("Failed to close app: %v", err)
		}
	}()

	if err := migrations.MigrateAll(appInstance); err != nil {
		fmt.Printf("Failed to migrate database: %v\n", err)
		return
	}

	if err := seedUserAndSession(appInstance, email, isAdmin || withUser == ""); err != nil {
		fmt.Printf("Failed to seed user and session: %v\n", err)
		return
	}

	tasks.RegisterTasks(appInstance)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	backgroundGroup := background.NewBackgroundGroup(ctx)
	if err := background.StartBackgroundProcesses(ctx, backgroundGroup, appInstance); err != nil {
		cfmt.Errorln("Failed to start background processes:", err.Error())
		cfmt.Infoln("Continuing without background processes...")
	}

	server, err := websrv.Start(websrv.Options{
		Host:    appInstance.GetConfig().GetAppHost(),
		Port:    appInstance.GetConfig().GetAppPort(),
		URL:     appInstance.GetConfig().GetAppUrl(),
		Handler: routes.WithCORS(appInstance, routes.WithStaticFallback(routes.AiBrowserRouter(appInstance))).ServeHTTP,
	})

	if err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
		backgroundGroup.Stop()
		return
	}

	// Listen for OS signals to gracefully drain background work
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-sigs:
		fmt.Println("Shutdown signal received, draining background workers")
		cancel()
	case <-backgroundGroup.Done():
		cancel()
	}

	backgroundGroup.Stop()
	if server != nil {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("Server shutdown failed", "error", err)
		}
	}
}

// prepareEnvironment guards the sandbox before any environment mutation and
// only then applies the hardcoded sandbox environment.
//
// Business Logic:
//  1. If the operator externally supplied APP_ENV=production, refuse before
//     any mutation. Without this ordering the hardcoded testing override
//     would erase the production marker, the later IsEnvProduction check
//     would be dead code, and the sandbox would start with the testing-only
//     auth shortcut active in a production-shaped environment.
//  2. Otherwise apply the disposable sandbox environment.
//
// Parameters:
//   - none
//
// Returns:
//   - error: non-nil when the sandbox must refuse to start
func prepareEnvironment() error {
	if externalProductionEnv() {
		return fmt.Errorf("AI browser must not run in production environment. Exiting.")
	}

	setHardcodedEnv()
	return nil
}

// externalProductionEnv reports whether APP_ENV=production was supplied
// externally, before the sandbox overwrites the process environment.
func externalProductionEnv() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production")
}

func setHardcodedEnv() {
	_ = os.Setenv("APP_NAME", "Blueprint")
	_ = os.Setenv("APP_URL", "http://127.0.0.1:34756")
	_ = os.Setenv("APP_HOST", "127.0.0.1")
	_ = os.Setenv("APP_PORT", "34756")
	// The sandbox runs in the testing environment: it is itself an automated
	// testing harness, never a production deployment (it refuses production
	// above). Testing mode is what activates the dracory test-key shortcut
	// in the T04 API login flow, which the browser smoke validation uses.
	// No production or development deployment is affected.
	_ = os.Setenv("APP_ENV", "testing")
	_ = os.Setenv("APP_DEBUG", "true")

	_ = os.Setenv("DB_DRIVER", "sqlite")
	_ = os.Setenv("DB_DATABASE", "tmp/ai-browser.db")
	_ = os.Setenv("DB_HOST", "")
	_ = os.Setenv("DB_PORT", "")
	_ = os.Setenv("DB_USERNAME", "")
	_ = os.Setenv("DB_PASSWORD", "")
	_ = os.Setenv("DB_SSL_MODE", "disable")
	_ = os.Setenv("DB_CHARSET", "utf8mb4")
	_ = os.Setenv("DB_TIMEZONE", "UTC")

	_ = os.Setenv("AUTH_REGISTRATION_ENABLED", "yes")

	_ = os.Setenv("MAIL_DRIVER", "")
	_ = os.Setenv("MAIL_FROM_ADDRESS", "noreply@blueprint.local")
	_ = os.Setenv("MAIL_FROM_NAME", "Blueprint")
	_ = os.Setenv("MAIL_HOST", "")
	_ = os.Setenv("MAIL_PORT", "587")
	_ = os.Setenv("MAIL_USERNAME", "")
	_ = os.Setenv("MAIL_PASSWORD", "")

	_ = os.Setenv("TRANSLATION_LANGUAGE_DEFAULT", "en")

	_ = os.Setenv("SESSION_SECRET", "ai-browser-session-secret-change-me")

	_ = os.Setenv("ENVENC_USED", "no")
	_ = os.Setenv("ENVENC_KEY_PRIVATE", "")

	_ = os.Setenv("VAULT_STORE_KEY", "ai-browser-vault-key-32-chars-long!!")

	_ = os.Setenv("CMS_STORE_TEMPLATE_ID", "")

	_ = os.Setenv("ANTHROPIC_API_USED", "no")
	_ = os.Setenv("ANTHROPIC_API_KEY", "")
	_ = os.Setenv("ANTHROPIC_API_DEFAULT_MODEL", "")
	_ = os.Setenv("GEMINI_API_USED", "no")
	_ = os.Setenv("GEMINI_API_KEY", "")
	_ = os.Setenv("GEMINI_API_DEFAULT_MODEL", "")
	_ = os.Setenv("OPENAI_API_USED", "no")
	_ = os.Setenv("OPENAI_API_KEY", "")
	_ = os.Setenv("OPENAI_API_DEFAULT_MODEL", "")
	_ = os.Setenv("OPENROUTER_API_USED", "no")
	_ = os.Setenv("OPENROUTER_API_KEY", "")
	_ = os.Setenv("OPENROUTER_API_DEFAULT_MODEL", "")
	_ = os.Setenv("VERTEX_AI_API_USED", "no")
	_ = os.Setenv("VERTEX_AI_API_PROJECT_ID", "")
	_ = os.Setenv("VERTEX_AI_API_REGION_ID", "")
	_ = os.Setenv("VERTEX_AI_API_MODEL_ID", "")
	_ = os.Setenv("VERTEX_AI_API_DEFAULT_MODEL", "")

	_ = os.Setenv("STRIPE_KEY_PRIVATE", "")
	_ = os.Setenv("STRIPE_KEY_PUBLIC", "")

	_ = os.Setenv("MCP_API_KEY", "")
}
