package product

import (
	"fmt"
	"io/fs"
	"net/http"
	"regexp"
	"strings"

	"project/internal/app"
	"project/internal/helpers"
	"project/internal/links"
	"project/public"

	basesession "github.com/dracory/base/session"
	"github.com/dracory/userstore"
)

// headClosePattern locates the closing </head> tag so the per-request
// bootstrap snippet can be injected without touching the rest of the page.
var headClosePattern = regexp.MustCompile(`(?i)</head>`)

// pageHandler serves one embedded product page. For HTML pages it injects a
// small bootstrap script carrying the viewer's admin flag so the shared
// navigation component can render area-appropriate links. The flag is
// cosmetic only — authorization is enforced by route middleware.
func pageHandler(app app.AppInterface, filePath string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(public.PublicFS(), filePath)
		if err != nil {
			http.Error(w, "page not found", http.StatusNotFound)
			return
		}

		body := data
		if strings.HasSuffix(filePath, ".html") {
			body = injectBootstrap(data, requestIsAdmin(r, app))
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}
}

// requestIsAdmin reports whether the authenticated user holds an admin or
// superuser role. It mirrors the role check used by the admin middleware.
func requestIsAdmin(r *http.Request, app app.AppInterface) bool {
	user := basesession.GetAuthUser(r)
	if user == nil {
		return false
	}
	return helpers.UserHasAnyActiveRole(r.Context(), app, user,
		userstore.USER_ROLE_ADMINISTRATOR, userstore.USER_ROLE_SUPERUSER)
}

// injectBootstrap inserts window.__SWIFTAI_BOOTSTRAP__ before </head> so the
// navigation component knows which areas the viewer may see.
func injectBootstrap(data []byte, admin bool) []byte {
	snippet := fmt.Sprintf(`<script>window.__SWIFTAI_BOOTSTRAP__={"admin":%t};</script>`, admin)

	if loc := headClosePattern.FindIndex(data); loc != nil {
		out := make([]byte, 0, len(data)+len(snippet))
		out = append(out, data[:loc[0]]...)
		out = append(out, snippet...)
		out = append(out, data[loc[0]:]...)
		return out
	}

	return append([]byte(snippet), data...)
}

// dashboardRedirect maps a legacy /dashboard/* path to its canonical product
// URL and issues a 308 Permanent Redirect, preserving the query string.
//
// Mapping (decision 2026_12_05_split_admin_user_interfaces):
//   - user pages (home, chats, chat, personas, prompts) -> /user/*
//   - admin-only pages (providers, models, mcps) -> /admin/*
//   - shared assets -> /shared/*
//   - anything else -> /user
func dashboardRedirect(w http.ResponseWriter, r *http.Request) {
	target := dashboardTarget(r.URL.Path)
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusPermanentRedirect)
}

func dashboardTarget(path string) string {
	rest := strings.TrimPrefix(path, links.DASHBOARD_LEGACY)
	rest = strings.Trim(rest, "/")

	switch {
	case rest == "shared":
		return links.SHARED_ASSETS
	case rest == "shared/styles/theme.css":
		// The old dashboard theme moved to theme-product.css when shared
		// assets consolidated under /shared; /shared/styles/theme.css is the
		// different site theme and must not be served for this legacy path.
		return links.SHARED_ASSETS + "/styles/theme-product.css"
	case strings.HasPrefix(rest, "shared/"):
		return links.SHARED_ASSETS + "/" + strings.TrimPrefix(rest, "shared/")
	}

	switch rest {
	case "", "home", "index.html":
		return links.USER_HOME
	case "chats":
		return links.PRODUCT_USER_CHATS
	case "chat":
		return links.PRODUCT_USER_CHAT
	case "personas":
		return links.PRODUCT_USER_PERSONAS
	case "prompts":
		return links.PRODUCT_USER_PROMPTS
	case "providers":
		return links.PRODUCT_ADMIN_PROVIDERS
	case "models":
		return links.PRODUCT_ADMIN_MODELS
	case "mcps":
		return links.PRODUCT_ADMIN_MCPS
	default:
		return links.USER_HOME
	}
}
