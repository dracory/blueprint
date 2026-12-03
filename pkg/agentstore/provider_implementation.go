package agentstore

import (
	"github.com/dracory/dataobject"
	"github.com/dracory/uid"
	"github.com/dromara/carbon/v2"
)

func NewProvider() ProviderInterface {
	id := uid.HumanUid()
	now := carbon.Now(carbon.UTC).ToDateTimeString()
	softDeletedAt := MAX_DATETIME

	provider := providerImplementation{}
	provider.SetID(id)
	provider.SetName("")
	provider.SetStatus("")
	provider.SetDescription("")
	provider.SetAPIUrl("")
	provider.SetAPIKey("")
	provider.SetCreatedAt(now)
	provider.SetUpdatedAt(now)
	provider.SetSoftDeletedAt(softDeletedAt)

	return &provider
}

type providerImplementation struct {
	dataobject.DataObject
}

// ============================================================================
// Helpers
// ============================================================================

func (p *providerImplementation) IsSoftDeleted() bool {
	return p.GetSoftDeletedAtCarbon().IsPast()
}

// ============================================================================
// Getters and Setters
// ============================================================================

func (p *providerImplementation) GetID() string {
	return p.Get("id")
}

func (p *providerImplementation) SetID(id string) {
	p.Set("id", id)
}

func (p *providerImplementation) GetStatus() string {
	return p.Get("status")
}

func (p *providerImplementation) SetStatus(v string) {
	p.Set("status", v)
}

func (p *providerImplementation) GetName() string {
	return p.Get("name")
}

func (p *providerImplementation) SetName(v string) {
	p.Set("name", v)
}

func (p *providerImplementation) GetDescription() string {
	return p.Get("description")
}

func (p *providerImplementation) SetDescription(v string) {
	p.Set("description", v)
}

func (p *providerImplementation) GetAPIUrl() string {
	return p.Get("api_url")
}

func (p *providerImplementation) SetAPIUrl(v string) {
	p.Set("api_url", v)
}

func (p *providerImplementation) GetAPIKey() string {
	return p.Get("api_key")
}

func (p *providerImplementation) SetAPIKey(v string) {
	p.Set("api_key", v)
}

// Timestamps as strings with carbon helpers
func (p *providerImplementation) GetCreatedAt() string {
	return p.Get("created_at")
}

func (p *providerImplementation) GetCreatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(p.GetCreatedAt(), carbon.UTC)
}

func (p *providerImplementation) SetCreatedAt(t string) {
	p.Set("created_at", t)
}

func (p *providerImplementation) GetUpdatedAt() string {
	return p.Get("updated_at")
}

func (p *providerImplementation) GetUpdatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(p.GetUpdatedAt(), carbon.UTC)
}

func (p *providerImplementation) SetUpdatedAt(t string) {
	p.Set("updated_at", t)
}

func (p *providerImplementation) GetSoftDeletedAt() string {
	return p.Get("soft_deleted_at")
}

func (p *providerImplementation) GetSoftDeletedAtCarbon() *carbon.Carbon {
	return carbon.Parse(p.GetSoftDeletedAt(), carbon.UTC)
}

func (p *providerImplementation) SetSoftDeletedAt(t string) {
	p.Set("soft_deleted_at", t)
}
