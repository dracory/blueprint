package agentstore

import (
	"github.com/dracory/dataobject"
	"github.com/dracory/uid"
	"github.com/dromara/carbon/v2"
)

func NewPersona() PersonaInterface {
	id := uid.HumanUid()
	now := carbon.Now(carbon.UTC).ToDateTimeString()
	softDeletedAt := MAX_DATETIME

	persona := personaImplementation{}
	persona.SetID(id)
	persona.SetName("")
	persona.SetStatus("")
	persona.SetDescription("")
	persona.SetOwnerID("")
	persona.SetIsGlobal(false)
	persona.SetOpeningMessage("")
	persona.SetModelID("")
	persona.SetPromptID("")
	persona.SetMcpServerIDs([]string{})
	persona.SetCreatedAt(now)
	persona.SetUpdatedAt(now)
	persona.SetSoftDeletedAt(softDeletedAt)

	return &persona
}

type personaImplementation struct {
	dataobject.DataObject
}

// ============================================================================
// Helpers
// ============================================================================

func (a *personaImplementation) IsSoftDeleted() bool {
	return a.GetSoftDeletedAtCarbon().IsPast()
}

// ============================================================================
// Getters and Setters
// ============================================================================

func (a *personaImplementation) GetID() string {
	return a.Get("id")
}

func (a *personaImplementation) SetID(id string) {
	a.Set("id", id)
}

func (a *personaImplementation) GetName() string {
	return a.Get("name")
}

func (a *personaImplementation) SetName(v string) {
	a.Set("name", v)
}

func (a *personaImplementation) GetStatus() string {
	return a.Get("status")
}

func (a *personaImplementation) SetStatus(v string) {
	a.Set("status", v)
}

func (a *personaImplementation) GetDescription() string {
	return a.Get("description")
}

func (a *personaImplementation) SetDescription(v string) {
	a.Set("description", v)
}

func (a *personaImplementation) GetOwnerID() string {
	return a.Get(FIELD_OWNER_ID)
}

func (a *personaImplementation) SetOwnerID(v string) {
	a.Set(FIELD_OWNER_ID, v)
}

func (a *personaImplementation) IsGlobal() bool {
	return a.GetIsGlobal() == YES
}

func (a *personaImplementation) GetIsGlobal() string {
	return a.Get(FIELD_IS_GLOBAL)
}

func (a *personaImplementation) SetIsGlobal(v bool) {
	if v {
		a.Set(FIELD_IS_GLOBAL, YES)
		return
	}
	a.Set(FIELD_IS_GLOBAL, NO)
}

func (a *personaImplementation) GetOpeningMessage() string {
	return a.Get("opening_message")
}

func (a *personaImplementation) SetOpeningMessage(v string) {
	a.Set("opening_message", v)
}

func (a *personaImplementation) GetModelID() string {
	return a.Get("model_id")
}

func (a *personaImplementation) SetModelID(v string) {
	a.Set("model_id", v)
}

func (a *personaImplementation) GetPromptID() string {
	return a.Get("prompt_id")
}

func (a *personaImplementation) SetPromptID(v string) {
	a.Set("prompt_id", v)
}

func (a *personaImplementation) GetMcpServerIDs() []string {
	return splitCommaSeparatedIDs(a.Get("mcp_server_ids"))
}

func (a *personaImplementation) SetMcpServerIDs(v []string) {
	a.Set("mcp_server_ids", joinCommaSeparatedIDs(v))
}

// Timestamps as strings with carbon helpers
func (a *personaImplementation) GetCreatedAt() string {
	return a.Get("created_at")
}

func (a *personaImplementation) GetCreatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(a.GetCreatedAt(), carbon.UTC)
}

func (a *personaImplementation) SetCreatedAt(t string) {
	a.Set("created_at", t)
}

func (a *personaImplementation) GetUpdatedAt() string {
	return a.Get("updated_at")
}

func (a *personaImplementation) GetUpdatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(a.GetUpdatedAt(), carbon.UTC)
}

func (a *personaImplementation) SetUpdatedAt(t string) {
	a.Set("updated_at", t)
}

func (a *personaImplementation) GetSoftDeletedAt() string {
	return a.Get("soft_deleted_at")
}

func (a *personaImplementation) GetSoftDeletedAtCarbon() *carbon.Carbon {
	return carbon.Parse(a.GetSoftDeletedAt(), carbon.UTC)
}

func (a *personaImplementation) SetSoftDeletedAt(t string) {
	a.Set("soft_deleted_at", t)
}
