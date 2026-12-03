// Package api aggregates the versionless JSON API controllers.
package api

import (
	"project/internal/app"
	apiauth "project/internal/controllers/api/auth"

	"github.com/dracory/rtr"
)

// Routes returns all API routes. Entity routes added by later port slices
// belong here and must use the API authentication middleware unless they are
// explicitly public like login/logout.
func Routes(application app.AppInterface) []rtr.RouteInterface {
	routes := []rtr.RouteInterface{}
	routes = append(routes, apiauth.Routes(application)...)
	return routes
}
