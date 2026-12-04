package agentstore

import "strings"

// OwnedGlobalVisible reports whether a resource using the owner/global
// visibility model is visible and usable by userID. Global records are
// visible to every authenticated user; private records only to their owner.
func OwnedGlobalVisible(ownerID string, isGlobal bool, userID string) bool {
	if isGlobal {
		return true
	}
	ownerID = strings.TrimSpace(ownerID)
	userID = strings.TrimSpace(userID)
	return ownerID != "" && ownerID == userID
}
