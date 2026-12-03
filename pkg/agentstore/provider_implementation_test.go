package agentstore

import (
	"testing"

	"github.com/dromara/carbon/v2"
	"github.com/stretchr/testify/assert"
)

func TestProviderImplementation(t *testing.T) {
	t.Run("NewProvider", func(t *testing.T) {
		p := NewProvider()
		assert.NotEmpty(t, p.GetID())
		assert.Equal(t, "", p.GetName())
		assert.Equal(t, "", p.GetStatus())
		assert.Equal(t, "", p.GetDescription())
		assert.Equal(t, "", p.GetAPIUrl())
		assert.Equal(t, "", p.GetAPIKey())
		assert.NotEmpty(t, p.GetCreatedAt())
		assert.NotEmpty(t, p.GetUpdatedAt())
		assert.Equal(t, MAX_DATETIME, p.GetSoftDeletedAt())
		assert.False(t, p.IsSoftDeleted())
	})

	t.Run("ProviderProperties", func(t *testing.T) {
		p := NewProvider()

		p.SetName("openai")
		p.SetDescription("OpenAI provider")
		p.SetStatus("active")
		p.SetAPIUrl("https://api.openai.com")
		p.SetAPIKey("sk_test_123")

		assert.Equal(t, "openai", p.GetName())
		assert.Equal(t, "OpenAI provider", p.GetDescription())
		assert.Equal(t, "active", p.GetStatus())
		assert.Equal(t, "https://api.openai.com", p.GetAPIUrl())
		assert.Equal(t, "sk_test_123", p.GetAPIKey())
	})

	t.Run("SoftDelete", func(t *testing.T) {
		p := NewProvider()
		p.SetSoftDeletedAt(carbon.Yesterday(carbon.UTC).ToDateTimeString())
		assert.True(t, p.IsSoftDeleted())
	})
}
