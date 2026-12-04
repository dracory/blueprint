package openrouter_sync_models

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"project/internal/testutils"
	"project/pkg/agentstore"

	"github.com/dracory/taskstore"
)

// twoModelFixture is a fake OpenRouter /models payload exercising string and
// numeric pricing, empty names/slugs, and moderated top-provider flags.
const twoModelFixture = `{"data":[
	{
		"id":"openai/gpt-4o-mini",
		"name":"GPT-4o mini",
		"description":"desc",
		"context_length":128000,
		"created":1752094966,
		"canonical_slug":"gpt-4o-mini",
		"hugging_face_id":"openai/gpt-4o-mini",
		"architecture":{
			"modality":"text->text",
			"input_modalities":["text"],
			"output_modalities":["text"],
			"tokenizer":"tiktoken",
			"instruct_type":null
		},
		"top_provider":{
			"context_length":128000,
			"max_completion_tokens":16384,
			"is_moderated":true
		},
		"pricing":{"prompt":"0.00000015","completion":"0.00000060","request":"0","image":"0","web_search":"0","internal_reasoning":"0"},
		"supported_parameters":["temperature","top_p","max_tokens"],
		"default_parameters":{}
	},
	{
		"id":"anthropic/claude-3.5-sonnet",
		"name":"",
		"description":"",
		"context_length":200000,
		"created":1752094967,
		"canonical_slug":"",
		"hugging_face_id":"",
		"architecture":{
			"modality":"text+image->text",
			"input_modalities":["text","image"],
			"output_modalities":["text"],
			"tokenizer":"claude",
			"instruct_type":null
		},
		"top_provider":{
			"context_length":180000,
			"max_completion_tokens":8192,
			"is_moderated":false
		},
		"pricing":{"prompt":0.000003,"completion":0.000015,"request":0,"image":0,"web_search":0,"internal_reasoning":0},
		"supported_parameters":["temperature","top_p","max_tokens"],
		"default_parameters":{}
	}
]}`

func newFakeOpenRouterServer(t *testing.T, payload string, status int) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path != "/models" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if status != http.StatusOK {
			w.WriteHeader(status)
		}
		_, _ = w.Write([]byte(payload))
	}))
	t.Cleanup(ts.Close)
	return ts
}

func findModelByKey(t *testing.T, models []agentstore.ModelInterface, key string) agentstore.ModelInterface {
	t.Helper()
	for _, m := range models {
		if m.GetProviderModelKey() == key {
			return m
		}
	}
	t.Fatalf("model with key %q not found", key)
	return nil
}

func TestOpenRouterSyncModelsTask_Handle_SyncsProviderAndModels(t *testing.T) {
	ts := newFakeOpenRouterServer(t, twoModelFixture, http.StatusOK)

	app := testutils.Setup(testutils.WithAgentStore(true))
	if app.IsDisabledAgentStore() {
		t.Fatalf("expected agent store to be initialized")
	}

	handler := NewOpenRouterSyncModelsTask(app).SetBaseURL(ts.URL)
	if ok := handler.Handle(); !ok {
		t.Fatalf("Handle() expected true")
	}

	providers, err := app.GetAgentStore().ProviderList(context.Background())
	if err != nil {
		t.Fatalf("ProviderList() error: %v", err)
	}
	if len(providers) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(providers))
	}
	if providers[0].GetAPIKey() != "" {
		t.Fatalf("expected provider api key to be empty for public endpoint")
	}
	if providers[0].GetID() != openRouterProviderID() {
		t.Fatalf("expected deterministic provider id, got %q", providers[0].GetID())
	}
	if providers[0].GetStatus() != agentstore.PROVIDER_STATUS_ACTIVE {
		t.Fatalf("expected provider status %q, got %q", agentstore.PROVIDER_STATUS_ACTIVE, providers[0].GetStatus())
	}

	models, err := app.GetAgentStore().ModelList(context.Background())
	if err != nil {
		t.Fatalf("ModelList() error: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}

	for _, model := range models {
		if model.GetSource() != agentstore.SOURCE_OPENROUTER_API {
			t.Fatalf("expected model source to be %s, got %s", agentstore.SOURCE_OPENROUTER_API, model.GetSource())
		}
		if model.GetProviderID() == "" {
			t.Fatalf("expected provider id to be set")
		}
		if model.GetStatus() != agentstore.STATUS_ACTIVE {
			t.Fatalf("expected status %q, got %q", agentstore.STATUS_ACTIVE, model.GetStatus())
		}
		if model.GetName() == "" {
			t.Fatalf("expected name to be set")
		}
		if model.GetID() != openRouterModelID(openRouterProviderID(), model.GetProviderModelKey()) {
			t.Fatalf("expected deterministic model id for key %q", model.GetProviderModelKey())
		}
	}

	mini := findModelByKey(t, models, "openai/gpt-4o-mini")
	if mini.GetInputPrice() != 0.00000015 {
		t.Fatalf("expected string pricing to parse to 0.00000015, got %v", mini.GetInputPrice())
	}
	if mini.GetOutputPrice() != 0.00000060 {
		t.Fatalf("expected output price 0.00000060, got %v", mini.GetOutputPrice())
	}
	if mini.GetContext() != 128000 {
		t.Fatalf("expected context 128000, got %d", mini.GetContext())
	}
	if !strings.Contains(mini.GetDescription(), "HuggingFace: openai/gpt-4o-mini") {
		t.Fatalf("expected hugging face id in description, got %q", mini.GetDescription())
	}
	if !strings.Contains(mini.GetDescription(), "Moderated") {
		t.Fatalf("expected moderated flag in description, got %q", mini.GetDescription())
	}
	if mini.GetCreatedAt() == "" {
		t.Fatalf("expected created timestamp to be applied")
	}
	metadata := mini.GetProviderMetadata()
	if metadata == nil {
		t.Fatalf("expected provider metadata to be set")
	}
	if _, ok := metadata["openrouter_api_data"]; !ok {
		t.Fatalf("expected raw openrouter api data in metadata, got %#v", metadata)
	}

	sonnet := findModelByKey(t, models, "anthropic/claude-3.5-sonnet")
	if sonnet.GetName() != "anthropic/claude-3.5-sonnet" {
		t.Fatalf("expected empty name to fall back to model key, got %q", sonnet.GetName())
	}
	if sonnet.GetInputPrice() != 0.000003 {
		t.Fatalf("expected numeric pricing to parse to 0.000003, got %v", sonnet.GetInputPrice())
	}
	// Top provider context length (180000) must win over the model context length (200000)
	if sonnet.GetContext() != 180000 {
		t.Fatalf("expected top provider context 180000 to win, got %d", sonnet.GetContext())
	}
	if len(sonnet.GetInputModalities()) != 2 {
		t.Fatalf("expected 2 input modalities, got %v", sonnet.GetInputModalities())
	}
	if len(sonnet.GetOutputModalities()) != 1 || sonnet.GetOutputModalities()[0] != "text" {
		t.Fatalf("unexpected output modalities: %v", sonnet.GetOutputModalities())
	}

	details := ""
	if handler.HasQueuedTask() {
		details = handler.QueuedTask().GetDetails()
	}
	if details != "" && !strings.Contains(details, "Synced") {
		// When not run as a queued task, details may be empty. If present, it should include the summary.
		t.Fatalf("expected details to contain sync summary, got %q", details)
	}
}

func TestOpenRouterSyncModelsTask_HandleTwice_DoesNotDuplicate(t *testing.T) {
	ts := newFakeOpenRouterServer(t, twoModelFixture, http.StatusOK)

	app := testutils.Setup(testutils.WithAgentStore(true))
	handler := NewOpenRouterSyncModelsTask(app).SetBaseURL(ts.URL)

	if ok := handler.Handle(); !ok {
		t.Fatalf("first Handle() expected true")
	}
	if ok := handler.Handle(); !ok {
		t.Fatalf("second Handle() expected true")
	}

	providers, err := app.GetAgentStore().ProviderList(context.Background())
	if err != nil {
		t.Fatalf("ProviderList() error: %v", err)
	}
	if len(providers) != 1 {
		t.Fatalf("expected exactly 1 provider after two syncs, got %d", len(providers))
	}

	models, err := app.GetAgentStore().ModelList(context.Background())
	if err != nil {
		t.Fatalf("ModelList() error: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected exactly 2 models after two syncs, got %d", len(models))
	}
}

func TestOpenRouterFetchModels_ErrorsOnUnauthorized(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("no"))
	}))
	defer ts.Close()

	_, err := openRouterFetchModels(context.Background(), http.DefaultClient, ts.URL)
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "status=401") {
		t.Fatalf("expected status in error, got %v", err)
	}
}

func TestOpenRouterFetchModels_ErrorsOnMalformedJSON(t *testing.T) {
	ts := newFakeOpenRouterServer(t, `{"data":[{broken`, http.StatusOK)

	_, err := openRouterFetchModels(context.Background(), http.DefaultClient, ts.URL)
	if err == nil {
		t.Fatalf("expected error for malformed JSON")
	}
}

func TestOpenRouterFetchModels_ErrorsOnNilClientAndEmptyBaseURL(t *testing.T) {
	if _, err := openRouterFetchModels(context.Background(), nil, "http://example.com"); err == nil {
		t.Fatalf("expected error for nil client")
	}
	if _, err := openRouterFetchModels(context.Background(), http.DefaultClient, "  "); err == nil {
		t.Fatalf("expected error for empty base url")
	}
}

func TestOpenRouterSyncModelsTask_Handle_ReturnsFalseOnHTTPFailure(t *testing.T) {
	ts := newFakeOpenRouterServer(t, "no", http.StatusInternalServerError)

	app := testutils.Setup(testutils.WithAgentStore(true))
	handler := NewOpenRouterSyncModelsTask(app).SetBaseURL(ts.URL)
	if ok := handler.Handle(); ok {
		t.Fatalf("Handle() expected false on HTTP failure")
	}
}

func TestOpenRouterSyncModelsTask_Handle_ReturnsFalseOnMalformedJSON(t *testing.T) {
	ts := newFakeOpenRouterServer(t, `not-json`, http.StatusOK)

	app := testutils.Setup(testutils.WithAgentStore(true))
	handler := NewOpenRouterSyncModelsTask(app).SetBaseURL(ts.URL)
	if ok := handler.Handle(); ok {
		t.Fatalf("Handle() expected false on malformed JSON")
	}
}

func TestOpenRouterSyncModelsTask_Handle_SkipsEmptyModelIDs(t *testing.T) {
	payload := `{"data":[
		{"id":"","name":"empty id model","pricing":{"prompt":"0"}},
		{"id":"   ","name":"whitespace id model","pricing":{"prompt":"0"}},
		{"id":"openai/gpt-4o-mini","name":"GPT-4o mini","pricing":{"prompt":"0.00000015","completion":"0"}}
	]}`
	ts := newFakeOpenRouterServer(t, payload, http.StatusOK)

	app := testutils.Setup(testutils.WithAgentStore(true))
	handler := NewOpenRouterSyncModelsTask(app).SetBaseURL(ts.URL)
	if ok := handler.Handle(); !ok {
		t.Fatalf("Handle() expected true")
	}

	models, err := app.GetAgentStore().ModelList(context.Background())
	if err != nil {
		t.Fatalf("ModelList() error: %v", err)
	}
	if len(models) != 1 {
		t.Fatalf("expected exactly 1 model (empty IDs skipped), got %d", len(models))
	}
	if models[0].GetProviderModelKey() != "openai/gpt-4o-mini" {
		t.Fatalf("unexpected model key %q", models[0].GetProviderModelKey())
	}
}

func TestOpenRouterSyncModelsTask_Enqueue_ErrorsWhenTaskStoreMissing(t *testing.T) {
	app := testutils.Setup(testutils.WithAgentStore(true))

	h := NewOpenRouterSyncModelsTask(app)
	if _, err := h.Enqueue(); err == nil {
		t.Fatalf("expected error")
	}
}

func TestOpenRouterSyncModelsTask_Enqueue_SucceedsWithTaskStore(t *testing.T) {
	app := testutils.Setup(testutils.WithAgentStore(true), testutils.WithTaskStore(true))
	if err := app.GetTaskStore().TaskHandlerAdd(context.Background(), NewOpenRouterSyncModelsTask(app), true); err != nil {
		t.Fatalf("TaskHandlerAdd() error: %v", err)
	}

	h := NewOpenRouterSyncModelsTask(app)
	task, err := h.Enqueue()
	if err != nil {
		t.Fatalf("Enqueue() unexpected error: %v", err)
	}
	if task == nil {
		t.Fatalf("expected queued task, got nil")
	}
}

func TestOpenRouterSyncModelsTask_EnqueueParam_EnqueuesInsteadOfExecuting(t *testing.T) {
	app := testutils.Setup(testutils.WithAgentStore(true), testutils.WithTaskStore(true))
	if err := app.GetTaskStore().TaskHandlerAdd(context.Background(), NewOpenRouterSyncModelsTask(app), true); err != nil {
		t.Fatalf("TaskHandlerAdd() error: %v", err)
	}

	h := NewOpenRouterSyncModelsTask(app)
	h.SetOptions(map[string]string{"enqueue": "yes"})
	if ok := h.Handle(); !ok {
		t.Fatalf("Handle() expected true when enqueueing")
	}

	// The task must have been enqueued, not executed: no provider rows created.
	providers, err := app.GetAgentStore().ProviderList(context.Background())
	if err != nil {
		t.Fatalf("ProviderList() error: %v", err)
	}
	if len(providers) != 0 {
		t.Fatalf("expected no providers (task enqueued, not executed), got %d", len(providers))
	}
}

func TestOpenRouterSyncModelsTask_Handle_ReturnsFalseWithoutAgentStore(t *testing.T) {
	app := testutils.Setup()
	h := NewOpenRouterSyncModelsTask(app)
	if ok := h.Handle(); ok {
		t.Fatalf("Handle() expected false without agent store")
	}
}

func TestOpenRouterSyncModelsTask_PreservesSoftDeletedModels(t *testing.T) {
	payload := `{"data":[
		{
			"id":"openai/gpt-4o-mini",
			"name":"GPT-4o mini",
			"description":"desc",
			"context_length":128000,
			"created":1752094966,
			"architecture":{"modality":"text->text","input_modalities":["text"],"output_modalities":["text"]},
			"top_provider":{"context_length":128000,"is_moderated":true},
			"pricing":{"prompt":"0.00000015","completion":"0.00000060"}
		}
	]}`
	ts := newFakeOpenRouterServer(t, payload, http.StatusOK)

	app := testutils.Setup(testutils.WithAgentStore(true))

	// First, create and soft-delete a model
	providerID := openRouterProviderID()
	model := agentstore.NewModel()
	model.SetID(openRouterModelID(providerID, "openai/gpt-4o-mini"))
	model.SetProviderID(providerID)
	model.SetProviderModelKey("openai/gpt-4o-mini")
	model.SetName("GPT-4o mini")
	model.SetStatus(agentstore.STATUS_ACTIVE)

	ctx := context.Background()
	if err := app.GetAgentStore().ModelUpsert(ctx, model); err != nil {
		t.Fatalf("Failed to create model: %v", err)
	}

	// Soft delete the model
	if err := app.GetAgentStore().ModelSoftDeleteByID(ctx, model.GetID()); err != nil {
		t.Fatalf("Failed to soft delete model: %v", err)
	}

	// Now run the sync
	handler := NewOpenRouterSyncModelsTask(app).SetBaseURL(ts.URL)
	if ok := handler.Handle(); !ok {
		t.Fatalf("Handle() expected true")
	}

	// Check that the model remains soft-deleted
	storedModel, err := app.GetAgentStore().ModelFindByID(ctx, model.GetID())
	if err != nil {
		t.Fatalf("Failed to find model: %v", err)
	}
	if storedModel == nil {
		t.Fatalf("expected model to still exist")
	}
	if storedModel.GetSoftDeletedAt() == "" || storedModel.GetSoftDeletedAtCarbon().IsZero() {
		t.Fatalf("expected model to remain soft-deleted, but soft_deleted_at is empty")
	}

	// Check that no active models exist (the soft-deleted one should be skipped)
	models, err := app.GetAgentStore().ModelList(ctx)
	if err != nil {
		t.Fatalf("ModelList() error: %v", err)
	}
	if len(models) != 0 {
		t.Fatalf("expected 0 active models after sync (soft-deleted should be preserved), got %d", len(models))
	}
}

func TestOpenRouterSyncModelsTask_Metadata(t *testing.T) {
	app := testutils.Setup()
	h := NewOpenRouterSyncModelsTask(app)

	if got := h.Alias(); got != "OpenRouterSyncModelsTask" {
		t.Fatalf("Alias() = %q", got)
	}
	if h.Title() == "" {
		t.Fatalf("Title() should not be empty")
	}
	if h.Description() == "" {
		t.Fatalf("Description() should not be empty")
	}

	var _ taskstore.TaskHandlerInterface = h
}

func TestOpenRouterModelID_DeterministicAndTrimsSpace(t *testing.T) {
	a := openRouterModelID("provider", "openai/gpt-4o-mini")
	b := openRouterModelID(" provider ", " openai/gpt-4o-mini ")
	if a != b {
		t.Fatalf("expected trimmed ids to match: %q vs %q", a, b)
	}
	c := openRouterModelID("provider", "other/model")
	if a == c {
		t.Fatalf("expected different model keys to produce different ids")
	}
}

func TestNewOpenRouterSyncModelsTask_DefaultHTTPClientIsBounded(t *testing.T) {
	handler := NewOpenRouterSyncModelsTask(nil)
	if handler.httpClient == nil {
		t.Fatal("expected default HTTP client")
	}
	if handler.httpClient.Timeout != defaultOpenRouterHTTPTimeout {
		t.Fatalf("expected timeout %v, got %v", defaultOpenRouterHTTPTimeout, handler.httpClient.Timeout)
	}
}
