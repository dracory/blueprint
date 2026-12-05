package chatcompletion

import (
	"context"
	"strings"

	"project/pkg/agentstore"
)

// completionContext is the fully resolved and validated context needed to
// run one completion: every entity reference plus the assembled prompts
// and the text generator.
type completionContext struct {
	persona      agentstore.PersonaInterface
	prompt       agentstore.PromptInterface
	model        agentstore.ModelInterface
	provider     agentstore.ProviderInterface
	generator    TextGenerator
	modelKey     string
	userPrompt   string
	systemPrompt string
}

// prepareContext loads and validates persona, prompt, model, and provider
// in the v1 order and with v1-equivalent public errors, assembles the
// prompts, and constructs the LLM text generator. Store lookup failures
// are indistinguishable from missing rows in the public errors, matching
// v1; the underlying errors are logged by the caller side effect-free.
func (s *Service) prepareContext(
	ctx context.Context,
	input *CompletionInput,
) (*completionContext, error) {
	store := s.app.GetAgentStore()

	personaID := extractAgentID(input.Agent)
	if personaID == "" {
		return nil, publicError("agent id is required")
	}

	persona, err := store.PersonaFindByID(ctx, personaID)
	if err != nil {
		s.logError("failed to load agent", err)
	}
	if err != nil || persona == nil || isSoftDeleted(persona.GetSoftDeletedAt()) ||
		!agentstore.OwnedGlobalVisible(persona.GetOwnerID(), persona.IsGlobal(), input.OwnerID) {
		return nil, publicError("agent not found")
	}

	prompt, err := store.PromptFindByID(ctx, persona.GetPromptID())
	if err != nil {
		s.logError("failed to load prompt", err)
	}
	if err != nil || prompt == nil || isSoftDeleted(prompt.GetSoftDeletedAt().Format("2006-01-02 15:04:05")) ||
		!agentstore.OwnedGlobalVisible(prompt.GetOwnerID(), prompt.IsGlobal(), input.OwnerID) {
		return nil, publicError("prompt not found")
	}

	modelID := strings.TrimSpace(input.ModelID)
	if modelID == "" {
		modelID = strings.TrimSpace(persona.GetModelID())
	}
	if modelID == "" {
		return nil, publicError("agent model is required")
	}

	agentModel, err := store.ModelFindByID(ctx, modelID)
	if err != nil {
		s.logError("failed to load model", err)
	}
	if err != nil || agentModel == nil || isSoftDeleted(agentModel.GetSoftDeletedAt()) {
		return nil, publicError("model not found")
	}

	providerID := strings.TrimSpace(agentModel.GetProviderID())
	if providerID == "" {
		return nil, publicError("model provider is required")
	}

	provider, err := store.ProviderFindByID(ctx, providerID)
	if err != nil {
		s.logError("failed to load provider", err)
	}
	if err != nil || provider == nil || isSoftDeleted(provider.GetSoftDeletedAt()) {
		return nil, publicError("provider not found")
	}

	modelKey := strings.TrimSpace(agentModel.GetProviderModelKey())
	if modelKey == "" && s.app.GetConfig() != nil {
		modelKey = strings.TrimSpace(s.app.GetConfig().GetOpenRouterApiDefaultModel())
	}
	if modelKey == "" {
		return nil, publicError("model provider key is required")
	}

	systemPrompt := buildSystemPrompt(prompt.GetContent(), len(persona.GetMcpServerIDs()) > 0)

	generator, err := s.llmFactory.NewTextGenerator(LLMConfig{
		APIKey:   strings.TrimSpace(provider.GetAPIKey()),
		APIURL:   strings.TrimSpace(provider.GetAPIUrl()),
		ModelKey: modelKey,
	})
	if err != nil || generator == nil {
		if err != nil {
			s.logError("failed to initialize llm engine", err)
		}
		return nil, publicError("failed to initialize llm engine")
	}

	userPrompt := buildChatPrompt(input.Messages)
	if strings.TrimSpace(userPrompt) == "" {
		return nil, publicError("messages are required")
	}

	return &completionContext{
		persona:      persona,
		prompt:       prompt,
		model:        agentModel,
		provider:     provider,
		generator:    generator,
		modelKey:     modelKey,
		userPrompt:   userPrompt,
		systemPrompt: systemPrompt,
	}, nil
}
