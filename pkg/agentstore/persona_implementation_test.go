package agentstore

import (
	"testing"

	"github.com/dromara/carbon/v2"
	"github.com/stretchr/testify/assert"
)

func TestAgentImplementation(t *testing.T) {
	t.Run("NewPersona", func(t *testing.T) {
		a := NewPersona()
		assert.NotEmpty(t, a.GetID())
		assert.Equal(t, "", a.GetName())
		assert.Equal(t, "", a.GetStatus())
		assert.Equal(t, "", a.GetDescription())
		assert.Equal(t, "", a.GetOpeningMessage())
		assert.Equal(t, "", a.GetModelID())
		assert.Equal(t, "", a.GetPromptID())
		assert.Empty(t, a.GetMcpServerIDs())
		assert.NotEmpty(t, a.GetCreatedAt())
		assert.NotEmpty(t, a.GetUpdatedAt())
		assert.Equal(t, MAX_DATETIME, a.GetSoftDeletedAt())
		assert.False(t, a.IsSoftDeleted())
	})

	t.Run("PersonaProperties", func(t *testing.T) {
		a := NewPersona()

		a.SetName("test-agent")
		a.SetStatus("active")
		a.SetDescription("test description")
		a.SetOpeningMessage("opening message")
		a.SetModelID("model_123")
		a.SetPromptID("prompt_123")
		a.SetMcpServerIDs([]string{"mcp_123"})

		assert.Equal(t, "test-agent", a.GetName())
		assert.Equal(t, "active", a.GetStatus())
		assert.Equal(t, "test description", a.GetDescription())
		assert.Equal(t, "opening message", a.GetOpeningMessage())
		assert.Equal(t, "model_123", a.GetModelID())
		assert.Equal(t, "prompt_123", a.GetPromptID())
		assert.Equal(t, []string{"mcp_123"}, a.GetMcpServerIDs())
	})

	t.Run("SoftDelete", func(t *testing.T) {
		a := NewPersona()
		a.SetSoftDeletedAt(carbon.Yesterday(carbon.UTC).ToDateTimeString())
		assert.True(t, a.IsSoftDeleted())
	})
}
