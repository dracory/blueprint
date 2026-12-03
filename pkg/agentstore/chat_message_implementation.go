package agentstore

import (
	"encoding/json"
	"maps"

	"github.com/dracory/dataobject"
	"github.com/dracory/uid"
	"github.com/dromara/carbon/v2"
)

func NewChatMessage() ChatMessageInterface {
	id := uid.HumanUid()
	now := carbon.Now(carbon.UTC).ToDateTimeString()
	softDeletedAt := MAX_DATETIME

	m := chatMessageImplementation{}
	m.SetID(id)
	m.SetChatID("")
	m.SetOwnerID("")
	m.SetRole("")
	m.SetContent("")
	m.SetStatus("")
	m.SetCreatedAt(now)
	m.SetUpdatedAt(now)
	m.SetSoftDeletedAt(softDeletedAt)

	return &m
}

type chatMessageImplementation struct {
	dataobject.DataObject
}

func (m *chatMessageImplementation) IsSoftDeleted() bool {
	return m.GetSoftDeletedAtCarbon().IsPast()
}

func (m *chatMessageImplementation) GetID() string   { return m.Get("id") }
func (m *chatMessageImplementation) SetID(id string) { m.Set("id", id) }

func (m *chatMessageImplementation) GetChatID() string  { return m.Get("chat_id") }
func (m *chatMessageImplementation) SetChatID(v string) { m.Set("chat_id", v) }

func (m *chatMessageImplementation) GetOwnerID() string  { return m.Get("owner_id") }
func (m *chatMessageImplementation) SetOwnerID(v string) { m.Set("owner_id", v) }

func (m *chatMessageImplementation) GetRole() string  { return m.Get("role") }
func (m *chatMessageImplementation) SetRole(v string) { m.Set("role", v) }

func (m *chatMessageImplementation) GetContent() string  { return m.Get("content") }
func (m *chatMessageImplementation) SetContent(v string) { m.Set("content", v) }

func (m *chatMessageImplementation) GetStatus() string  { return m.Get("status") }
func (m *chatMessageImplementation) SetStatus(v string) { m.Set("status", v) }

func (m *chatMessageImplementation) GetCreatedAt() string { return m.Get("created_at") }
func (m *chatMessageImplementation) GetCreatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(m.GetCreatedAt(), carbon.UTC)
}
func (m *chatMessageImplementation) SetCreatedAt(t string) { m.Set("created_at", t) }

func (m *chatMessageImplementation) GetUpdatedAt() string { return m.Get("updated_at") }
func (m *chatMessageImplementation) GetUpdatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(m.GetUpdatedAt(), carbon.UTC)
}
func (m *chatMessageImplementation) SetUpdatedAt(t string) { m.Set("updated_at", t) }

func (m *chatMessageImplementation) GetSoftDeletedAt() string { return m.Get("soft_deleted_at") }
func (m *chatMessageImplementation) GetSoftDeletedAtCarbon() *carbon.Carbon {
	return carbon.Parse(m.GetSoftDeletedAt(), carbon.UTC)
}
func (m *chatMessageImplementation) SetSoftDeletedAt(t string) { m.Set("soft_deleted_at", t) }

func (m *chatMessageImplementation) GetMetadata() map[string]interface{} {
	metadataStr := m.Get("metadata")
	if metadataStr == "" {
		return make(map[string]interface{})
	}

	var metadata map[string]interface{}
	if err := json.Unmarshal([]byte(metadataStr), &metadata); err != nil {
		return make(map[string]interface{})
	}

	return metadata
}

func (m *chatMessageImplementation) SetMetadata(v map[string]interface{}) {
	if v == nil {
		m.Set("metadata", "")
		return
	}

	if metadataBytes, err := json.Marshal(v); err != nil {
		m.Set("metadata", "")
	} else {
		m.Set("metadata", string(metadataBytes))
	}
}

func (m *chatMessageImplementation) AddMetadata(v map[string]any) {
	if v == nil {
		return
	}

	metadata := m.GetMetadata()
	if metadata == nil {
		metadata = make(map[string]any)
	}
	maps.Copy(metadata, v)
	m.SetMetadata(metadata)
}
