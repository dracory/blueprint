package chatcompletion

import (
	"fmt"
	"strings"

	"project/pkg/agentstore"
)

// wordTokenCounter is v1's simple token approximation: one token per
// whitespace-separated word plus one per punctuation character. It is
// inaccurate for real models but preserves the v1 validation contract;
// replace it through WithTokenCounter when a real tokenizer is needed.
type wordTokenCounter struct{}

// CountTokens counts words plus punctuation characters.
func (wordTokenCounter) CountTokens(text string) int {
	if text == "" {
		return 0
	}

	tokenCount := len(strings.Fields(text))
	for _, char := range text {
		if strings.ContainsRune(".,!?;:", char) {
			tokenCount++
		}
	}
	return tokenCount
}

// validateContextLength reproduces the v1 context window validation using
// the replaceable token counter. The context window comes from the model
// row; a zero window is a configuration error, matching v1.
func validateContextLength(
	counter TokenCounter,
	systemPrompt string,
	userPrompt string,
	modelKey string,
	agentModel agentstore.ModelInterface,
) error {
	contextWindow := int(agentModel.GetContext())
	if contextWindow == 0 {
		return fmt.Errorf("model %s missing context window - please update model configuration in database", modelKey)
	}

	systemTokens := counter.CountTokens(systemPrompt)
	userTokens := counter.CountTokens(userPrompt)
	totalInputTokens := systemTokens + userTokens

	if totalInputTokens > contextWindow {
		return fmt.Errorf("context length exceeded: %d tokens (system: %d, user: %d) exceed model %s context window of %d tokens",
			totalInputTokens, systemTokens, userTokens, modelKey, contextWindow)
	}

	totalTokens := totalInputTokens + maxOutputTokens
	if totalTokens > contextWindow {
		return fmt.Errorf("context length would be exceeded: %d tokens (input: %d, requested output: %d) exceed model %s context window of %d tokens",
			totalTokens, totalInputTokens, maxOutputTokens, modelKey, contextWindow)
	}

	return nil
}
