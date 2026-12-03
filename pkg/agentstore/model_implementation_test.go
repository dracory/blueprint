package agentstore

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestModelImplementation(t *testing.T) {
	t.Run("ModelImplementation_Source", func(t *testing.T) {
		model := NewModel()

		// Test that new models have MANUAL source by default
		if model.GetSource() != SOURCE_MANUAL {
			t.Fatalf("expected new model source to be %s, got %s", SOURCE_MANUAL, model.GetSource())
		}

		// Test setting source
		model.SetSource(SOURCE_OPENROUTER_API)
		if model.GetSource() != SOURCE_OPENROUTER_API {
			t.Fatalf("expected source to be %s, got %s", SOURCE_OPENROUTER_API, model.GetSource())
		}

		// Test setting to empty string
		model.SetSource("")
		if model.GetSource() != "" {
			t.Fatalf("expected source to be empty, got %s", model.GetSource())
		}
	})

	t.Run("NewModel", func(t *testing.T) {
		model := NewModel()
		assert.NotEmpty(t, model.GetID())
		assert.Equal(t, "", model.GetName())
		assert.Equal(t, "", model.GetStatus())
		assert.Equal(t, "", model.GetProviderID())
	})

	t.Run("ModelProperties", func(t *testing.T) {
		model := NewModel()

		model.SetName("test-model")
		model.SetDescription("test description")
		model.SetProviderID("provider_123")
		model.SetProviderModelKey("gpt-4")

		assert.Equal(t, "test-model", model.GetName())
		assert.Equal(t, "test description", model.GetDescription())
		assert.Equal(t, "provider_123", model.GetProviderID())
		assert.Equal(t, "gpt-4", model.GetProviderModelKey())
	})

	t.Run("Timestamps", func(t *testing.T) {
		model := NewModel()
		assert.NotEmpty(t, model.GetCreatedAt())
		assert.NotEmpty(t, model.GetUpdatedAt())
		assert.False(t, model.IsSoftDeleted())
	})
}
