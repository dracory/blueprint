package agentstore

// PersonaQuery defines filters for listing personas.
// OrderBy example: "created_at desc", default "created_at desc".
type PersonaQuery struct {
	Query              string
	OrderBy            string
	Limit              int
	Offset             int
	IncludeSoftDeleted bool

	Status string
	Name   string
	ID     string

	// Optional datetime range filters as strings (expected format: YYYY-MM-DD HH:MM:SS)
	CreatedFrom string
	CreatedTo   string

	UpdatedFrom string
	UpdatedTo   string
}
