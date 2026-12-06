package product

import (
	"io/fs"
	"net/http"
	"strings"

	"project/internal/app"
	"project/internal/links"
	"project/public"
)

// pageHandler serves one embedded product HTML page as static public shell
// content. Authorization is deliberately not part of this handler; sensitive
// data remains protected by Bearer-token API endpoints.
func pageHandler(app app.AppInterface, filePath string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(public.PublicFS(), filePath)
		if err != nil {
			http.Error(w, "page not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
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
