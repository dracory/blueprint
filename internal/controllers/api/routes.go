// Package api aggregates the versionless JSON API controllers.
package api

import (
	"project/internal/app"
	apiauth "project/internal/controllers/api/auth"
	"project/internal/controllers/api/chat"
	"project/internal/controllers/api/mcp"
	"project/internal/controllers/api/model"
	"project/internal/controllers/api/persona"
	"project/internal/controllers/api/prompt"
	"project/internal/controllers/api/provider"

	"github.com/dracory/rtr"
)

// Routes returns all API routes. Entity routes added by later port slices
// belong here and must use the API authentication middleware unless they are
// explicitly public like login/logout.
func Routes(application app.AppInterface) []rtr.RouteInterface {
	routes := []rtr.RouteInterface{}
	routes = append(routes, apiauth.Routes(application)...)
	routes = append(routes, persona.Routes(application)...)
	routes = append(routes, provider.Routes(application)...)
	routes = append(routes, model.Routes(application)...)
	routes = append(routes, chat.Routes(application)...)
	routes = append(routes, mcp.Routes(application)...)
	routes = append(routes, prompt.Routes(application)...)
	return routes
}
