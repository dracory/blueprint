package agentstore

import (
	"github.com/dracory/dataobject"
	"github.com/dracory/uid"
	"github.com/dromara/carbon/v2"
)

func NewChat() ChatInterface {
	id := uid.HumanUid()
	now := carbon.Now(carbon.UTC).ToDateTimeString()
	softDeletedAt := MAX_DATETIME

	chat := chatImplementation{}
	chat.SetID(id)
	chat.SetOwnerID("")
	chat.SetAgentID("")
	chat.SetTitle("")
	chat.SetStatus("")
	chat.SetCreatedAt(now)
	chat.SetUpdatedAt(now)
	chat.SetSoftDeletedAt(softDeletedAt)

	return &chat
}

type chatImplementation struct {
	dataobject.DataObject
}

func (c *chatImplementation) IsSoftDeleted() bool {
	return c.GetSoftDeletedAtCarbon().IsPast()
}

func (c *chatImplementation) GetID() string   { return c.Get("id") }
func (c *chatImplementation) SetID(id string) { c.Set("id", id) }

func (c *chatImplementation) GetOwnerID() string  { return c.Get("owner_id") }
func (c *chatImplementation) SetOwnerID(v string) { c.Set("owner_id", v) }

func (c *chatImplementation) GetAgentID() string  { return c.Get("agent_id") }
func (c *chatImplementation) SetAgentID(v string) { c.Set("agent_id", v) }

func (c *chatImplementation) GetTitle() string  { return c.Get("title") }
func (c *chatImplementation) SetTitle(v string) { c.Set("title", v) }

func (c *chatImplementation) GetStatus() string  { return c.Get("status") }
func (c *chatImplementation) SetStatus(v string) { c.Set("status", v) }

func (c *chatImplementation) GetCreatedAt() string { return c.Get("created_at") }
func (c *chatImplementation) GetCreatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(c.GetCreatedAt(), carbon.UTC)
}
func (c *chatImplementation) SetCreatedAt(t string) { c.Set("created_at", t) }

func (c *chatImplementation) GetUpdatedAt() string { return c.Get("updated_at") }
func (c *chatImplementation) GetUpdatedAtCarbon() *carbon.Carbon {
	return carbon.Parse(c.GetUpdatedAt(), carbon.UTC)
}
func (c *chatImplementation) SetUpdatedAt(t string) { c.Set("updated_at", t) }

func (c *chatImplementation) GetSoftDeletedAt() string { return c.Get("soft_deleted_at") }
func (c *chatImplementation) GetSoftDeletedAtCarbon() *carbon.Carbon {
	return carbon.Parse(c.GetSoftDeletedAt(), carbon.UTC)
}
func (c *chatImplementation) SetSoftDeletedAt(t string) { c.Set("soft_deleted_at", t) }
