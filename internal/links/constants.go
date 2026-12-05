package links

const CATCHALL = "/*"

// ===========================================================================
// == AUTH LINKS
// ===========================================================================

// AUTH_CALLBACK_AUTHKNIGHT is the AuthKnight verification callback
// (next_url). Replaces the ambiguous shared AUTH_AUTH path.
const AUTH_CALLBACK_AUTHKNIGHT = "/auth/authknight-callback"

// AUTH_CALLBACK_MAGICLINK is the magic-link verification callback.
// Replaces the ambiguous shared AUTH_AUTH path.
const AUTH_CALLBACK_MAGICLINK = "/auth/magiclink-callback"

// AUTH_FORGOT_PASSWORD is the package's password-restore page.
const AUTH_FORGOT_PASSWORD = "/auth/password-restore"
const AUTH_LOGIN = "/auth/login"

// Secondary login pages follow the package convention: the primary
// method serves AUTH_LOGIN, each secondary method serves /auth/login-<name>.
const AUTH_LOGIN_AUTHKNIGHT = "/auth/login-authknight"
const AUTH_LOGIN_MAGICLINK = "/auth/login-magiclink"
const AUTH_LOGIN_OTP = "/auth/login-otp"
const AUTH_LOGIN_PASSWORD = "/auth/login-password"
const AUTH_LOGOUT = "/auth/logout"
const AUTH_PASSWORD_RESET = "/auth/password-reset"
const AUTH_REGISTER = "/auth/register"

// ===========================================================================
// == ADMIN LINKS
// ===========================================================================

const ADMIN_HOME = "/admin"
const ADMIN_BLOG = ADMIN_HOME + "/blog"
const ADMIN_CHAT = ADMIN_HOME + "/chat"
const ADMIN_CHAT_RAG = ADMIN_HOME + "/chat/rag"
const ADMIN_CMS = ADMIN_HOME + "/cms"
const ADMIN_CMS_OLD = ADMIN_HOME + "/cmsold"
const ADMIN_FILE_MANAGER = ADMIN_HOME + "/file-manager"
const ADMIN_LOGS = ADMIN_HOME + "/logs"
const ADMIN_MEDIA = ADMIN_HOME + "/media"
const ADMIN_SHOP = ADMIN_HOME + "/shop"
const ADMIN_STATS = ADMIN_HOME + "/stats"
const ADMIN_TASKS = ADMIN_HOME + "/tasks"
const ADMIN_USERS = ADMIN_HOME + "/users"
const ADMIN_USERS_USER_IMPERSONATE = ADMIN_USERS + "/user-impersonate"

// ===========================================================================
// == USER LINKS
// ===========================================================================

const USER_HOME = "/user"

// User Orders
const USER_ORDERS = USER_HOME + "/orders"
const USER_ORDER_CREATE = USER_ORDERS + "/create"
const USER_ORDER_CREATE_PAYMENT_BEGIN = USER_ORDER_CREATE + "/payment-begin"
const USER_ORDER_DELETE = USER_ORDERS + "/delete"
const USER_ORDER_LIST = USER_ORDERS + "/list"

const USER_PROFILE = USER_HOME + "/profile"

// Product UI pages (split user/admin interface, decision
// 2026_12_05_split_admin_user_interfaces). These are served by the
// internal/controllers/product package as embedded static pages; the
// scaffold USER_HOME/USER_PROFILE routes remain for non-product paths.
const PRODUCT_USER_CHATS = USER_HOME + "/chats"
const PRODUCT_USER_CHAT = USER_HOME + "/chat"
const PRODUCT_USER_PERSONAS = USER_HOME + "/personas"
const PRODUCT_USER_PROMPTS = USER_HOME + "/prompts"

const PRODUCT_ADMIN_HOME = ADMIN_HOME + "/home"
const PRODUCT_ADMIN_PROVIDERS = ADMIN_HOME + "/providers"
const PRODUCT_ADMIN_MODELS = ADMIN_HOME + "/models"
const PRODUCT_ADMIN_MCPS = ADMIN_HOME + "/mcps"

// SHARED_ASSETS is the URL prefix for static assets shared across the site,
// including the user/admin product bundle (served from public/shared via
// the static fallback; they carry no secrets and need no auth of their own).
const SHARED_ASSETS = "/shared"

// DASHBOARD_LEGACY is the retired dashboard prefix. Every path under it
// redirects (308) to the matching /user/* or /admin/* canonical path.
const DASHBOARD_LEGACY = "/dashboard"

// User Subscription
const USER_SUBSCRIPTION = USER_HOME + "/subscription"
const USER_SUBSCRIPTION_PLAN_SELECT = USER_SUBSCRIPTION + "/plan-select"
const USER_SUBSCRIPTION_PLAN_SELECT_AJAX = USER_SUBSCRIPTION + "/plan-select-ajax"
const USER_SUBSCRIPTION_PAYMENT_CANCELED = USER_SUBSCRIPTION + "/payment-canceled"
const USER_SUBSCRIPTION_PAYMENT_SUCCESS = USER_SUBSCRIPTION + "/payment-success"

// ===========================================================================
// == CHAT LINKS
// ===========================================================================

const CHAT_HOME = "/chat"

// ===========================================================================
// == MCP LINKS
// ===========================================================================

const MCP_CMS = "/mcp/cms"
const MCP_BLOG = "/mcp/blog"

// ===========================================================================
// == WEBSITE LINKS
// ===========================================================================

const HOME = "/"
const BLOG = HOME + "blog"
const BLOG_POST = BLOG + "/post"
const BLOG_POST_WITH_REGEX = BLOG_POST + "/{id:[0-9]+}"
const BLOG_POST_WITH_REGEX2 = BLOG_POST + "/{id:[0-9]+}/{title}"
const BLOG_POST_01 = BLOG_POST + "/:id"
const BLOG_POST_02 = BLOG_POST + "/:id/:title"
const CONTACT = HOME + "contact"
const FILES = HOME + "files" + CATCHALL
const FLASH = HOME + "flash"
const LIVEFLUX = HOME + "liveflux"
const MEDIA = HOME + "media" + CATCHALL
const PAYPAL_CANCEL = "/paypal/cancel"
const PAYPAL_NOTIFY = "/paypal/notify"
const PAYPAL_SUCCESS = "/paypal/success"
const PAYMENT_CANCELED = "/payment/canceled"
const PAYMENT_SUCCESS = "/payment/success"
const RESOURCES = HOME + "resources" + CATCHALL

const SHOP = "/shop"
const SHOP_CART = SHOP + "/cart"
const SHOP_CART_ADD = SHOP_CART + "/add"
const SHOP_CART_REMOVE = SHOP_CART + "/remove"
const SHOP_CART_UPDATE = SHOP_CART + "/update"
const SHOP_CART_API = SHOP_CART + "/api"
const SHOP_CHECKOUT = SHOP + "/checkout"
const SHOP_PRODUCT = SHOP + "/product"
const SHOP_PRODUCT_WITH_REGEX = SHOP_PRODUCT + "/{id:[0-9]+}"
const SHOP_PRODUCT_WITH_REGEX2 = SHOP_PRODUCT + "/{id:[0-9]+}/{title}"

const SITEMAP_XML = HOME + "sitemap.xml"
const ROBOTS_TXT = HOME + "robots.txt"
const SECURITY_TXT = HOME + "security.txt"

const INDEXNOW = HOME + "indexnow"

const PRIVACY_POLICY = HOME + "privacy-policy"
const TERMS_OF_USE = HOME + "terms-of-use"
const THEME = HOME + "theme"
const THUMB = HOME + "th/{extension:[a-z]+}/{size:[0-9x]+}/{quality:[0-9]+}/*"
const WIDGET = HOME + "widget"
