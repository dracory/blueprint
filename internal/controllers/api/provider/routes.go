package provider

import (
	"project/internal/app"
	"project/internal/middlewares"

	"github.com/dracory/rtr"
)

// Routes registers the protected provider catalog API.
func Routes(application app.AppInterface) []rtr.RouteInterface {
	middleware := []rtr.MiddlewareInterface{middlewares.NewAPIAuthMiddleware(application)}
	return []rtr.RouteInterface{
		rtr.PostJSON("/api/provider-list", NewProviderListController(application).Handler).
			SetName("API > Provider List").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/provider-find-by-id", NewProviderFindByIDController(application).Handler).
			SetName("API > Provider Find By ID").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/provider-create", NewProviderCreateController(application).Handler).
			SetName("API > Provider Create").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/provider-update", NewProviderUpdateController(application).Handler).
			SetName("API > Provider Update").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/provider-soft-delete", NewProviderSoftDeleteController(application).Handler).
			SetName("API > Provider Soft Delete").
			AddBeforeMiddlewares(middleware),
	}
}
