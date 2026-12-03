package agentstore

// ChatQuery defines the filters for listing chats.
type ChatQuery struct {
	OwnerID            string
	AgentID            string
	IncludeSoftDeleted bool

	Limit   int
	Offset  int
	OrderBy string
}
