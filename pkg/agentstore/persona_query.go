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

	// VisibleToUserID restricts the result to rows owned by that user plus
	// administrator-curated global rows. Empty preserves the unfiltered
	// store-level behavior for internal callers and backwards compatibility.
	VisibleToUserID string

	// Optional datetime range filters as strings (expected format: YYYY-MM-DD HH:MM:SS)
	CreatedFrom string
	CreatedTo   string

	UpdatedFrom string
	UpdatedTo   string
}
