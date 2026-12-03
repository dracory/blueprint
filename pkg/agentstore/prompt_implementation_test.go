package agentstore

import (
	"testing"
	"time"

	"github.com/dromara/carbon/v2"
	"github.com/stretchr/testify/assert"
)

func TestNewPrompt_Defaults(t *testing.T) {
	p := NewPrompt()

	assert.NotEmpty(t, p.GetID())
	assert.Equal(t, "", p.GetName())
	assert.Equal(t, "", p.GetContent())

	h := p.GetHistory()
	assert.NotNil(t, h)
	assert.Len(t, h, 0)

	assert.False(t, p.GetCreatedAt().IsZero())
	assert.False(t, p.GetUpdatedAt().IsZero())

	assert.Equal(t, MAX_DATETIME, p.GetSoftDeletedAtCarbon().ToDateTimeString())
	assert.False(t, p.IsSoftDeleted())
}

func TestPrompt_SettersAndGetters(t *testing.T) {
	p := NewPrompt()

	createdAt := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	softDeletedAt := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)

	p.SetID("prompt_1")
	p.SetName("Prompt Name")
	p.SetContent("System content")
	p.SetCreatedAt(createdAt)
	p.SetUpdatedAt(updatedAt)
	p.SetSoftDeletedAt(softDeletedAt)

	assert.Equal(t, "prompt_1", p.GetID())
	assert.Equal(t, "Prompt Name", p.GetName())
	assert.Equal(t, "System content", p.GetContent())
	assert.True(t, p.GetCreatedAt().Equal(createdAt))
	assert.True(t, p.GetUpdatedAt().Equal(updatedAt))
	assert.True(t, p.GetSoftDeletedAt().Equal(softDeletedAt))
}

func TestPrompt_History_DefaultsToEmptySlice(t *testing.T) {
	p := NewPrompt()

	p.SetHistory(nil)
	h := p.GetHistory()
	assert.NotNil(t, h)
	assert.Len(t, h, 0)
}

func TestPrompt_History_SetAndGet(t *testing.T) {
	p := NewPrompt()

	v1 := NewPromptVersion()
	v1.SetContent("v1")
	v1.SetCreatedAt(time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC))

	v2 := NewPromptVersion()
	v2.SetContent("v2")
	v2.SetCreatedAt(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))

	p.SetHistory([]PromptVersionInterface{v1, v2})

	h := p.GetHistory()
	assert.Len(t, h, 2)
	assert.Equal(t, "v1", h[0].GetContent())
	assert.Equal(t, "v2", h[1].GetContent())
}

func TestPrompt_IsSoftDeleted(t *testing.T) {
	p := NewPrompt()
	p.SetSoftDeletedAt(carbon.Yesterday(carbon.UTC).StdTime())
	assert.True(t, p.IsSoftDeleted())
}

func TestPromptVersionImplementation(t *testing.T) {
	pv := NewPromptVersion()

	createdAt := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	pv.SetContent("content")
	pv.SetCreatedAt(createdAt)

	assert.Equal(t, "content", pv.GetContent())
	assert.True(t, pv.GetCreatedAt().Equal(createdAt))
	assert.Equal(t, "2026-01-01 08:00:00", pv.GetCreatedAtCarbon().ToDateTimeString())
}
