// Package product serves the split product UI: user pages under /user/*
// and administrator pages under /admin/* as embedded static files, plus the
// legacy /dashboard/* redirect surface.
//
// Routes in this package must be registered before the scaffold user/admin
// catch-all routes and the website CMS catch-all so the product paths win.
package product

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"project/internal/app"
	"project/internal/links"
	"project/internal/middlewares"
	"project/public"

	"github.com/dracory/rtr"
)

// pageSpec maps a canonical product URL to its embedded file under public/.
type pageSpec struct {
	path string
	file string
	name string
}

// Routes returns the product UI routes. User pages require an authenticated
// user; admin pages require an administrator or superuser. Protection is
// enforced by route middleware, never by client-side hiding alone.
func Routes(app app.AppInterface) []rtr.RouteInterface {
	routes := []rtr.RouteInterface{}

	userPages := []pageSpec{
		{links.USER_HOME, "user/index.html", "home"},
		{links.PRODUCT_USER_CHATS, "user/chats/index.html", "chats"},
		{links.PRODUCT_USER_CHAT, "user/chat/index.html", "chat"},
		{links.PRODUCT_USER_PERSONAS, "user/personas/index.html", "personas"},
		{links.PRODUCT_USER_PROMPTS, "user/prompts/index.html", "prompts"},
	}
	for _, p := range userPages {
		route := rtr.NewRoute().
			SetName("Product > User > " + p.name).
			SetPath(p.path).
			SetHandler(pageHandler(app, p.file))
		route.AddBeforeMiddlewares([]rtr.MiddlewareInterface{
			middlewares.NewUserMiddleware(app),
			middlewares.NewEmailAllowlistMiddleware(app),
		})
		routes = append(routes, route)
	}

	adminPages := []pageSpec{
		{links.PRODUCT_ADMIN_HOME, "admin/home/index.html", "home"},
		{links.PRODUCT_ADMIN_PROVIDERS, "admin/providers/index.html", "providers"},
		{links.PRODUCT_ADMIN_MODELS, "admin/models/index.html", "models"},
		{links.PRODUCT_ADMIN_MCPS, "admin/mcps/index.html", "mcps"},
	}
	for _, p := range adminPages {
		route := rtr.NewRoute().
			SetName("Product > Admin > " + p.name).
			SetPath(p.path).
			SetHandler(pageHandler(app, p.file))
		route.AddBeforeMiddlewares([]rtr.MiddlewareInterface{
			middlewares.NewAdminMiddleware(app),
			middlewares.NewEmailAllowlistMiddleware(app),
		})
		routes = append(routes, route)
	}

	// Every remaining file under public/user and public/admin (page
	// index.html files at their literal paths, plus assets such as
	// /user/chat/script.js) gets an explicit route so the scaffold
	// /user/* and /admin/* catch-alls cannot shadow product files for
	// authenticated users. HTML files go through pageHandler so they
	// still receive the admin-flag bootstrap snippet.
	routes = append(routes, productFileRoutes(app)...)

	// /admin lands on the admin dashboard. The scaffold admin home controller
	// stays reachable only through its catch-all for non-product paths; the
	// exact /admin entry point now redirects to /admin/home.
	for _, path := range []string{links.ADMIN_HOME, links.ADMIN_HOME + "/"} {
		routes = append(routes, rtr.NewRoute().
			SetName("Product > Admin > Home Redirect").
			SetPath(path).
			SetHandler(adminHomeRedirect))
	}

	// Legacy /dashboard/* URLs permanently redirect to the canonical product
	// paths so old links and bookmarks keep working.
	routes = append(routes,
		rtr.NewRoute().
			SetName("Product > Dashboard Redirect").
			SetPath(links.DASHBOARD_LEGACY).
			SetHandler(dashboardRedirect),
		rtr.NewRoute().
			SetName("Product > Dashboard Redirect > Catch All").
			SetPath(links.DASHBOARD_LEGACY+links.CATCHALL).
			SetHandler(dashboardRedirect),
	)

	return routes
}

// adminHomeRedirect sends /admin to the admin dashboard landing page.
func adminHomeRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, links.PRODUCT_ADMIN_HOME, http.StatusPermanentRedirect)
}

// productFileRoutes walks the embedded public/user and public/admin trees
// and registers an authenticated route for every file, mapping
// "user/chat/script.js" to "/user/chat/script.js". Routes for the "admin"
// tree require an administrator; routes for the "user" tree require any
// authenticated user.
func productFileRoutes(app app.AppInterface) []rtr.RouteInterface {
	routes := []rtr.RouteInterface{}

	for _, area := range []string{"user", "admin"} {
		_ = fs.WalkDir(public.PublicFS(), area, func(filePath string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}

			urlPath := "/" + filePath
			name := strings.ReplaceAll(strings.TrimSuffix(filePath, "/index.html"), "/", " > ")

			handler := assetHandler(filePath)
			if strings.HasSuffix(filePath, ".html") {
				handler = pageHandler(app, filePath)
			}

			route := rtr.NewRoute().
				SetName("Product > " + area + " > File > " + name).
				SetPath(urlPath).
				SetHandler(handler)

			middlewaresToAdd := []rtr.MiddlewareInterface{
				middlewares.NewEmailAllowlistMiddleware(app),
			}
			if area == "admin" {
				middlewaresToAdd = append([]rtr.MiddlewareInterface{
					middlewares.NewAdminMiddleware(app),
				}, middlewaresToAdd...)
			} else {
				middlewaresToAdd = append([]rtr.MiddlewareInterface{
					middlewares.NewUserMiddleware(app),
				}, middlewaresToAdd...)
			}
			route.AddBeforeMiddlewares(middlewaresToAdd)

			routes = append(routes, route)
			return nil
		})
	}

	return routes
}

// assetHandler serves a non-HTML embedded product file with a Content-Type
// derived from its extension.
func assetHandler(filePath string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(public.PublicFS(), filePath)
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		if contentType := staticAssetContentType(filePath); contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}

// staticAssetContentType maps product asset extensions to MIME types.
func staticAssetContentType(filePath string) string {
	switch strings.ToLower(path.Ext(filePath)) {
	case ".css":
		return "text/css; charset=utf-8"
	case ".gif":
		return "image/gif"
	case ".ico":
		return "image/x-icon"
	case ".jpeg", ".jpg":
		return "image/jpeg"
	case ".js", ".mjs":
		return "application/javascript; charset=utf-8"
	case ".json":
		return "application/json"
	case ".map":
		return "application/json"
	case ".png":
		return "image/png"
	case ".svg":
		return "image/svg+xml"
	case ".ttf":
		return "font/ttf"
	case ".webp":
		return "image/webp"
	case ".woff":
		return "font/woff"
	case ".woff2":
		return "font/woff2"
	}
	return "application/octet-stream"
}
