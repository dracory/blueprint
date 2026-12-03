package chat

import (
	"net/http"

	"project/internal/app"
	"project/internal/controllers/auth/shared"
	"project/internal/services/chatcompletion"

	"github.com/dracory/api"
)

// ChatCompletionController is the thin HTTP adapter over the chat
// completion service. All orchestration lives in
// internal/services/chatcompletion; this controller only decodes the v1
// payload, authenticates the owner, and maps the result to the v1
// response envelope.
type ChatCompletionController struct {
	app     app.AppInterface
	service *chatcompletion.Service
}

// NewChatCompletionController constructs the controller. Service options
// exist so tests can inject fake LLM factories and tool invokers;
// production wiring passes none.
func NewChatCompletionController(
	application app.AppInterface,
	serviceOptions ...chatcompletion.ServiceOption,
) *ChatCompletionController {
	return &ChatCompletionController{
		app:     application,
		service: chatcompletion.NewService(application, serviceOptions...),
	}
}

// sessionTokenSecrets extracts the bearer token as scrub-protected secret
// material. The token itself is never stored anywhere by the service.
func sessionTokenSecrets(r *http.Request) []string {
	token := shared.NormalizeAPIAuthorizationToken(r.Header.Get("Authorization"))
	if token == "" {
		return nil
	}
	return []string{token}
}

type chatCompletionRequestPayload struct {
	Agent    any                      `json:"agent"`
	Messages []chatcompletion.Message `json:"messages"`
	ModelID  string                   `json:"modelId"`
	ChatID   string                   `json:"chatId"`
}

// Handler handles POST /api/chat-completion.
func (c *ChatCompletionController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}

	userID := authenticatedUserID(r)
	if userID == "" {
		return api.Error("user is required").ToString()
	}

	payload := chatCompletionRequestPayload{}
	decodeJSONBody(r, &payload)

	result, err := c.service.Complete(r.Context(), chatcompletion.CompletionInput{
		OwnerID:  userID,
		ChatID:   payload.ChatID,
		Agent:    payload.Agent,
		ModelID:  payload.ModelID,
		Messages: payload.Messages,
		// The session token is registered as request-scoped secret material
		// so it can never leak through echoed metadata or output. It is
		// never persisted by the service.
		Secrets: sessionTokenSecrets(r),
	})
	if err != nil {
		return api.Error(err.Error()).ToString()
	}

	return api.SuccessWithData("success", map[string]any{
		"assistant": map[string]any{
			"content": result.Content,
		},
		"debug": result.Debug,
	}).ToString()
}
