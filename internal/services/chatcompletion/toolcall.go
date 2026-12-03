package chatcompletion

import (
	"encoding/json"
	"strings"
)

// toolCallRequest is the v1 tool-call instruction format the system prompt
// teaches the model to emit as a bare JSON object.
type toolCallRequest struct {
	Type      string          `json:"type"`
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments"`
}

// parseToolCall parses a v1 tool-call instruction of the form
// {"type":"tool_call","tool":"serverId.toolName","arguments":{...}} from
// raw LLM output. Anything that is not exactly this shape — plain text,
// malformed JSON, a missing type or a tool name without a server/tool
// pair — is not a tool call, matching v1.
func parseToolCall(s string) (serverID string, toolName string, args json.RawMessage, ok bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", "", nil, false
	}

	var req toolCallRequest
	if err := json.Unmarshal([]byte(s), &req); err != nil {
		return "", "", nil, false
	}
	if strings.TrimSpace(req.Type) != "tool_call" {
		return "", "", nil, false
	}
	tool := strings.TrimSpace(req.Tool)
	if tool == "" {
		return "", "", nil, false
	}
	parts := strings.SplitN(tool, ".", 2)
	if len(parts) != 2 {
		return "", "", nil, false
	}
	serverID = strings.TrimSpace(parts[0])
	toolName = strings.TrimSpace(parts[1])
	if serverID == "" || toolName == "" {
		return "", "", nil, false
	}
	return serverID, toolName, req.Arguments, true
}
