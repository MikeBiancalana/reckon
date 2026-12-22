package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/MikeBiancalana/reckon/internal/node"
)

const ephemeralFrontmatterDecoy = "- [ ] frontmatter decoy"

func writeEphemeralFrontmatterDecoy(t *testing.T, vault string) (path, raw string) {
	t.Helper()
	raw = "---\n" +
		"id: " + node.Mint() + "\n" +
		"type: todo-ephemeral\n" +
		ephemeralFrontmatterDecoy + "\n" +
		"---\n" +
		"# Inbox\n\n" +
		"- [ ] first item\n" +
		"- [ ] second item\n"
	path = filepath.Join(vault, "todos", "inbox.md")
	mustWriteFile(t, path, raw)
	return path, raw
}

func TestTodoEphemeralMutations_IgnoreCheckboxLikeFrontmatter(t *testing.T) {
	for _, action := range []string{"done", "delete"} {
		t.Run(action, func(t *testing.T) {
			vault, _ := setupQueryVault(t)
			t.Cleanup(resetCLIFlags)
			path, before := writeEphemeralFrontmatterDecoy(t, vault)

			_, stderr, err := runTodo(t, vault, action, "1", "--ephemeral", "--json")
			if err != nil {
				t.Fatalf("rk todo %s --ephemeral: %v\nstderr: %s", action, err, stderr)
			}
			after := mustReadFile(t, path)
			bodyMarker := "# Inbox"
			beforeBody := strings.Index(before, bodyMarker)
			afterBody := strings.Index(after, bodyMarker)
			if beforeBody < 0 || afterBody < 0 || before[:beforeBody] != after[:afterBody] {
				t.Errorf("frontmatter changed during %s\n--- before ---\n%q\n--- after ---\n%q", action, before, after)
			}
			if !strings.Contains(after, ephemeralFrontmatterDecoy) {
				t.Errorf("frontmatter decoy was removed during %s: %q", action, after)
			}

			n, err := node.Parse([]byte(after))
			if err != nil {
				t.Fatalf("parse mutated inbox: %v", err)
			}
			items := splitChecklistLines(n.Body)
			switch action {
			case "done":
				if len(items) != 2 || items[0].text != "first item" || !items[0].checked || items[1].checked {
					t.Errorf("body items after done = %+v, want only first item checked", items)
				}
			case "delete":
				if len(items) != 1 || items[0].text != "second item" {
					t.Errorf("body items after delete = %+v, want only second item", items)
				}
			}
		})
	}
}
