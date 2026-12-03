package model

import (
	"project/internal/app"
	"project/internal/middlewares"

	"github.com/dracory/rtr"
)

// Routes registers the protected model catalog API. OpenRouter synchronization
// is intentionally not registered here; it belongs to the separate T08 slice.
func Routes(application app.AppInterface) []rtr.RouteInterface {
	middleware := []rtr.MiddlewareInterface{middlewares.NewAPIAuthMiddleware(application)}
	return []rtr.RouteInterface{
		rtr.PostJSON("/api/model-list", NewModelListController(application).Handler).
			SetName("API > Model List").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/model-find-by-id", NewModelFindByIDController(application).Handler).
			SetName("API > Model Find By ID").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/model-create", NewModelCreateController(application).Handler).
			SetName("API > Model Create").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/model-update", NewModelUpdateController(application).Handler).
			SetName("API > Model Update").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/model-soft-delete", NewModelSoftDeleteController(application).Handler).
			SetName("API > Model Soft Delete").
			AddBeforeMiddlewares(middleware),
	}
}
