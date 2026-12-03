package chatcompletion

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"project/internal/mcpclient"
	"project/pkg/agentstore"

	"github.com/dracory/llm"
	"github.com/dromara/carbon/v2"
)

// Complete runs one chat completion: it validates the request, loads the
// chat and entity context, persists the new user message, executes the LLM
// call (with the bounded MCP tool loop when the persona has MCP servers),
// persists the assistant response, and returns the v1-compatible result.
//
// Validation failures are returned as *PublicError. LLM and tool failures
// are not Go errors: following v1 they produce a successful result whose
// Content is a human-readable failure message and whose Debug metadata
// carries the details.
func (s *Service) Complete(ctx context.Context, input CompletionInput) (*CompletionResult, error) {
	return s.complete(ctx, input, true)
}

// complete is the shared pipeline. persistMessages is false on the
// regeneration path, where the caller performs its own persistence.
func (s *Service) complete(
	ctx context.Context,
	input CompletionInput,
	persistMessages bool,
) (*CompletionResult, error) {
	if s.app == nil || s.app.IsDisabledAgentStore() {
		return nil, publicError("agent store is required")
	}
	if strings.TrimSpace(input.OwnerID) == "" {
		return nil, publicError("user is required")
	}

	chatID := strings.TrimSpace(input.ChatID)
	if chatID == "" {
		return nil, publicError("chat id is required")
	}

	// Chat ownership validation. The inspected v1 completion controller
	// never loaded the chat, so any authenticated user could run
	// completions against another user's chat ID; validating ownership
	// here is a deliberate security fix. The ordering stays ahead of the
	// persona/prompt/model/provider chain so no other user's configuration
	// is touched before authorization.
	store := s.app.GetAgentStore()
	chat, err := store.ChatFindByID(ctx, chatID)
	if err != nil {
		s.logError("failed to load chat", err)
		return nil, publicError("failed to find chat")
	}
	if chat == nil || chat.GetOwnerID() != input.OwnerID || isSoftDeleted(chat.GetSoftDeletedAt()) {
		return nil, publicError("chat not found")
	}

	cc, err := s.prepareContext(ctx, &input)
	if err != nil {
		return nil, err
	}

	if persistMessages {
		s.persistTrailingUserMessage(ctx, chatID, input.OwnerID, &input, cc)
	}

	content, debug := s.execute(ctx, &input, cc)

	if persistMessages {
		s.persistAssistantMessage(ctx, chatID, input.OwnerID, content, debug)
	}

	return &CompletionResult{Content: content, Debug: debug}, nil
}

// execute dispatches to the plain or tool-loop completion paths depending
// on whether the persona has MCP servers configured, matching v1.
func (s *Service) execute(
	ctx context.Context,
	input *CompletionInput,
	cc *completionContext,
) (string, map[string]any) {
	if len(cc.persona.GetMcpServerIDs()) == 0 {
		return s.executeOnce(ctx, input, cc)
	}
	return s.executeWithTools(ctx, input, cc)
}

// generateOnce performs one validated LLM round. ok is false when the
// round failed; failureContent is the v1 user-facing failure text and
// responseData carries the redacted, user-safe error detail. Context
// length failures are recorded without end timestamps, matching v1.
func (s *Service) generateOnce(
	cc *completionContext,
) (out string, failureContent string, responseData map[string]any, timestamps map[string]string, ok bool) {
	requestStart := time.Now()

	if err := validateContextLength(s.tokenCounter, cc.systemPrompt, cc.userPrompt, cc.modelKey, cc.model); err != nil {
		s.logError("context length validation failed", err)
		failureContent = "Failed to generate response (context length exceeded)"
		timestamps = timestampsStarted(requestStart)
		// The error itself is safe (no secrets); the caller embeds it in
		// the request data exactly as v1 did.
		return "", failureContent, map[string]any{"error": err.Error()}, timestamps, false
	}

	out, err := cc.generator.GenerateText(cc.systemPrompt, cc.userPrompt, llm.LlmOptions{
		MaxTokens:   maxOutputTokens,
		Temperature: llm.PtrFloat64(0.7),
		Logger:      s.app.GetLogger(),
	})
	requestEnd := time.Now()
	timestamps = timestampsSince(requestStart, requestEnd)

	if err != nil {
		// Provider errors can echo credential material; the API key is
		// redacted before the error reaches metadata or logs. The provider
		// key itself is never logged or stored.
		safeError := redactSecrets(err.Error(), cc.provider.GetAPIKey())
		if s.app.GetLogger() != nil {
			s.app.GetLogger().Error("LLM completion request failed",
				slog.String("error", safeError),
				slog.String("provider", cc.provider.GetName()),
				slog.String("model", cc.model.GetName()),
				slog.String("endpoint", cc.provider.GetAPIUrl()))
		}
		failureContent = "Failed to generate response"
		return "", failureContent, map[string]any{"error": safeError}, timestamps, false
	}

	return out, "", nil, timestamps, true
}

// executeOnce is the v1 single-round completion path used when the persona
// has no MCP servers.
func (s *Service) executeOnce(
	ctx context.Context,
	input *CompletionInput,
	cc *completionContext,
) (string, map[string]any) {
	out, failureContent, responseData, timestamps, ok := s.generateOnce(cc)

	if !ok {
		requestData := buildRequestData(input, cc, responseError(responseData))
		metadata := createDebugMetadata(requestData, responseData, buildModelMetadata(cc.model), timestamps)
		return failureContent, metadata
	}

	serverID, toolName, _, isToolCall := parseToolCall(out)
	if isToolCall {
		content := "tool call requested but no mcp servers are enabled for this agent"
		requestData := buildRequestData(input, cc, "")
		requestData["tool_calls"] = 0

		responseData := map[string]any{
			"content":      out,
			"tool_calls":   0,
			"is_tool_call": true,
			"server_id":    serverID,
			"tool":         toolName,
		}

		metadata := createDebugMetadata(requestData, responseData, buildModelMetadata(cc.model), timestamps)
		return content, metadata
	}

	requestData := buildRequestData(input, cc, "")
	requestData["tool_calls"] = 0

	finalResponseData := map[string]any{
		"content":      out,
		"tool_calls":   0,
		"is_tool_call": false,
	}

	metadata := createDebugMetadata(requestData, finalResponseData, buildModelMetadata(cc.model), timestamps)
	return out, metadata
}

// executeWithTools is the v1 bounded MCP tool-call loop. Iterations
// 0..maxToolCalls-1 may execute tools; a tool request at the final
// iteration stops the loop with "tool call limit reached". Tool results
// and tool errors are appended to the user prompt as v1 "tool_result:"
// lines so the model can react to them.
func (s *Service) executeWithTools(
	ctx context.Context,
	input *CompletionInput,
	cc *completionContext,
) (string, map[string]any) {
	var accumulated map[string]any

	appendToolEvent := func(key string, event map[string]any) {
		if accumulated == nil {
			accumulated = make(map[string]any)
		}
		events, _ := accumulated[key].([]map[string]any)
		events = append(events, event)
		accumulated[key] = events
	}

	for toolCallIndex := 0; toolCallIndex <= maxToolCalls; toolCallIndex++ {
		out, failureContent, responseData, timestamps, ok := s.generateOnce(cc)

		if !ok {
			requestData := buildRequestData(input, cc, responseError(responseData))
			metadata := createDebugMetadata(requestData, responseData, buildModelMetadata(cc.model), timestamps)
			mergeToolEvents(metadata, accumulated)
			return failureContent, metadata
		}

		serverID, toolName, args, isToolCall := parseToolCall(out)
		if !isToolCall {
			requestData := buildRequestData(input, cc, "")
			requestData["tool_calls"] = toolCallIndex

			finalResponseData := map[string]any{
				"content":      out,
				"tool_calls":   toolCallIndex,
				"is_tool_call": false,
			}

			metadata := createDebugMetadata(requestData, finalResponseData, buildModelMetadata(cc.model), timestamps)
			// v1 discarded the accumulated tool events when the final answer
			// metadata was built; retaining them is a deliberate compatibility
			// fix because the task contract requires tool-call details in the
			// persisted debug metadata.
			mergeToolEvents(metadata, accumulated)
			return out, metadata
		}

		if toolCallIndex == maxToolCalls {
			return "tool call limit reached", accumulated
		}

		if !mcpServerAllowed(cc.persona, serverID) {
			cc.userPrompt = cc.userPrompt + "\n\n" + "tool_result: mcp server is not enabled for this agent"
			continue
		}

		toolRes, err := s.executeMcpToolCall(ctx, serverID, toolName, args)
		if err != nil {
			errStr := redactSecrets(err.Error(), cc.provider.GetAPIKey())
			cc.userPrompt = cc.userPrompt + "\n\n" + "tool_result: " + errStr
			appendToolEvent("mcp_errors", map[string]any{
				"server_id": serverID,
				"tool":      toolName,
				"error":     errStr,
				"at":        time.Now().Format(time.RFC3339Nano),
			})
			continue
		}

		resBytes, _ := json.Marshal(toolRes)
		cc.userPrompt = cc.userPrompt + "\n\n" + "tool_result: " + string(resBytes)
		appendToolEvent("mcp_calls", map[string]any{
			"server_id": serverID,
			"tool":      toolName,
			"at":        time.Now().Format(time.RFC3339Nano),
		})
	}

	// Unreachable in practice because every loop path returns; kept as a
	// defensive fallback matching the v1 outer return shape.
	return "", accumulated
}

// executeMcpToolCall validates the target server in the v1 order and
// invokes the tool through the shared invoker. All errors are safe public
// strings; internal causes are logged. The v1 25-second request budget
// bounding the 20-second HTTP client is preserved.
func (s *Service) executeMcpToolCall(
	ctx context.Context,
	serverID string,
	toolName string,
	args json.RawMessage,
) (mcpclient.CallToolResult, error) {
	store := s.app.GetAgentStore()

	server, err := store.McpFindByID(ctx, serverID)
	if err != nil {
		s.logError("failed to load mcp server", err)
		return mcpclient.CallToolResult{}, errors.New("failed to find mcp server")
	}
	if server == nil {
		return mcpclient.CallToolResult{}, errors.New("mcp server not found")
	}
	if isSoftDeleted(server.GetSoftDeletedAt()) {
		return mcpclient.CallToolResult{}, errors.New("mcp server is deleted")
	}
	if !server.GetEnabled() {
		return mcpclient.CallToolResult{}, errors.New("mcp server is disabled")
	}

	callCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	return s.invoker.CallTool(callCtx, server, toolName, args)
}

// mcpServerAllowed reports whether the server is in the persona's enabled
// MCP server list, matching the v1 string comparison.
func mcpServerAllowed(persona agentstore.PersonaInterface, serverID string) bool {
	for _, id := range persona.GetMcpServerIDs() {
		if strings.TrimSpace(id) == serverID {
			return true
		}
	}
	return false
}

// mergeToolEvents copies accumulated mcp_calls/mcp_errors entries into the
// final metadata map.
func mergeToolEvents(metadata map[string]any, accumulated map[string]any) {
	if metadata == nil || accumulated == nil {
		return
	}
	for key, value := range accumulated {
		metadata[key] = value
	}
}

func responseError(responseData map[string]any) string {
	if responseData == nil {
		return ""
	}
	errStr, _ := responseData["error"].(string)
	return errStr
}

// persistTrailingUserMessage stores the final user message of the payload
// unless the chat's most recent stored message is already that exact
// message. This dedupe keeps compatibility with clients that persist the
// user message themselves through /api/chat-message-create before calling
// completion (the v1 dashboard flow) while guaranteeing server-side
// persistence for direct API consumers.
func (s *Service) persistTrailingUserMessage(
	ctx context.Context,
	chatID string,
	ownerID string,
	input *CompletionInput,
	cc *completionContext,
) {
	if len(input.Messages) == 0 {
		return
	}
	last := input.Messages[len(input.Messages)-1]
	if strings.TrimSpace(last.Role) != "user" || strings.TrimSpace(last.Content) == "" {
		return
	}

	store := s.app.GetAgentStore()
	stored, _, err := store.ChatMessageList(ctx, agentstore.ChatMessageQuery{
		ChatID:  chatID,
		OwnerID: ownerID,
		Limit:   1,
		OrderBy: "created_at desc",
	})
	if err == nil && len(stored) > 0 {
		latest := stored[0]
		if latest.GetRole() == "user" && latest.GetContent() == last.Content && !isSoftDeleted(latest.GetSoftDeletedAt()) {
			return
		}
	}

	requestData := buildRequestData(input, cc, "")
	metadata := createDebugMetadata(requestData, nil, buildModelMetadata(cc.model), timestampsStarted(time.Now()))
	s.storeChatMessage(ctx, chatID, ownerID, "user", strings.TrimSpace(last.Content), metadata)
}

// persistAssistantMessage stores the assistant response with the full
// debug metadata. Empty responses are not stored.
func (s *Service) persistAssistantMessage(
	ctx context.Context,
	chatID string,
	ownerID string,
	content string,
	debug map[string]any,
) {
	if strings.TrimSpace(content) == "" {
		return
	}
	s.storeChatMessage(ctx, chatID, ownerID, "assistant", content, debug)
}

// storeChatMessage persists one chat message. Failures are logged but do
// not fail the completion, matching v1's best-effort persistence.
func (s *Service) storeChatMessage(
	ctx context.Context,
	chatID string,
	ownerID string,
	role string,
	content string,
	metadata map[string]any,
) agentstore.ChatMessageInterface {
	now := carbon.Now(carbon.UTC).ToDateTimeString()

	m := agentstore.NewChatMessage()
	m.SetChatID(chatID)
	m.SetOwnerID(ownerID)
	m.SetRole(role)
	m.SetContent(content)
	m.SetStatus(agentstore.STATUS_ACTIVE)
	m.SetCreatedAt(now)
	m.SetUpdatedAt(now)
	if metadata != nil {
		m.SetMetadata(metadata)
	}

	if err := s.app.GetAgentStore().ChatMessageCreate(ctx, m); err != nil {
		s.logError("failed to create chat message", err)
		return nil
	}
	return m
}

func (s *Service) logError(message string, err error) {
	if err == nil || s.app == nil || s.app.GetLogger() == nil {
		return
	}
	s.app.GetLogger().Error(message, slog.String("error", err.Error()))
}

// isSoftDeleted treats any non-empty value other than the active sentinel
// as a deletion marker. Values hydrated through SQLite may carry a
// timezone suffix, so only the datetime prefix is compared.
func isSoftDeleted(softDeletedAt string) bool {
	softDeletedAt = strings.TrimSpace(softDeletedAt)
	if len(softDeletedAt) >= len(agentstore.MAX_DATETIME) {
		softDeletedAt = softDeletedAt[:len(agentstore.MAX_DATETIME)]
		if softDeletedAt[10] == 'T' {
			softDeletedAt = softDeletedAt[:10] + " " + softDeletedAt[11:]
		}
	}
	return softDeletedAt != "" && softDeletedAt != agentstore.MAX_DATETIME
}
