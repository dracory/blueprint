package prompt

import (
	"net/http"
	"strings"

	"project/internal/controllers/api/authz"
	"project/pkg/agentstore"

	"github.com/dracory/userstore"
)

func authenticatedPromptUser(r *http.Request) userstore.UserInterface {
	return authz.User(r)
}

func canUsePrompt(prompt agentstore.PromptInterface, user userstore.UserInterface) bool {
	if prompt == nil || user == nil {
		return false
	}
	return authz.CanUseOwnedGlobal(prompt.GetOwnerID(), prompt.IsGlobal(), user.GetID())
}

func canMutatePrompt(prompt agentstore.PromptInterface, user userstore.UserInterface) bool {
	if prompt == nil || user == nil {
		return false
	}
	return authz.CanMutateOwnedGlobal(prompt.GetOwnerID(), prompt.IsGlobal(), user)
}

func canCreateGlobalPrompt(user userstore.UserInterface) bool {
	return authz.IsAdministrator(user)
}

func userID(user userstore.UserInterface) string {
	if user == nil {
		return ""
	}
	return strings.TrimSpace(user.GetID())
}
