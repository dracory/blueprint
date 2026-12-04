package public

import (
	"io/fs"
	"strings"
	"testing"
)

// readChatScript loads the embedded dashboard chat script for invariant
// checks. The script is embedded, so the tested bytes are exactly the bytes
// the binary serves.
func readChatScript(t *testing.T) string {
	t.Helper()
	data, err := fs.ReadFile(PublicFS(), "dashboard/chat/script.js")
	if err != nil {
		t.Fatalf("expected embedded dashboard/chat/script.js: %v", err)
	}
	return string(data)
}

// TestChatScript_NoAssistantPostPersistence guards the release-critical T12
// invariant: the server-side /api/chat-completion endpoint persists the
// assistant response itself, so the dashboard must not independently
// post-persist assistant content through /api/chat-message-create. The only
// legitimate chat-message-create call in the script is the user-message
// pre-persistence, which the server deduplicates. Reintroducing assistant
// post-persistence duplicates an assistant row for every successful
// completion, so exactly one chat-message-create occurrence is allowed.
func TestChatScript_NoAssistantPostPersistence(t *testing.T) {
	t.Parallel()

	script := readChatScript(t)

	createCalls := strings.Count(script, "apiPost('/api/chat-message-create'")
	if createCalls != 1 {
		t.Errorf("expected exactly 1 apiPost('/api/chat-message-create') call (user pre-persistence), found %d", createCalls)
	}

	if strings.Contains(script, "role: 'assistant'") {
		t.Error("script must not create assistant messages client-side; the server persists the assistant response")
	}
}

// TestChatScript_CompletionContractPreserved proves the fix did not alter
// the endpoint contract: the completion payload still carries chatId, the
// agent reference, and the message list, and the regenerate endpoint is
// unchanged.
func TestChatScript_CompletionContractPreserved(t *testing.T) {
	t.Parallel()

	script := readChatScript(t)

	required := []string{
		"/api/chat-completion",
		"chatId: chat.id",
		"agent: { id: chat.agentId }",
		"messages: messagesForCompletion()",
		"/api/chat-message-regenerate",
		"message_id: messageId",
		"swiftai.chat.modelOverride",
	}
	for _, needle := range required {
		if !strings.Contains(script, needle) {
			t.Errorf("expected chat script to contain %q", needle)
		}
	}
}

// TestChatScript_SoftDeletedMessagesNotRendered guards the regeneration
// duplication invariant: regeneration soft-deletes the original assistant
// message and creates a replacement, so rendering soft-deleted rows would
// display indistinguishable duplicate assistant content. The script must
// map and filter the is_soft_deleted flag out of the rendered list.
func TestChatScript_SoftDeletedMessagesNotRendered(t *testing.T) {
	t.Parallel()

	script := readChatScript(t)

	if !strings.Contains(script, "is_soft_deleted") {
		t.Error("expected chat script to map the is_soft_deleted message flag")
	}
	if !strings.Contains(script, "!m.isSoftDeleted") {
		t.Error("expected chat script to filter soft-deleted messages out of the rendered list")
	}
}
