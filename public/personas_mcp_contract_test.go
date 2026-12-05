package public

import (
	"regexp"
	"strings"
	"testing"
)

// TestPersonasDashboardMcpPayloadContract guards the release-critical T17
// invariant: the backend persona API contract uses mcp_server_ids arrays for
// create/update payloads and list/find responses. The dashboard must submit
// mcp_server_ids arrays and must never send the incompatible comma-separated
// "mcps" payload field. Internal comma-separated helper strings are allowed
// only inside UI helper code, not in the API payload object literal keys.
func TestPersonasDashboardMcpPayloadContract(t *testing.T) {
	t.Parallel()

	page := readEmbeddedDashboardPage(t, "dashboard/personas/index.html")

	required := []string{
		// create payload sends mcp_server_ids as an array
		"mcp_server_ids: parseMcps(getFormMcps('create'))",
		// update payload sends mcp_server_ids as an array
		"mcp_server_ids: parseMcps(getFormMcps('edit'))",
		// read/render logic consumes the mcp_server_ids array response field
		"parseMcpServerIds(a.mcp_server_ids)",
		// edit form re-populates from the parsed array
		"setFormMcps('edit', agent.mcpServerIds || [])",
	}
	for _, needle := range required {
		if !strings.Contains(page, needle) {
			t.Errorf("personas dashboard missing contract marker %q", needle)
		}
	}

	// No object literal may use `mcps` as a payload key. The hidden form
	// inputs named "mcps" are internal UI storage only and are never
	// serialized into the payload because payloads are built explicitly.
	payloadKeyPattern := regexp.MustCompile(`(?m)^\s+mcps:`)
	if match := payloadKeyPattern.FindString(page); match != "" {
		t.Errorf("personas dashboard must not use incompatible 'mcps' payload field, found %q", strings.TrimSpace(match))
	}

	for _, forbidden := range []string{
		"mcps: getFormMcps",
		"mcps: String(a.mcps",
		"a.mcps",
	} {
		if strings.Contains(page, forbidden) {
			t.Errorf("personas dashboard contains incompatible legacy pattern %q", forbidden)
		}
	}
}
