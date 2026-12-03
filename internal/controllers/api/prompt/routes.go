package prompt

import (
	"project/internal/app"
	"project/internal/middlewares"

	"github.com/dracory/rtr"
)

// Routes registers the protected prompt catalog API.
func Routes(application app.AppInterface) []rtr.RouteInterface {
	middleware := []rtr.MiddlewareInterface{middlewares.NewAPIAuthMiddleware(application)}
	return []rtr.RouteInterface{
		rtr.PostJSON("/api/prompt-list", NewPromptListController(application).Handler).
			SetName("API > Prompt List").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/prompt-create", NewPromptCreateController(application).Handler).
			SetName("API > Prompt Create").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/prompt-update", NewPromptUpdateController(application).Handler).
			SetName("API > Prompt Update").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/prompt-soft-delete", NewPromptSoftDeleteController(application).Handler).
			SetName("API > Prompt Soft Delete").
			AddBeforeMiddlewares(middleware),
	}
}
