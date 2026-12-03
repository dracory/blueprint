package public

import (
	"io/fs"
	"testing"
)

// TestPublicFS embeds the key product files so the binary serves the UI
// without relying on the on-disk public directory.
func TestPublicFS_KeyFilesEmbedded(t *testing.T) {
	t.Parallel()

	files := []string{
		"index.html",
		"website/home/index.html",
		"dashboard/index.html",
		"dashboard/home/index.html",
		"dashboard/chat/index.html",
		"dashboard/chat/script.js",
		"dashboard/chats/index.html",
		"dashboard/mcps/index.html",
		"dashboard/models/index.html",
		"dashboard/personas/index.html",
		"dashboard/prompts/index.html",
		"dashboard/providers/index.html",
		"dashboard/shared/api.js",
		"dashboard/shared/alerts.js",
		"dashboard/shared/components/dashboard-layout.js",
		"dashboard/shared/components/dashboard-navigation.js",
		"dashboard/shared/components/dashboard-footer.js",
		"dashboard/shared/styles/theme.css",
		"auth/authknight/login/index.html",
		"auth/authknight/auth/index.html",
		"auth/authknight/logout/index.html",
		"auth/shared/auth.js",
		"auth/shared/auth-layout.js",
		"shared/favicon.svg",
		"shared/theme.js",
		"shared/styles/theme.css",
	}

	for _, name := range files {
		if _, err := fs.Stat(PublicFS(), name); err != nil {
			t.Errorf("expected %q to be embedded: %v", name, err)
		}
	}
}

// TestPublicFS_NoEmptyScaffoldDirectories ensures the scaffold directories
// were replaced with real content.
func TestPublicFS_NoEmptyScaffoldDirectories(t *testing.T) {
	t.Parallel()

	dirs := []string{"website", "dashboard", "auth", "shared"}

	for _, dir := range dirs {
		entries, err := fs.ReadDir(PublicFS(), dir)
		if err != nil {
			t.Errorf("expected embedded dir %q: %v", dir, err)
			continue
		}
		if len(entries) == 0 {
			t.Errorf("expected embedded dir %q to be non-empty", dir)
		}
	}
}

// TestPublicHandler verifies the helper handler is constructible.
func TestPublicHandler_Constructible(t *testing.T) {
	t.Parallel()

	if PublicHandler() == nil {
		t.Fatal("expected PublicHandler to return a non-nil handler")
	}
}
