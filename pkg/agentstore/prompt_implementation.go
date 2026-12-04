package agentstore

import (
	"time"

	"github.com/dracory/dataobject"
	"github.com/dracory/uid"
	"github.com/dromara/carbon/v2"
)

func NewPrompt() PromptInterface {
	id := uid.HumanUid()
	now := time.Now().UTC()
	softDeletedAt := carbon.Parse(MAX_DATETIME, carbon.UTC).StdTime()

	p := promptImplementation{}
	p.SetID(id)
	p.SetName("")
	p.SetContent("")
	p.SetOwnerID("")
	p.SetIsGlobal(false)
	p.SetHistory([]PromptVersionInterface{})
	p.SetCreatedAt(now)
	p.SetUpdatedAt(now)
	p.SetSoftDeletedAt(softDeletedAt)

	return &p
}

type promptImplementation struct {
	dataobject.DataObject
	History []PromptVersionInterface
}

func (p *promptImplementation) IsSoftDeleted() bool {
	return p.GetSoftDeletedAtCarbon().IsPast()
}

func (p *promptImplementation) GetID() string {
	return p.Get("id")
}

func (p *promptImplementation) SetID(v string) {
	p.Set("id", v)
}

func (p *promptImplementation) GetName() string {
	return p.Get("name")
}

func (p *promptImplementation) SetName(v string) {
	p.Set("name", v)
}

func (p *promptImplementation) GetContent() string {
	return p.Get("content")
}

func (p *promptImplementation) SetContent(v string) {
	p.Set("content", v)
}

func (p *promptImplementation) GetOwnerID() string {
	return p.Get(FIELD_OWNER_ID)
}

func (p *promptImplementation) SetOwnerID(v string) {
	p.Set(FIELD_OWNER_ID, v)
}

func (p *promptImplementation) IsGlobal() bool {
	return p.GetIsGlobal() == YES
}

func (p *promptImplementation) GetIsGlobal() string {
	return p.Get(FIELD_IS_GLOBAL)
}

func (p *promptImplementation) SetIsGlobal(v bool) {
	if v {
		p.Set(FIELD_IS_GLOBAL, YES)
		return
	}
	p.Set(FIELD_IS_GLOBAL, NO)
}

func (p *promptImplementation) GetHistory() []PromptVersionInterface {
	if p.History == nil {
		return []PromptVersionInterface{}
	}
	return p.History
}

func (p *promptImplementation) SetHistory(v []PromptVersionInterface) {
	p.History = v
}

func (p *promptImplementation) GetCreatedAt() time.Time {
	return parseTimeFromDateTimeString(p.Get("created_at"))
}

func (p *promptImplementation) GetCreatedAtCarbon() *carbon.Carbon {
	return carbon.CreateFromStdTime(p.GetCreatedAt(), carbon.UTC)
}

func (p *promptImplementation) SetCreatedAt(v time.Time) {
	p.Set("created_at", formatDateTime(v))
}

func (p *promptImplementation) GetUpdatedAt() time.Time {
	return parseTimeFromDateTimeString(p.Get("updated_at"))
}

func (p *promptImplementation) GetUpdatedAtCarbon() *carbon.Carbon {
	return carbon.CreateFromStdTime(p.GetUpdatedAt(), carbon.UTC)
}

func (p *promptImplementation) SetUpdatedAt(v time.Time) {
	p.Set("updated_at", formatDateTime(v))
}

func (p *promptImplementation) GetSoftDeletedAt() time.Time {
	return parseTimeFromDateTimeString(p.Get("soft_deleted_at"))
}

func (p *promptImplementation) GetSoftDeletedAtCarbon() *carbon.Carbon {
	return carbon.CreateFromStdTime(p.GetSoftDeletedAt(), carbon.UTC)
}

func (p *promptImplementation) SetSoftDeletedAt(v time.Time) {
	p.Set("soft_deleted_at", formatDateTime(v))
}

type promptVersionImplementation struct {
	Content   string
	CreatedAt time.Time
}

func NewPromptVersion() PromptVersionInterface {
	return &promptVersionImplementation{}
}

func (pv *promptVersionImplementation) GetContent() string {
	return pv.Content
}

func (pv *promptVersionImplementation) SetContent(v string) {
	pv.Content = v
}

func (pv *promptVersionImplementation) GetCreatedAt() time.Time {
	return pv.CreatedAt
}

func (pv *promptVersionImplementation) GetCreatedAtCarbon() *carbon.Carbon {
	return carbon.CreateFromStdTime(pv.CreatedAt, carbon.UTC)
}

func (pv *promptVersionImplementation) SetCreatedAt(v time.Time) {
	pv.CreatedAt = v
}

func parseTimeFromDateTimeString(v string) time.Time {
	if v == "" {
		return time.Time{}
	}
	return carbon.Parse(v, carbon.UTC).StdTime()
}
