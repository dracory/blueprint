package chatcompletion

import "strings"

// defaultSystemPrompt is the v1 fallback when the persona prompt has no
// content.
const defaultSystemPrompt = "You are a helpful assistant."

// toolInstruction is appended to the system prompt when the persona has
// MCP servers enabled, exactly as v1.
const toolInstruction = `If you need to use a tool, respond with a single JSON object and nothing else: {"type":"tool_call","tool":"serverId.toolName","arguments":{...}}. Otherwise respond normally.`

// buildSystemPrompt assembles the system prompt from the prompt content
// and the MCP tool instruction, preserving v1 ordering.
func buildSystemPrompt(promptContent string, hasMcpServers bool) string {
	systemPrompt := strings.TrimSpace(promptContent)
	if systemPrompt == "" {
		systemPrompt = defaultSystemPrompt
	}
	if hasMcpServers {
		systemPrompt = systemPrompt + "\n\n" + toolInstruction
	}
	return systemPrompt
}

// buildChatPrompt flattens conversation history into the v1 "role: content"
// line format, skipping entries with empty role or content. The ordering of
// the input messages is preserved exactly.
func buildChatPrompt(messages []Message) string {
	if len(messages) == 0 {
		return ""
	}

	b := strings.Builder{}
	for _, m := range messages {
		role := strings.TrimSpace(m.Role)
		content := strings.TrimSpace(m.Content)
		if role == "" || content == "" {
			continue
		}
		b.WriteString(role)
		b.WriteString(": ")
		b.WriteString(content)
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

// extractAgentID implements the v1 polymorphic agent reference: either a
// plain string ID or an object with an "id" field.
func extractAgentID(v any) string {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case map[string]any:
		if idAny, ok := t["id"]; ok {
			if idStr, ok := idAny.(string); ok {
				return strings.TrimSpace(idStr)
			}
		}
	}
	return ""
}
