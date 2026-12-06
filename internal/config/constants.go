// The z_ prefix keeps this file sorted after user-configurable files in the directory listing.

package config

import basesession "github.com/dracory/base/session"

// ============================================================================
// == START: Types
// ============================================================================
//
// Context key types are type aliases of github.com/dracory/base/session so
// that values set via base/session.SetAuthUser (or any middleware using
// base/session keys) can be read by code referencing config.*ContextKey and
// vice versa. Previously these were independently defined struct{} types,
// which meant a value stored under one type could not be retrieved under the
// other — a latent bug.
//

// AuthenticatedUserContextKey is a context key for the authenticated user.
type AuthenticatedUserContextKey = basesession.AuthenticatedUserContextKey

// AuthenticatedSessionContextKey is a context key for the authenticated session.
type AuthenticatedSessionContextKey = basesession.AuthenticatedSessionContextKey

// APIAuthenticatedUserContextKey is a context key for API authenticated user.
type APIAuthenticatedUserContextKey = basesession.APIAuthenticatedUserContextKey

// APIAuthenticatedSessionContextKey is a context key for API authenticated session.
type APIAuthenticatedSessionContextKey = basesession.APIAuthenticatedSessionContextKey

// ============================================================================
// == END: Types
// ============================================================================

// Login methods available in Blueprint, selectable via AUTH_LOGIN_METHOD.
const (
	// LOGIN_METHOD_AUTHKNIGHT delegates authentication to the external
	// AuthKnight service (https://authknight.com).
	LOGIN_METHOD_AUTHKNIGHT = "authknight"

	// LOGIN_METHOD_OTP uses the in-house email one-time-password login.
	LOGIN_METHOD_OTP = "otp"

	// LOGIN_METHOD_MAGICLINK uses the in-house email magic-link login:
	// the user receives a single-use, IP-bound login link by email.
	LOGIN_METHOD_MAGICLINK = "magiclink"

	// LOGIN_METHOD_PASSWORD uses the in-house email/password login and mounts
	// the forgot-password and password-reset pages alongside the login page.
	LOGIN_METHOD_PASSWORD = "password"
)

// ============================================================================
// == START: AppEnvironment constants
// ============================================================================

const APP_ENVIRONMENT_DEVELOPMENT = "development"
const APP_ENVIRONMENT_LOCAL = "local"
const APP_ENVIRONMENT_PRODUCTION = "production"
const APP_ENVIRONMENT_STAGING = "staging"
const APP_ENVIRONMENT_TESTING = "testing"

const driverSQLite = "sqlite"
const driverTurso = "turso"

// ============================================================================
// == END: AppEnvironment constants
// ============================================================================

// ============================================================================
// == START: App Configurations
// ============================================================================

const KEY_APP_DEBUG = "APP_DEBUG"
const KEY_APP_ENVIRONMENT = "APP_ENV"
const KEY_APP_NAME = "APP_NAME"
const KEY_APP_URL = "APP_URL"
const KEY_APP_HOST = "APP_HOST"
const KEY_APP_PORT = "APP_PORT"
const KEY_MCP_API_KEY = "MCP_API_KEY"

const KEY_APP_MAINTENANCE_ENABLED = "APP_MAINTENANCE_ENABLED"
const KEY_APP_MAINTENANCE_FILE_PATH = "APP_MAINTENANCE_FILE_PATH"

// KEY_CORS_ALLOWED_ORIGINS is a comma-separated list of origins allowed to
// call the JSON API cross-origin (e.g. a separately hosted static frontend).
// Empty means same-origin only. Use "*" to allow any origin.
const KEY_CORS_ALLOWED_ORIGINS = "CORS_ALLOWED_ORIGINS"

// ============================================================================
// == END: App Configurations
// ============================================================================

// ============================================================================
// == START: Database Configurations
// ============================================================================

const KEY_DB_DRIVER = "DB_DRIVER"
const KEY_DB_HOST = "DB_HOST"
const KEY_DB_PORT = "DB_PORT"
const KEY_DB_DATABASE = "DB_DATABASE"
const KEY_DB_USERNAME = "DB_USERNAME"
const KEY_DB_PASSWORD = "DB_PASSWORD"
const KEY_DB_SSL_MODE = "DB_SSL_MODE"
const KEY_DB_CHARSET = "DB_CHARSET"
const KEY_DB_TIMEZONE = "DB_TIMEZONE"
const KEY_DB_DSN = "DB_DSN"
const KEY_DB_PREFIX = "DB_PREFIX"
const KEY_DB_DEFAULT_CONNECTION = "DB_DEFAULT_CONNECTION"
const KEY_DB_MAX_OPEN_CONNS = "DB_MAX_OPEN_CONNS"
const KEY_DB_MAX_IDLE_CONNS = "DB_MAX_IDLE_CONNS"
const KEY_DB_CONN_MAX_LIFETIME_SECONDS = "DB_CONN_MAX_LIFETIME_SECONDS"
const KEY_DB_CONN_MAX_IDLE_TIME_SECONDS = "DB_CONN_MAX_IDLE_TIME_SECONDS"

// ============================================================================
// == END: Database Configurations
// ============================================================================

// ============================================================================
// == START: Mail Configurations
// ============================================================================

const KEY_MAIL_DRIVER = "MAIL_DRIVER"
const KEY_MAIL_HOST = "MAIL_HOST"
const KEY_MAIL_PASSWORD = "MAIL_PASSWORD"
const KEY_MAIL_PORT = "MAIL_PORT"
const KEY_MAIL_USERNAME = "MAIL_USERNAME"
const KEY_MAIL_FROM_ADDRESS = "MAIL_FROM_ADDRESS"
const KEY_MAIL_FROM_NAME = "MAIL_FROM_NAME"

// ============================================================================
// == END: Mail Configurations
// ============================================================================

// ============================================================================
// == START: Auth Configurations
// ============================================================================

const KEY_AUTH_REGISTRATION_ENABLED = "AUTH_REGISTRATION_ENABLED"
const KEY_AUTH_EMAILS_ALLOWED_ACCESS = "AUTH_EMAILS_ALLOWED_ACCESS"
const KEY_AUTH_CSRF_SECRET = "AUTH_CSRF_SECRET" // #nosec G101 -- this is an env var key name, not a credential
// KEY_AUTH_LOGIN_METHOD selects a single login mechanism.
// Deprecated: use KEY_AUTH_LOGIN_METHODS (comma-separated list) instead.
const KEY_AUTH_LOGIN_METHOD = "AUTH_LOGIN_METHOD"

// KEY_AUTH_LOGIN_METHODS selects one or more login mechanisms as a
// comma-separated list; the first entry is the primary method.
const KEY_AUTH_LOGIN_METHODS = "AUTH_LOGIN_METHODS"

// KEY_AUTH_REMEMBER_ME_ENABLED enables the opt-in "remember me" checkbox on
// the login forms, issuing a long-lived remember session alongside the
// normal auth session.
const KEY_AUTH_REMEMBER_ME_ENABLED = "AUTH_REMEMBER_ME_ENABLED"

// KEY_AUTH_REMEMBER_ME_DAYS controls the lifetime of the remember session
// and its cookie, in days.
const KEY_AUTH_REMEMBER_ME_DAYS = "AUTH_REMEMBER_ME_DAYS"

// COOKIE_NAME_REMEMBER_TOKEN is the cookie carrying the remember session key.
const COOKIE_NAME_REMEMBER_TOKEN = "remember_token"

// ============================================================================
// == END: Auth Configurations
// ============================================================================

// ============================================================================
// == START: Artifical Intelligence Configurations (LLM)
// ============================================================================
//
// This is where you can configure the artificial intelligence configurations.
//
// ============================================================================

// LLM: Anthropic
const KEY_ANTHROPIC_API_USED = "ANTHROPIC_API_USED"
const KEY_ANTHROPIC_API_KEY = "ANTHROPIC_API_KEY"
const KEY_ANTHROPIC_API_DEFAULT_MODEL = "ANTHROPIC_DEFAULT_MODEL"

// LLM: Google Gemini
const KEY_GEMINI_API_USED = "GEMINI_API_USED"
const KEY_GEMINI_API_KEY = "GEMINI_API_KEY"
const KEY_GEMINI_API_DEFAULT_MODEL = "GEMINI_API_DEFAULT_MODEL"

// LLM: OpenAI
const KEY_OPENAI_API_USED = "OPENAI_API_USED"
const KEY_OPENAI_API_KEY = "OPENAI_API_KEY"
const KEY_OPENAI_API_DEFAULT_MODEL = "OPENAI_API_DEFAULT_MODEL"

// LLM: OpenRouter
const KEY_OPENROUTER_API_USED = "OPENROUTER_API_USED"
const KEY_OPENROUTER_API_KEY = "OPENROUTER_API_KEY"
const KEY_OPENROUTER_API_DEFAULT_MODEL = "OPENROUTER_API_DEFAULT_MODEL"

// LLM: Vertex AI
const KEY_VERTEX_AI_API_USED = "VERTEX_AI_API_USED"
const KEY_VERTEX_AI_API_MODEL_ID = "VERTEX_AI_API_MODEL_ID"
const KEY_VERTEX_AI_API_PROJECT_ID = "VERTEX_AI_API_PROJECT_ID"
const KEY_VERTEX_AI_API_REGION_ID = "VERTEX_AI_API_REGION_ID"
const KEY_VERTEX_AI_API_DEFAULT_MODEL = "VERTEX_AI_API_DEFAULT_MODEL"

// ============================================================================
// == END: Artifical Intelligence Configurations (LLM)
// ============================================================================

// ============================================================================
// == START: Payment Configurations
// ============================================================================
//
// This is where you can configure the payment configurations.
//
// ============================================================================

const KEY_STRIPE_KEY_PRIVATE = "STRIPE_KEY_PRIVATE"
const KEY_STRIPE_KEY_PUBLIC = "STRIPE_KEY_PUBLIC"

// ============================================================================
// == END: Payment Configurations
// ============================================================================

// ============================================================================
// == START: i18n Configurations
// ============================================================================

const KEY_TRANSLATION_LANGUAGE_DEFAULT = "TRANSLATION_LANGUAGE_DEFAULT"

// ============================================================================
// == END: i18n Configurations
// ============================================================================

// ============================================================================
// == START: EnvEnc Configurations
// ============================================================================
//
// This is where you can configure the EnvEnc encryption key.
//
// ============================================================================
const KEY_ENVENC_USED = "ENVENC_USED"

const KEY_ENVENC_KEY_PRIVATE = "ENVENC_KEY_PRIVATE"

// ============================================================================
// == END: EnvEnc Configurations
// ============================================================================

// ============================================================================
// == START: Store Configurations
// ============================================================================
//
// This is where you can configure the stores used by the application.
//

// KEY_CMS_STORE_TEMPLATE_ID identifies the CMS template to hydrate when the
// CMS store is enabled.
const KEY_CMS_STORE_TEMPLATE_ID = "CMS_STORE_TEMPLATE_ID"

// KEY_VAULT_STORE_KEY supplies the encryption key required when the vault store
// is enabled.
const KEY_VAULT_STORE_KEY = "VAULT_STORE_KEY"

// USER_META_CART is the metadata key for storing the user's shopping cart.
const USER_META_CART = "cart"

// ============================================================================
// == END: Store Configurations
// ============================================================================
