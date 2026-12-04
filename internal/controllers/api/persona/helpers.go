package persona

import (
	"net/http"
	"strings"

	"project/internal/controllers/api/authz"
	"project/pkg/agentstore"

	"github.com/dracory/userstore"
)

func authenticatedPersonaUser(r *http.Request) userstore.UserInterface {
	return authz.User(r)
}

func personaUserID(user userstore.UserInterface) string {
	if user == nil {
		return ""
	}
	return strings.TrimSpace(user.GetID())
}

func canUsePersona(persona agentstore.PersonaInterface, user userstore.UserInterface) bool {
	if persona == nil || user == nil {
		return false
	}
	return authz.CanUseOwnedGlobal(persona.GetOwnerID(), persona.IsGlobal(), user.GetID())
}

func canMutatePersona(persona agentstore.PersonaInterface, user userstore.UserInterface) bool {
	if persona == nil || user == nil {
		return false
	}
	return authz.CanMutateOwnedGlobal(persona.GetOwnerID(), persona.IsGlobal(), user)
}

func canCreateGlobalPersona(user userstore.UserInterface) bool {
	return authz.IsAdministrator(user)
}

func canUsePromptReference(prompt agentstore.PromptInterface, user userstore.UserInterface) bool {
	if prompt == nil || user == nil {
		return false
	}
	return authz.CanUseOwnedGlobal(prompt.GetOwnerID(), prompt.IsGlobal(), user.GetID())
}
