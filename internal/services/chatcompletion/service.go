// Package chatcompletion contains the chat completion and message
// regeneration orchestration ported from v1. The API controllers are thin
// adapters over this service; all context loading, prompt construction,
// LLM invocation, MCP tool-loop execution, persistence, and debug metadata
// construction lives here behind small replaceable collaborator interfaces
// so tests never touch a real provider or MCP server.
package chatcompletion

import (
	"context"
	"encoding/json"

	"project/internal/app"
	"project/internal/mcpclient"
	"project/pkg/agentstore"

	"github.com/dracory/llm"
)

// maxToolCalls is the v1 bounded tool-call loop limit. Iteration indices
// 0..maxToolCalls-1 may execute tools; a tool request at index maxToolCalls
// stops the loop with "tool call limit reached".
const maxToolCalls = 3

// maxOutputTokens is the v1 fixed output budget used both in the LLM
// request and in context-length validation.
const maxOutputTokens = 4096

// Message is one conversation message in the completion request contract.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CompletionInput is the explicit input of one chat completion run.
type CompletionInput struct {
	// OwnerID is the authenticated user ID; chats are owned resources.
	OwnerID string
	// ChatID is the target chat (JSON key chatId in v1).
	ChatID string
	// Agent is the v1 polymorphic agent reference: a string ID or an
	// object with an "id" field.
	Agent any
	// ModelID optionally overrides the persona model (JSON key modelId).
	ModelID string
	// Messages is the conversation history in order, ending with the new
	// user message.
	Messages []Message
	// Secrets carries additional request-scoped sensitive values (such as
	// the caller's session token) that must be scrubbed from metadata,
	// feedback, and output if echoed. They are never persisted.
	Secrets []string
}

// CompletionResult is the outcome of a completion run. v1 returns LLM and
// tool-loop failures as successful responses carrying a human-readable
// failure Content plus Debug details, so Content is always the
// user-visible assistant text.
type CompletionResult struct {
	Content string
	Debug   map[string]any
}

// RegenerateInput is the explicit input of one regeneration run.
type RegenerateInput struct {
	OwnerID   string
	MessageID string
	// Secrets carries request-scoped sensitive values (such as the
	// caller's session token) that must be scrubbed from metadata and
	// output if echoed. They are never persisted.
	Secrets []string
}

// TextGenerator is the narrow LLM behavior the service needs. It is
// satisfied by llm.LlmInterface and trivially faked in tests.
type TextGenerator interface {
	GenerateText(systemPrompt string, userPrompt string, options ...llm.LlmOptions) (string, error)
}

// LLMConfig carries the provider connection settings needed to construct
// one text generator. APIKey is secret material: it is passed to the
// provider client only and must never be logged or persisted.
type LLMConfig struct {
	APIKey   string
	APIURL   string
	ModelKey string
}

// LLMFactory constructs text generators from provider configuration. The
// default implementation uses dracory/llm; tests inject fakes.
type LLMFactory interface {
	NewTextGenerator(cfg LLMConfig) (TextGenerator, error)
}

// ToolInvoker invokes one MCP tool on an already validated server. The
// default implementation delegates credential resolution and JSON-RPC to
// internal/services/mcptools and internal/mcpclient; tests inject fakes.
type ToolInvoker interface {
	CallTool(
		ctx context.Context,
		server agentstore.McpServerInterface,
		toolName string,
		arguments json.RawMessage,
	) (mcpclient.CallToolResult, error)
}

// TokenCounter approximates token counts for context-length validation.
// The default is v1's simple word/punctuation counter; the interface is
// replaceable so a real tokenizer can be dropped in later.
type TokenCounter interface {
	CountTokens(text string) int
}

// Service orchestrates chat completion and regeneration.
type Service struct {
	app          app.AppInterface
	llmFactory   LLMFactory
	invoker      ToolInvoker
	tokenCounter TokenCounter
}

// ServiceOption customizes service collaborators.
type ServiceOption func(*Service)

// WithLLMFactory replaces the LLM factory (tests use fakes).
func WithLLMFactory(factory LLMFactory) ServiceOption {
	return func(s *Service) {
		if factory != nil {
			s.llmFactory = factory
		}
	}
}

// WithToolInvoker replaces the MCP tool invoker (tests use fakes).
func WithToolInvoker(invoker ToolInvoker) ServiceOption {
	return func(s *Service) {
		if invoker != nil {
			s.invoker = invoker
		}
	}
}

// WithTokenCounter replaces the token counter.
func WithTokenCounter(counter TokenCounter) ServiceOption {
	return func(s *Service) {
		if counter != nil {
			s.tokenCounter = counter
		}
	}
}

// NewService constructs the service with production defaults. A nil
// application is tolerated at construction so controllers can report the
// v1 "agent store is required" error at request time.
func NewService(application app.AppInterface, options ...ServiceOption) *Service {
	s := &Service{
		app:          application,
		tokenCounter: wordTokenCounter{},
	}
	s.llmFactory = NewDracoryLLMFactory(application)
	s.invoker = NewMcpToolInvoker(application)
	for _, opt := range options {
		opt(s)
	}
	return s
}
