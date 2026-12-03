package chatcompletion

import (
	"context"
	"strings"

	"project/pkg/agentstore"

	"github.com/dromara/carbon/v2"
)

// Regenerate re-runs the completion pipeline for the conversation context
// preceding an existing assistant message, soft-deletes the original
// message, and stores the replacement. It preserves the v1 regeneration
// semantics: only assistant messages owned by the caller can be
// regenerated, history is collected in created_at ascending order up to
// (but excluding) the target message, and the new message carries
// regenerated_from metadata.
func (s *Service) Regenerate(
	ctx context.Context,
	input RegenerateInput,
) (agentstore.ChatMessageInterface, error) {
	if s.app == nil || s.app.IsDisabledAgentStore() {
		return nil, publicError("agent store is required")
	}
	if strings.TrimSpace(input.OwnerID) == "" {
		return nil, publicError("user is required")
	}

	messageID := strings.TrimSpace(input.MessageID)
	if messageID == "" {
		return nil, publicError("message_id is required")
	}

	store := s.app.GetAgentStore()

	msg, err := store.ChatMessageFindByID(ctx, messageID)
	if err != nil {
		s.logError("failed to load chat message", err)
		return nil, publicError("failed to find message")
	}
	if msg == nil || msg.GetOwnerID() != input.OwnerID {
		return nil, publicError("message not found")
	}
	if strings.ToLower(strings.TrimSpace(msg.GetRole())) != "assistant" {
		return nil, publicError("only assistant messages can be regenerated")
	}

	chat, err := store.ChatFindByID(ctx, msg.GetChatID())
	if err != nil {
		s.logError("failed to load chat", err)
		return nil, publicError("failed to find chat")
	}
	if chat == nil || chat.GetOwnerID() != input.OwnerID {
		return nil, publicError("chat not found")
	}

	completionMessages, err := s.collectRegenerationHistory(ctx, msg, chat)
	if err != nil {
		return nil, err
	}

	result, err := s.complete(ctx, CompletionInput{
		OwnerID:  input.OwnerID,
		ChatID:   chat.GetID(),
		Agent:    map[string]any{"id": chat.GetAgentID()},
		Messages: completionMessages,
		Secrets:  input.Secrets,
	}, false)
	if err != nil {
		return nil, err
	}

	assistantContent := strings.TrimSpace(result.Content)
	if assistantContent == "" {
		return nil, publicError("empty assistant response")
	}

	// v1 ordering: the original is soft-deleted first so a creation failure
	// never leaves two active answers for the same prompt.
	if err := store.ChatMessageSoftDeleteByID(ctx, messageID); err != nil {
		s.logError("failed to soft-delete regenerated message", err)
		return nil, publicError("failed to regenerate message")
	}

	now := carbon.Now(carbon.UTC).ToDateTimeString()
	newMessage := agentstore.NewChatMessage()
	newMessage.SetChatID(chat.GetID())
	newMessage.SetOwnerID(input.OwnerID)
	newMessage.SetRole("assistant")
	newMessage.SetContent(assistantContent)
	newMessage.SetStatus(agentstore.STATUS_ACTIVE)
	newMessage.SetCreatedAt(now)
	newMessage.SetUpdatedAt(now)

	metadata := map[string]any{
		"regenerated_from": messageID,
	}
	// v1 stored only regenerated_from; merging the completion debug metadata
	// is additive and satisfies the debug-persistence contract without
	// removing any v1 field.
	for key, value := range result.Debug {
		metadata[key] = value
	}
	newMessage.SetMetadata(metadata)

	if err := store.ChatMessageCreate(ctx, newMessage); err != nil {
		s.logError("failed to create regenerated message", err)
		return nil, publicError("failed to regenerate message")
	}

	return newMessage, nil
}

// collectRegenerationHistory gathers active non-empty messages in
// created_at ascending order up to the target message, exactly as v1.
func (s *Service) collectRegenerationHistory(
	ctx context.Context,
	target agentstore.ChatMessageInterface,
	chat agentstore.ChatInterface,
) ([]Message, error) {
	messages, _, err := s.app.GetAgentStore().ChatMessageList(ctx, agentstore.ChatMessageQuery{
		ChatID:             chat.GetID(),
		OwnerID:            target.GetOwnerID(),
		IncludeSoftDeleted: false,
		Limit:              1000,
		OrderBy:            "created_at asc",
	})
	if err != nil {
		s.logError("failed to list chat messages", err)
		return nil, publicError("failed to find messages")
	}

	completionMessages := make([]Message, 0)
	for _, m := range messages {
		if m.GetID() == target.GetID() {
			break
		}
		if isSoftDeleted(m.GetSoftDeletedAt()) {
			continue
		}
		if strings.TrimSpace(m.GetRole()) == "" || strings.TrimSpace(m.GetContent()) == "" {
			continue
		}
		completionMessages = append(completionMessages, Message{
			Role:    strings.ToLower(m.GetRole()),
			Content: m.GetContent(),
		})
	}
	return completionMessages, nil
}
