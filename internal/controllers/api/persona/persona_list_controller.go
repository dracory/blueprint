package persona

import (
	"encoding/json"
	"net/http"
	"strings"

	"project/internal/app"
	"project/pkg/agentstore"

	"github.com/dracory/api"
)

// PersonaListController lists personas with the v1 query/pagination contract.
type PersonaListController struct {
	app app.AppInterface
}

// NewPersonaListController constructs the controller.
func NewPersonaListController(app app.AppInterface) *PersonaListController {
	return &PersonaListController{app: app}
}

type personaListRequestPayload struct {
	Query              string `json:"query"`
	OrderBy            string `json:"order_by"`
	Limit              int    `json:"limit"`
	Offset             int    `json:"offset"`
	IncludeSoftDeleted bool   `json:"include_soft_deleted"`
	Status             string `json:"status"`
	Name               string `json:"name"`
	ID                 string `json:"id"`
	CreatedFrom        string `json:"created_from"`
	CreatedTo          string `json:"created_to"`
	UpdatedFrom        string `json:"updated_from"`
	UpdatedTo          string `json:"updated_to"`
}

// Handler handles POST /api/persona-list.
func (c *PersonaListController) Handler(w http.ResponseWriter, r *http.Request) string {
	if c.app == nil || c.app.IsDisabledAgentStore() {
		return api.Error("agent store is required").ToString()
	}
	user := authenticatedPersonaUser(r)
	if user == nil {
		return api.Error("user is required").ToString()
	}

	payload := personaListRequestPayload{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}

	q := agentstore.PersonaQuery{
		Query:              strings.TrimSpace(payload.Query),
		OrderBy:            strings.TrimSpace(payload.OrderBy),
		Limit:              payload.Limit,
		Offset:             payload.Offset,
		IncludeSoftDeleted: payload.IncludeSoftDeleted,
		Status:             strings.TrimSpace(payload.Status),
		Name:               strings.TrimSpace(payload.Name),
		ID:                 strings.TrimSpace(payload.ID),
		CreatedFrom:        strings.TrimSpace(payload.CreatedFrom),
		CreatedTo:          strings.TrimSpace(payload.CreatedTo),
		UpdatedFrom:        strings.TrimSpace(payload.UpdatedFrom),
		UpdatedTo:          strings.TrimSpace(payload.UpdatedTo),
		VisibleToUserID:    personaUserID(user),
	}

	personas, total, err := c.app.GetAgentStore().PersonaList(r.Context(), q)
	if err != nil {
		c.app.GetLogger().Error(err.Error())
		return api.Error("failed to list agents").ToString()
	}

	items := make([]map[string]any, 0, len(personas))
	for _, a := range personas {
		if a == nil {
			continue
		}
		items = append(items, personaToMap(a, user))
	}

	return api.SuccessWithData("success", map[string]any{
		"items":             items,
		"total":             total,
		"can_create_global": canCreateGlobalPersona(user),
	}).ToString()
}
