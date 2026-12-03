package website

import (
	"net/http"
	"project/internal/app"
	"project/internal/links"

	"github.com/dracory/rtr"

	"project/internal/controllers/shared/page_not_found"
	"project/internal/controllers/website/blog"
	"project/internal/controllers/website/cms"
	"project/internal/controllers/website/contact"
	"project/internal/controllers/website/seo"
	"project/internal/controllers/website/swagger"
)

func Routes(app app.AppInterface) []rtr.RouteInterface {
	if app == nil || app.GetConfig() == nil {
		return []rtr.RouteInterface{}
	}

	// Note: the scaffold home route is intentionally not registered. The
	// SwiftAI product landing page is the embedded static site in public/
	// (see internal/routes/static_fallback.go), which serves the home page
	// after the dynamic router yields a 404. When the CMS is enabled, the
	// CMS controller owns the home page instead.
	pageNotFoundRoute := rtr.NewRoute().
		SetName("Shared > Page Not Found Controller").
		SetPath(links.CATCHALL).
		SetHTMLHandler(page_not_found.PageNotFoundController(app).Handler)

	faviconRoute := rtr.NewRoute().
		SetName("Website Favicon").
		SetPath("/favicon.svg").
		SetStringHandler(func(w http.ResponseWriter, r *http.Request) string {
			w.Header().Add("Content-Type", "image/svg+xml .svg .svgz")
			return `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 32 32"><circle cx="20" cy="8" r="1" fill="currentColor"></circle><circle cx="23" cy="8" r="1" fill="currentColor"></circle><circle cx="26" cy="8" r="1" fill="currentColor"></circle><path d="M28 4H4a2.002 2.002 0 0 0-2 2v20a2.002 2.002 0 0 0 2 2h24a2.002 2.002 0 0 0 2-2V6a2.002 2.002 0 0 0-2-2zm0 2v4H4V6zM4 12h6v14H4zm8 14V12h16v14z" fill="currentColor"></path></svg>`
		})

	// These are custom routes for the website, that cannot be served by the CMS
	websiteRoutes := []rtr.RouteInterface{
		faviconRoute,
	}

	// Comment if you do not use the blog routes
	websiteRoutes = append(websiteRoutes, blog.Routes(app)...)
	websiteRoutes = append(websiteRoutes, contact.Routes(app)...)

	// Comment if you do not use the payment routes
	// websiteRoutes = append(websiteRoutes, paymentRoutes...)
	// websiteRoutes = append(websiteRoutes, cart.Routes(app)...)
	websiteRoutes = append(websiteRoutes, seo.Routes(app)...)
	websiteRoutes = append(websiteRoutes, swagger.Routes()...)

	isCmsUsed := app.GetConfig().GetCmsStoreUsed() && app.IsEnabledCmsStore()

	if isCmsUsed {
		websiteRoutes = append(websiteRoutes, cms.Routes(app)...)
	} else {
		websiteRoutes = append(websiteRoutes, []rtr.RouteInterface{pageNotFoundRoute}...)
	}

	return websiteRoutes
}
