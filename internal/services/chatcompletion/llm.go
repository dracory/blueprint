package chatcompletion

import (
	"errors"

	"project/internal/app"

	"github.com/dracory/llm"
)

// DracoryLLMFactory is the production LLMFactory. It preserves the v1
// provider configuration behavior: every provider is reached through the
// custom OpenAI-compatible client using the provider's API URL and key,
// and in the testing environment the mock provider is used so tests and
// local development never perform real provider calls by accident.
type DracoryLLMFactory struct {
	app app.AppInterface
}

// NewDracoryLLMFactory constructs the default factory.
func NewDracoryLLMFactory(application app.AppInterface) *DracoryLLMFactory {
	return &DracoryLLMFactory{app: application}
}

// NewTextGenerator builds the text generator. The API key is only passed
// into the provider client options and is never logged here.
func (f *DracoryLLMFactory) NewTextGenerator(cfg LLMConfig) (TextGenerator, error) {
	provider := llm.ProviderCustom
	options := llm.LlmOptions{
		ApiKey: cfg.APIKey,
		Model:  cfg.ModelKey,
		ProviderOptions: map[string]any{
			"url": cfg.APIURL,
		},
	}
	if f.app != nil && f.app.GetConfig() != nil && f.app.GetConfig().IsEnvTesting() {
		provider = llm.ProviderMock
		options.MockResponse = "mock response"
	}

	model, err := llm.JSONModel(provider, options)
	if err != nil || model == nil {
		return nil, errors.New("failed to initialize llm engine")
	}
	return model, nil
}
