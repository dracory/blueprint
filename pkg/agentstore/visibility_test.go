package agentstore

import (
	"context"
	"testing"
)

func TestOwnedGlobalVisibilityQueries(t *testing.T) {
	ctx := context.Background()
	st := NewTestStore(t, NewStoreOptions{})

	seedPersona := func(id, ownerID string, global bool) {
		t.Helper()
		persona := NewPersona()
		persona.SetID(id)
		persona.SetName(id)
		persona.SetOwnerID(ownerID)
		persona.SetIsGlobal(global)
		if err := st.PersonaCreate(ctx, persona); err != nil {
			t.Fatalf("seed persona %s: %v", id, err)
		}
	}
	seedPrompt := func(id, ownerID string, global bool) {
		t.Helper()
		prompt := NewPrompt()
		prompt.SetID(id)
		prompt.SetName(id)
		prompt.SetOwnerID(ownerID)
		prompt.SetIsGlobal(global)
		if err := st.PromptCreate(ctx, prompt); err != nil {
			t.Fatalf("seed prompt %s: %v", id, err)
		}
	}

	seedPersona("own-persona", "user1", false)
	seedPersona("other-persona", "user2", false)
	seedPersona("global-persona", "admin1", true)
	seedPrompt("own-prompt", "user1", false)
	seedPrompt("other-prompt", "user2", false)
	seedPrompt("global-prompt", "admin1", true)

	tests := []struct {
		name          string
		userID        string
		wantPersonas  map[string]bool
		wantPrompts   map[string]bool
		visiblePrompt string
		hiddenPrompt  string
	}{
		{
			name:   "ordinary user sees own and global only",
			userID: "user1",
			wantPersonas: map[string]bool{
				"own-persona": true, "other-persona": false, "global-persona": true,
			},
			wantPrompts: map[string]bool{
				"own-prompt": true, "other-prompt": false, "global-prompt": true,
			},
			visiblePrompt: "global-prompt",
			hiddenPrompt:  "other-prompt",
		},
		{
			name:   "second user sees their own and same global records",
			userID: "user2",
			wantPersonas: map[string]bool{
				"own-persona": false, "other-persona": true, "global-persona": true,
			},
			wantPrompts: map[string]bool{
				"own-prompt": false, "other-prompt": true, "global-prompt": true,
			},
			visiblePrompt: "other-prompt",
			hiddenPrompt:  "own-prompt",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			personas, total, err := st.PersonaList(ctx, PersonaQuery{VisibleToUserID: tc.userID})
			if err != nil {
				t.Fatalf("PersonaList() error = %v", err)
			}
			if total != 2 {
				t.Errorf("persona total = %d, want 2", total)
			}
			seen := map[string]bool{}
			for _, persona := range personas {
				seen[persona.GetID()] = true
			}
			for id, want := range tc.wantPersonas {
				if seen[id] != want {
					t.Errorf("persona %s visibility = %v, want %v (seen %#v)", id, seen[id], want, seen)
				}
			}

			prompts, err := st.PromptListVisible(ctx, tc.userID)
			if err != nil {
				t.Fatalf("PromptListVisible() error = %v", err)
			}
			seen = map[string]bool{}
			for _, prompt := range prompts {
				seen[prompt.GetID()] = true
			}
			for id, want := range tc.wantPrompts {
				if seen[id] != want {
					t.Errorf("prompt %s visibility = %v, want %v (seen %#v)", id, seen[id], want, seen)
				}
			}

			visible, err := st.PromptFindVisibleByID(ctx, tc.visiblePrompt, tc.userID)
			if err != nil {
				t.Fatalf("PromptFindVisibleByID visible error = %v", err)
			}
			if visible == nil {
				t.Errorf("expected prompt %s to be visible", tc.visiblePrompt)
			}
			hidden, err := st.PromptFindVisibleByID(ctx, tc.hiddenPrompt, tc.userID)
			if err != nil {
				t.Fatalf("PromptFindVisibleByID hidden error = %v", err)
			}
			if hidden != nil {
				t.Errorf("expected prompt %s to be hidden", tc.hiddenPrompt)
			}
		})
	}
}

func TestOwnedGlobalVisible(t *testing.T) {
	tests := []struct {
		name     string
		ownerID  string
		global   bool
		userID   string
		expected bool
	}{
		{name: "global visible without owner match", ownerID: "admin", global: true, userID: "user", expected: true},
		{name: "owner visible", ownerID: "user", global: false, userID: "user", expected: true},
		{name: "cross user hidden", ownerID: "other", global: false, userID: "user", expected: false},
		{name: "blank owner hidden", ownerID: "", global: false, userID: "user", expected: false},
		{name: "blank user cannot own", ownerID: "user", global: false, userID: "", expected: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := OwnedGlobalVisible(tc.ownerID, tc.global, tc.userID); got != tc.expected {
				t.Errorf("OwnedGlobalVisible() = %v, want %v", got, tc.expected)
			}
		})
	}
}
