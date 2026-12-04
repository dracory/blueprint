// Package openrouter_sync_models ports the v1 OpenRouter model catalog
// synchronization task. It fetches the public OpenRouter /models catalog and
// upserts the provider and models into the agentstore using deterministic
// SHA256-based IDs so repeated syncs update rows instead of duplicating them.
package openrouter_sync_models

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"project/internal/app"
	"project/internal/tasks/constants"
	"project/pkg/agentstore"
	"strconv"
	"strings"
	"time"

	"github.com/dracory/taskstore"
	"github.com/dromara/carbon/v2"
)

// defaultOpenRouterBaseURL is the public OpenRouter API base URL. The /models
// endpoint is public and does not require an API key.
const defaultOpenRouterBaseURL = "https://openrouter.ai/api/v1"

// defaultOpenRouterHTTPTimeout bounds the public catalog fetch. Without a
// client timeout a stuck upstream could keep a background task worker alive
// indefinitely.
const defaultOpenRouterHTTPTimeout = 30 * time.Second

// Example Usage:
//
// 1. Direct execution (sync models immediately):
//    go run . task OpenRouterSyncModelsTask
//
// 2. Enqueue for background processing:
//    go run . task OpenRouterSyncModelsTask --enqueue=yes
//
// Optional Parameters:
// - enqueue: Set to "yes" to enqueue task instead of executing immediately
//
// What this task does:
// - Creates/updates OpenRouter provider in database
// - Fetches all available models from OpenRouter public API (/models endpoint)
// - Stores model details including pricing, context, modalities, and metadata
// - Updates existing models with latest API information
//
// Note: The /models endpoint is public and does not require an API key

// NewOpenRouterSyncModelsTask creates a new task handler for syncing OpenRouter models.
//
// Parameters:
// - app: The application interface providing access to configuration, agent store, and task store
//
// Returns:
// - *openRouterSyncModelsTask: A new task handler instance
func NewOpenRouterSyncModelsTask(app app.AppInterface) *openRouterSyncModelsTask {
	return &openRouterSyncModelsTask{
		app:        app,
		baseURL:    defaultOpenRouterBaseURL,
		httpClient: &http.Client{Timeout: defaultOpenRouterHTTPTimeout},
	}
}

// openRouterSyncModelsTask handles synchronization of OpenRouter models with the local database.
// It fetches the latest models from OpenRouter API and ensures the provider and models
// are properly stored in the agentstore.
type openRouterSyncModelsTask struct {
	taskstore.TaskHandlerBase
	app        app.AppInterface
	baseURL    string
	httpClient *http.Client
}

// Ensure the task implements the required interface
var _ taskstore.TaskHandlerInterface = (*openRouterSyncModelsTask)(nil)

// SetBaseURL overrides the OpenRouter API base URL. It exists so tests can
// point the task at an httptest server instead of the live API.
//
// Parameters:
// - baseURL: the base URL of the OpenRouter API (e.g. https://openrouter.ai/api/v1)
//
// Returns:
// - *openRouterSyncModelsTask: the same handler for chaining
func (handler *openRouterSyncModelsTask) SetBaseURL(baseURL string) *openRouterSyncModelsTask {
	handler.baseURL = baseURL
	return handler
}

// SetHTTPClient overrides the HTTP client used to fetch the model catalog.
//
// Parameters:
// - client: the HTTP client to use
//
// Returns:
// - *openRouterSyncModelsTask: the same handler for chaining
func (handler *openRouterSyncModelsTask) SetHTTPClient(client *http.Client) *openRouterSyncModelsTask {
	handler.httpClient = client
	return handler
}

// Alias returns the unique identifier for this task.
//
// Returns:
// - string: The task alias "OpenRouterSyncModelsTask"
func (handler *openRouterSyncModelsTask) Alias() string {
	return constants.OpenRouterSyncModelsTaskAlias
}

// Title returns a human-readable title for this task.
//
// Returns:
// - string: The task title "OpenRouter: Sync Models"
func (handler *openRouterSyncModelsTask) Title() string {
	return "OpenRouter: Sync Models"
}

// Description returns a detailed description of what this task does.
//
// Returns:
// - string: The task description explaining it downloads and populates OpenRouter models
func (handler *openRouterSyncModelsTask) Description() string {
	return "Downloads and populates OpenRouter models"
}

// Enqueue adds this task to the task queue for asynchronous execution.
//
// Returns:
// - taskstore.TaskQueueInterface: The queued task interface
// - error: Any error that occurred during enqueuing
func (handler *openRouterSyncModelsTask) Enqueue() (task taskstore.TaskQueueInterface, err error) {
	if handler.app == nil {
		return nil, errors.New("app is nil")
	}
	if handler.app.IsDisabledTaskStore() {
		return nil, errors.New("task store is nil")
	}
	return handler.app.GetTaskStore().TaskDefinitionEnqueueByAlias(
		context.Background(),
		taskstore.DefaultQueueName,
		handler.Alias(),
		map[string]any{},
	)
}

// Handle executes the OpenRouter models synchronization.
// It performs the following steps:
// 1. Validates configuration
// 2. Ensures OpenRouter provider exists in the database
// 3. Fetches models from OpenRouter public API (/models endpoint)
// 4. Upserts each model into the local database
//
// Returns:
// - bool: True if the task completed successfully, false otherwise
func (handler *openRouterSyncModelsTask) Handle() bool {
	if !handler.HasQueuedTask() && handler.GetParam("enqueue") == "yes" {
		_, err := handler.Enqueue()
		if err != nil {
			handler.LogError("Error enqueuing task: " + err.Error())
		} else {
			handler.LogSuccess("Task enqueued.")
		}
		return true
	}

	ctx := context.Background()

	if handler.app == nil {
		handler.LogError("app is nil")
		return false
	}
	if handler.app.IsDisabledAgentStore() {
		handler.LogError("agent store is nil")
		return false
	}

	providerID := openRouterProviderID()
	p := agentstore.NewProvider()
	p.SetID(providerID)
	p.SetName("OpenRouter")
	p.SetDescription("OpenRouter")
	p.SetAPIUrl(handler.baseURL)
	p.SetAPIKey("") // No API key needed for /models endpoint
	p.SetStatus(agentstore.PROVIDER_STATUS_ACTIVE)
	if err := handler.app.GetAgentStore().ProviderUpsert(ctx, p); err != nil {
		handler.LogError("Failed to upsert provider: " + err.Error())
		return false
	}

	models, err := openRouterFetchModels(ctx, handler.httpClient, handler.baseURL)
	if err != nil {
		handler.LogError("Failed to fetch models: " + err.Error())
		return false
	}

	upserted := 0
	for _, m := range models {
		modelKey := strings.TrimSpace(m.ID)
		if modelKey == "" {
			continue
		}
		name := strings.TrimSpace(m.Name)
		if name == "" {
			name = modelKey
		}

		// Enhanced description with additional API information
		description := strings.TrimSpace(m.Description)
		if description == "" {
			description = name
		}

		// Add additional metadata to description if available
		if m.CanonicalSlug != "" && m.CanonicalSlug != modelKey {
			description += fmt.Sprintf(" (Slug: %s)", m.CanonicalSlug)
		}
		if m.HuggingFaceID != "" {
			description += fmt.Sprintf(" | HuggingFace: %s", m.HuggingFaceID)
		}
		if m.Architecture.Modality != "" {
			description += fmt.Sprintf(" | Modality: %s", m.Architecture.Modality)
		}
		if m.TopProvider.IsModerated {
			description += " | Moderated"
		}

		model := agentstore.NewModel()
		model.SetID(openRouterModelID(providerID, modelKey))
		model.SetProviderID(providerID)
		model.SetProviderModelKey(modelKey)
		model.SetName(name)
		model.SetDescription(description)
		model.SetStatus(agentstore.STATUS_ACTIVE)
		model.SetSource(agentstore.SOURCE_OPENROUTER_API)

		// Set modalities from API response
		model.SetInputModalities(m.Architecture.InputModalities)
		model.SetOutputModalities(m.Architecture.OutputModalities)

		// Store the original API response data in provider metadata
		providerMetadata := map[string]interface{}{
			"openrouter_api_data": m,
		}
		model.SetProviderMetadata(providerMetadata)

		// Use the API's created timestamp if available, otherwise use current time
		if m.Created > 0 {
			createdAt := carbon.CreateFromTimestamp(m.Created).ToDateTimeString()
			model.SetCreatedAt(createdAt)
		}

		// Use TopProvider's context length if available, otherwise fall back to model's context length
		contextLength := m.ContextLength
		if m.TopProvider.ContextLength > 0 && m.TopProvider.ContextLength != contextLength {
			contextLength = m.TopProvider.ContextLength
		}
		model.SetContext(contextLength)

		model.SetInputPrice(float64(m.Pricing.Prompt))
		model.SetOutputPrice(float64(m.Pricing.Completion))

		if err := handler.app.GetAgentStore().ModelUpsert(ctx, model); err != nil {
			handler.LogError("Failed to upsert model: " + modelKey + " - " + err.Error())
			continue
		}
		upserted++
	}

	handler.LogSuccess(fmt.Sprintf("Synced %d models.", upserted))
	return true
}

// openRouterModelPricing represents the pricing information for an OpenRouter model.
// It handles both prompt and completion pricing with flexible JSON unmarshaling.
type openRouterModelPricing struct {
	Prompt            jsonFloat64 `json:"prompt"`             // Cost per million input tokens
	Completion        jsonFloat64 `json:"completion"`         // Cost per million output tokens
	Request           jsonFloat64 `json:"request"`            // Cost per request
	Image             jsonFloat64 `json:"image"`              // Cost per image
	WebSearch         jsonFloat64 `json:"web_search"`         // Cost for web search
	InternalReasoning jsonFloat64 `json:"internal_reasoning"` // Cost for internal reasoning
}

// openRouterArchitecture represents the architecture information for a model.
type openRouterArchitecture struct {
	Modality         string   `json:"modality"`          // Type of model (e.g., "text->text")
	InputModalities  []string `json:"input_modalities"`  // Supported input types
	OutputModalities []string `json:"output_modalities"` // Supported output types
	Tokenizer        string   `json:"tokenizer"`         // Tokenizer used
	InstructType     *string  `json:"instruct_type"`     // Type of instruction tuning
}

// openRouterTopProvider represents the top provider configuration for a model.
type openRouterTopProvider struct {
	ContextLength       int64  `json:"context_length"`        // Maximum context length
	MaxCompletionTokens *int64 `json:"max_completion_tokens"` // Maximum completion tokens
	IsModerated         bool   `json:"is_moderated"`          // Whether model is moderated
}

// jsonFloat64 is a custom type for handling pricing values that may be strings or numbers.
// OpenRouter API sometimes returns pricing as strings (e.g., "0.15") or numbers.
type jsonFloat64 float64

// UnmarshalJSON implements custom JSON unmarshaling for jsonFloat64.
// It handles the following cases:
// - Empty string or null: sets value to 0
// - String with quotes: removes quotes and parses as float
// - Number: parses directly as float
//
// Parameters:
// - data: Raw JSON data to unmarshal
//
// Returns:
// - error: Any error that occurred during parsing
func (f *jsonFloat64) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	if strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") {
		s = strings.TrimSuffix(strings.TrimPrefix(s, "\""), "\"")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	*f = jsonFloat64(v)
	return nil
}

// openRouterModel represents a single model from the OpenRouter API.
// It contains the essential information needed to store the model in the local database.
type openRouterModel struct {
	ID              string                 `json:"id"`                   // Unique model identifier (e.g., "openai/gpt-4o-mini")
	CanonicalSlug   string                 `json:"canonical_slug"`       // Canonical slug for the model
	HuggingFaceID   string                 `json:"hugging_face_id"`      // Hugging Face model identifier
	Name            string                 `json:"name"`                 // Human-readable model name
	Description     string                 `json:"description"`          // Model description
	Created         int64                  `json:"created"`              // Creation timestamp
	ContextLength   int64                  `json:"context_length"`       // Maximum context window in tokens
	Architecture    openRouterArchitecture `json:"architecture"`         // Model architecture information
	Pricing         openRouterModelPricing `json:"pricing"`              // Pricing information
	TopProvider     openRouterTopProvider  `json:"top_provider"`         // Top provider configuration
	SupportedParams []string               `json:"supported_parameters"` // List of supported parameters
	DefaultParams   map[string]interface{} `json:"default_parameters"`   // Default parameter values
}

// openRouterModelListResponse represents the response structure from OpenRouter's /models endpoint.
// The API returns models in a "data" array following common API patterns.
type openRouterModelListResponse struct {
	Data []openRouterModel `json:"data"` // Array of available models
}

// openRouterFetchModels fetches the list of available models from the OpenRouter API.
// It makes a GET request to the public /models endpoint without requiring authentication.
//
// Parameters:
// - ctx: Context for the HTTP request
// - client: HTTP client to use for the request
// - baseURL: Base URL of the OpenRouter API
//
// Returns:
// - []openRouterModel: Slice of available models
// - error: Any error that occurred during the request or parsing
func openRouterFetchModels(ctx context.Context, client *http.Client, baseURL string) ([]openRouterModel, error) {
	if client == nil {
		return nil, errors.New("http client is nil")
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, errors.New("base url is empty")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/models", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("openrouter models request failed: status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024))
	if err != nil {
		return nil, err
	}

	var parsed openRouterModelListResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	return parsed.Data, nil
}

// openRouterProviderID generates a deterministic SHA256 hash for the OpenRouter provider.
// This ensures the provider has a consistent ID across different runs and environments.
//
// Returns:
// - string: SHA256 hash of "provider:openrouter"
func openRouterProviderID() string {
	h := sha256.Sum256([]byte("provider:openrouter"))
	return fmt.Sprintf("%x", h)
}

// openRouterModelID generates a deterministic SHA256 hash for a specific OpenRouter model.
// The hash is based on the provider ID and the model's provider-specific key, ensuring
// each model has a unique but consistent identifier.
//
// Parameters:
// - providerID: The SHA256 hash of the provider
// - providerModelKey: The model's identifier from the OpenRouter API (e.g., "openai/gpt-4o-mini")
//
// Returns:
// - string: SHA256 hash of "providerID:providerModelKey"
func openRouterModelID(providerID string, providerModelKey string) string {
	providerID = strings.TrimSpace(providerID)
	providerModelKey = strings.TrimSpace(providerModelKey)
	b := []byte(providerID + ":" + providerModelKey)
	h := sha256.Sum256(b)
	return fmt.Sprintf("%x", h)
}
