package agentstore

const TYPE_AGENT = "agent"
const TYPE_MCP = "mcp"
const TYPE_MODEL = "model"

// Production table names. These are the exact deployed table names and must
// not change; pass them to NewStore via NewStoreOptions.
const TABLE_PROVIDER = "snv_swiftai_provider"
const TABLE_MODEL = "snv_swiftai_model"
const TABLE_PERSONA = "snv_swiftai_persona"
const TABLE_PROMPT = "snv_swiftai_prompt"
const TABLE_CHAT = "snv_swiftai_chat"
const TABLE_CHAT_MESSAGE = "snv_swiftai_chat_message"
const TABLE_MCP = "snv_swiftai_mcp"

// Common fields
const FIELD_ID = "id"
const FIELD_NAME = "name"
const FIELD_STATUS = "status"
const FIELD_CREATED_AT = "created_at"
const FIELD_UPDATED_AT = "updated_at"
const FIELD_SOFT_DELETED_AT = "soft_deleted_at"
const FIELD_OWNER_ID = "owner_id"
const FIELD_IS_GLOBAL = "is_global"

// MAX_DATETIME is a far-future datetime used as the default soft-delete sentinel.
const MAX_DATETIME = "9999-12-31 23:59:59"

// Status constants
const STATUS_DRAFT = "draft"
const STATUS_ACTIVE = "active"
const STATUS_INACTIVE = "inactive"
const STATUS_PAUSED = "paused"
const STATUS_ARCHIVED = "archived"
const STATUS_DELETED = "deleted"

const PROVIDER_STATUS_DRAFT = STATUS_DRAFT
const PROVIDER_STATUS_ACTIVE = STATUS_ACTIVE
const PROVIDER_STATUS_INACTIVE = STATUS_INACTIVE
const PROVIDER_STATUS_PAUSED = STATUS_PAUSED
const PROVIDER_STATUS_ARCHIVED = STATUS_ARCHIVED
const PROVIDER_STATUS_DELETED = STATUS_DELETED

// FIELD_DESCRIPTION is the shared description column name
const FIELD_DESCRIPTION = "description"
const FIELD_TEXT = "text"

// Model specific
const FIELD_PROVIDER = "provider"
const FIELD_PROVIDER_MODEL_KEY = "provider_model_key"
const FIELD_API_KEY = "api_key"

// Source constants
const SOURCE_MANUAL = "Manual"
const SOURCE_OPENROUTER_API = "OpenRouter API"

// MCP specific
const FIELD_TRANSPORT = "transport"
const FIELD_WORKING_DIR = "working_dir"
const FIELD_COMMAND = "command"

const YES = "yes"
const NO = "no"
