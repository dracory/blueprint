package public

import (
	"io/fs"
	"strings"
	"testing"
)

func readEmbeddedDashboardPage(t *testing.T, name string) string {
	t.Helper()
	data, err := fs.ReadFile(PublicFS(), name)
	if err != nil {
		t.Fatalf("read embedded %s: %v", name, err)
	}
	return string(data)
}

func TestCatalogDashboardsHonorMutationPermissions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path string
	}{
		{name: "prompts", path: "dashboard/prompts/index.html"},
		{name: "personas", path: "dashboard/personas/index.html"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			page := readEmbeddedDashboardPage(t, tc.path)
			required := []string{
				"can_update",
				"can_delete",
				"canUpdate",
				"canDelete",
				"const editButton",
				"const deleteButton",
				"${editButton}",
				"${deleteButton}",
				"is_global",
				"isGlobal",
				"Global",
			}
			for _, needle := range required {
				if !strings.Contains(page, needle) {
					t.Errorf("%s missing permission/visibility marker %q", tc.path, needle)
				}
			}
		})
	}
}
