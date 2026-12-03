package persona

import (
	"project/internal/app"
	"project/internal/middlewares"

	"github.com/dracory/rtr"
)

// Routes registers the protected persona catalog API.
func Routes(application app.AppInterface) []rtr.RouteInterface {
	middleware := []rtr.MiddlewareInterface{middlewares.NewAPIAuthMiddleware(application)}
	return []rtr.RouteInterface{
		rtr.PostJSON("/api/persona-count", NewPersonaCountController(application).Handler).
			SetName("API > Persona Count").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/persona-list", NewPersonaListController(application).Handler).
			SetName("API > Persona List").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/persona-find-by-id", NewPersonaFindByIDController(application).Handler).
			SetName("API > Persona Find By ID").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/persona-create", NewPersonaCreateController(application).Handler).
			SetName("API > Persona Create").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/persona-update", NewPersonaUpdateController(application).Handler).
			SetName("API > Persona Update").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/persona-soft-delete", NewPersonaSoftDeleteController(application).Handler).
			SetName("API > Persona Soft Delete").
			AddBeforeMiddlewares(middleware),
	}
}
