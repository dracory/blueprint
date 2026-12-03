package agentstore

// ChatMessageQuery defines the filters for listing chat messages.
type ChatMessageQuery struct {
	OwnerID            string
	ChatID             string
	IncludeSoftDeleted bool

	Limit   int
	Offset  int
	OrderBy string
}
