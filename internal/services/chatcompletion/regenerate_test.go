package chatcompletion

import (
	"context"
	"strings"
	"testing"

	"project/pkg/agentstore"
)

func seedMessage(t *testing.T, fixture *testFixture, role string, content string) agentstore.ChatMessageInterface {
	t.Helper()
	msg := agentstore.NewChatMessage()
	msg.SetChatID(fixture.chat.GetID())
	msg.SetOwnerID(fixture.ownerID)
	msg.SetRole(role)
	msg.SetContent(content)
	msg.SetStatus(agentstore.STATUS_ACTIVE)
	if err := fixture.store.ChatMessageCreate(context.Background(), msg); err != nil {
		t.Fatalf("create message: %v", err)
	}
	return msg
}

func TestRegenerateReplacesAssistantMessage(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"regenerated answer"}}
	service, fixture := newTestService(t, generator, nil)
	ctx := context.Background()

	seedMessage(t, fixture, "user", "original question")
	original := seedMessage(t, fixture, "assistant", "original answer")

	newMessage, err := service.Regenerate(ctx, RegenerateInput{
		OwnerID:   fixture.ownerID,
		MessageID: original.GetID(),
	})
	if err != nil {
		t.Fatalf("Regenerate: %v", err)
	}

	if newMessage.GetRole() != "assistant" || newMessage.GetContent() != "regenerated answer" {
		t.Errorf("unexpected regenerated message: %q %q", newMessage.GetRole(), newMessage.GetContent())
	}
	if newMessage.GetMetadata()["regenerated_from"] != original.GetID() {
		t.Errorf("missing regenerated_from metadata: %#v", newMessage.GetMetadata())
	}

	// The original message must be soft-deleted and exactly one new active
	// assistant message must exist; unrelated messages are untouched.
	reloaded, err := fixture.store.ChatMessageFindByID(ctx, original.GetID())
	if err != nil || reloaded == nil {
		t.Fatalf("reload original: %v", err)
	}
	if !reloaded.IsSoftDeleted() && !isSoftDeleted(reloaded.GetSoftDeletedAt()) {
		t.Errorf("original message should be soft-deleted")
	}

	messages := listMessages(t, fixture)
	activeCount := 0
	userCount := 0
	for _, m := range messages {
		if m.GetID() == newMessage.GetID() {
			activeCount++
		}
		if m.GetRole() == "user" && m.GetContent() == "original question" {
			userCount++
		}
	}
	if activeCount != 1 {
		t.Errorf("expected exactly one regenerated message row, got %d", activeCount)
	}
	if userCount != 1 {
		t.Errorf("unrelated user message must not be duplicated, got %d", userCount)
	}

	// The regeneration context must contain the history before the original
	// assistant message only.
	if len(generator.userLog) != 1 {
		t.Fatalf("expected one LLM call, got %d", len(generator.userLog))
	}
	if generator.userLog[0] != "user: original question" {
		t.Errorf("unexpected regeneration prompt: %q", generator.userLog[0])
	}
	if strings.Contains(generator.userLog[0], "original answer") {
		t.Errorf("regenerated assistant message must be excluded from context")
	}
}

func TestRegenerateValidationErrors(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"answer"}}
	service, fixture := newTestService(t, generator, nil)
	ctx := context.Background()

	if _, err := service.Regenerate(ctx, RegenerateInput{OwnerID: fixture.ownerID, MessageID: ""}); err == nil ||
		err.Error() != "message_id is required" {
		t.Fatalf("expected message_id is required, got %v", err)
	}
	if _, err := service.Regenerate(ctx, RegenerateInput{OwnerID: fixture.ownerID, MessageID: "missing"}); err == nil ||
		err.Error() != "message not found" {
		t.Fatalf("expected message not found, got %v", err)
	}

	userMsg := seedMessage(t, fixture, "user", "question")
	if _, err := service.Regenerate(ctx, RegenerateInput{OwnerID: fixture.ownerID, MessageID: userMsg.GetID()}); err == nil ||
		err.Error() != "only assistant messages can be regenerated" {
		t.Fatalf("expected role validation, got %v", err)
	}

	assistant := seedMessage(t, fixture, "assistant", "answer")
	if _, err := service.Regenerate(ctx, RegenerateInput{OwnerID: "someone-else", MessageID: assistant.GetID()}); err == nil ||
		err.Error() != "message not found" {
		t.Fatalf("expected ownership isolation, got %v", err)
	}
}

func TestRegenerateDoesNotDuplicateUnrelatedMessages(t *testing.T) {
	generator := &fakeGenerator{outputs: []string{"second attempt"}}
	service, fixture := newTestService(t, generator, nil)
	ctx := context.Background()

	seedMessage(t, fixture, "user", "first question")
	first := seedMessage(t, fixture, "assistant", "first answer")
	seedMessage(t, fixture, "user", "second question")
	second := seedMessage(t, fixture, "assistant", "second answer")

	if _, err := service.Regenerate(ctx, RegenerateInput{OwnerID: fixture.ownerID, MessageID: second.GetID()}); err != nil {
		t.Fatalf("Regenerate: %v", err)
	}

	// The history for regenerating the second answer includes everything
	// before it, including the first exchange.
	if len(generator.userLog) != 1 {
		t.Fatalf("expected one LLM call")
	}
	if !strings.Contains(generator.userLog[0], "user: first question") ||
		!strings.Contains(generator.userLog[0], "assistant: first answer") ||
		!strings.Contains(generator.userLog[0], "user: second question") {
		t.Errorf("history ordering wrong: %q", generator.userLog[0])
	}
	if strings.Contains(generator.userLog[0], "second answer") {
		t.Errorf("target message must be excluded")
	}

	firstReloaded, _ := fixture.store.ChatMessageFindByID(ctx, first.GetID())
	if firstReloaded == nil || isSoftDeleted(firstReloaded.GetSoftDeletedAt()) {
		t.Errorf("unrelated assistant message must not be soft-deleted")
	}
}
