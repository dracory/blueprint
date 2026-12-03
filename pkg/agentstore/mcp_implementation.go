package agentstore

import (
	"strings"

	"github.com/dracory/dataobject"
	"github.com/dracory/uid"
	"github.com/dromara/carbon/v2"
)

func NewMcpServer() McpServerInterface {
	id := uid.HumanUid()
	now := carbon.Now(carbon.UTC).ToDateTimeString()
	softDeletedAt := MAX_DATETIME

	mcp := mcpServerImplementation{}
	mcp.SetID(id)
	mcp.SetName("")
	mcp.SetDescription("")
	mcp.SetTransport("")
	mcp.SetBaseURL("")
	mcp.SetHeadersToken("")
	mcp.SetAPIKeyToken("")
	mcp.SetEnabled(false)
	mcp.SetCreatedAt(now)
	mcp.SetUpdatedAt(now)
	mcp.SetSoftDeletedAt(softDeletedAt)

	return &mcp
}

type mcpServerImplementation struct {
	dataobject.DataObject
}

func (m *mcpServerImplementation) IsSoftDeleted() bool {
	return m.GetSoftDeletedAtCarbon().IsPast()
}

func (m *mcpServerImplementation) GetID() string {
	return m.Get("id")
}

func (m *mcpServerImplementation) SetID(id string) {
	m.Set("id", id)
}

func (m *mcpServerImplementation) GetName() string {
	return m.Get("name")
}

func (m *mcpServerImplementation) SetName(v string) {
	m.Set("name", v)
}

func (m *mcpServerImplementation) GetDescription() string {
	return m.Get("description")
}

func (m *mcpServerImplementation) SetDescription(v string) {
	m.Set("description", v)
}

func (m *mcpServerImplementation) GetTransport() string {
	return m.Get("transport")
}

func (m *mcpServerImplementation) SetTransport(v string) {
	m.Set("transport", v)
}

func (m *mcpServerImplementation) GetBaseURL() string {
	return m.Get("base_url")
}

func (m *mcpServerImplementation) SetBaseURL(v string) {
	m.Set("base_url", v)
}

func (m *mcpServerImplementation) GetHeadersToken() string {
	return m.Get("headers_token")
}

func (m *mcpServerImplementation) SetHeadersToken(v string) {
	m.Set("headers_token", v)
}

func (m *mcpServerImplementation) GetAPIKeyToken() string {
	return m.Get("api_key_token")
}

func (m *mcpServerImplementation) SetAPIKeyToken(v string) {
	m.Set("api_key_token", v)
}

func (m *mcpServerImplementation) GetEnabled() bool {
	v := m.GetEnabledString()
	return v == YES
}

func (m *mcpServerImplementation) GetEnabledString() string {
	v := m.Get("enabled")
	v = strings.TrimSpace(v)
	v = strings.ToLower(v)
	if v == "" {
		return NO
	}
	return v
}

func (m *mcpServerImplementation) SetEnabled(v bool) {
	if v {
		m.SetEnabledString(YES)
		return
	}
	m.SetEnabledString(NO)
}

func (m *mcpServerImplementation) SetEnabledString(v string) {
	v = strings.TrimSpace(v)
	v = strings.ToLower(v)
	if v == "" {
		v = NO
	}
	m.Set("enabled", v)
}

func (m *mcpServerImplementation) GetCreatedAt() string {
	return m.Get("created_at")
}

func (m *mcpServerImplementation) GetCreatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(m.GetCreatedAt(), carbon.UTC)
}

func (m *mcpServerImplementation) SetCreatedAt(t string) {
	m.Set("created_at", t)
}

func (m *mcpServerImplementation) GetUpdatedAt() string {
	return m.Get("updated_at")
}

func (m *mcpServerImplementation) GetUpdatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(m.GetUpdatedAt(), carbon.UTC)
}

func (m *mcpServerImplementation) SetUpdatedAt(t string) {
	m.Set("updated_at", t)
}

func (m *mcpServerImplementation) GetSoftDeletedAt() string {
	return m.Get("soft_deleted_at")
}

func (m *mcpServerImplementation) GetSoftDeletedAtCarbon() *carbon.Carbon {
	return carbon.Parse(m.GetSoftDeletedAt(), carbon.UTC)
}

func (m *mcpServerImplementation) SetSoftDeletedAt(t string) {
	m.Set("soft_deleted_at", t)
}
