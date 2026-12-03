package model

import (
	"project/internal/app"
	"project/internal/middlewares"

	"github.com/dracory/rtr"
)

// Routes registers the protected model catalog API, including the
// administrator-only OpenRouter synchronization enqueue endpoint.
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
		rtr.PostJSON("/api/openrouter-sync-models", NewOpenRouterSyncController(application).Handler).
			SetName("API > OpenRouter Sync Models").
			AddBeforeMiddlewares(middleware),
	}
}
