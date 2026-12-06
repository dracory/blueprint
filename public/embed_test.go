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
		"user/index.html",
		"user/chat/index.html",
		"user/chat/script.js",
		"user/chats/index.html",
		"user/personas/index.html",
		"user/prompts/index.html",
		"admin/home/index.html",
		"admin/providers/index.html",
		"admin/models/index.html",
		"admin/mcps/index.html",
		"shared/api.js",
		"shared/alerts.js",
		"shared/components/dashboard-layout.js",
		"shared/components/dashboard-navigation.js",
		"shared/components/dashboard-footer.js",
		"shared/styles/theme-product.css",
		"auth/authknight/login/index.html",
		"auth/authknight/auth/index.html",
		"auth/authknight/complete-registration/index.html",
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

	dirs := []string{"website", "user", "admin", "auth", "shared"}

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

// TestPublicFS_GoSourceFilesNotEmbedded proves that Go source, test files,
// and other non-asset root files are never embedded in the public filesystem.
// A broad root embed pattern would otherwise disclose server source code to
// any HTTP client.
func TestPublicFS_GoSourceFilesNotEmbedded(t *testing.T) {
	t.Parallel()

	files := []string{
		"embed.go",
		"embed_test.go",
	}

	for _, name := range files {
		if _, err := fs.Stat(PublicFS(), name); err == nil {
			t.Errorf("expected %q to NOT be embedded, but it is", name)
		}
	}
}

// TestPublicFS_NoGoFilesAnywhere walks the whole embedded tree and fails if
// any Go source file is embedded at any depth.
func TestPublicFS_NoGoFilesAnywhere(t *testing.T) {
	t.Parallel()

	err := fs.WalkDir(PublicFS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && len(path) > 3 && path[len(path)-3:] == ".go" {
			t.Errorf("go source file embedded in public filesystem: %q", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk failed: %v", err)
	}
}
