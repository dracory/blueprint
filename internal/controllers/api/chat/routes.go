package chat

import (
	"project/internal/app"
	"project/internal/middlewares"

	"github.com/dracory/rtr"
)

// Routes registers the protected chat API: CRUD endpoints plus the T09
// completion and regeneration orchestration endpoints.
func Routes(application app.AppInterface) []rtr.RouteInterface {
	middleware := []rtr.MiddlewareInterface{middlewares.NewAPIAuthMiddleware(application)}
	return []rtr.RouteInterface{
		rtr.PostJSON("/api/chat-count", NewChatCountController(application).Handler).
			SetName("API > Chat Count").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/chat-list", NewChatListController(application).Handler).
			SetName("API > Chat List").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/chat-find-by-id", NewChatFindByIDController(application).Handler).
			SetName("API > Chat Find By ID").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/chat-create", NewChatCreateController(application).Handler).
			SetName("API > Chat Create").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/chat-update", NewChatUpdateController(application).Handler).
			SetName("API > Chat Update").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/chat-soft-delete", NewChatSoftDeleteController(application).Handler).
			SetName("API > Chat Soft Delete").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/chat-message-list", NewChatMessageListController(application).Handler).
			SetName("API > Chat Message List").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/chat-message-create", NewChatMessageCreateController(application).Handler).
			SetName("API > Chat Message Create").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/chat-message-update", NewChatMessageUpdateController(application).Handler).
			SetName("API > Chat Message Update").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/chat-message-soft-delete", NewChatMessageSoftDeleteController(application).Handler).
			SetName("API > Chat Message Soft Delete").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/chat-completion", NewChatCompletionController(application).Handler).
			SetName("API > Chat Completion").
			AddBeforeMiddlewares(middleware),
		rtr.PostJSON("/api/chat-message-regenerate", NewChatMessageRegenerateController(application).Handler).
			SetName("API > Chat Message Regenerate").
			AddBeforeMiddlewares(middleware),
	}
}
