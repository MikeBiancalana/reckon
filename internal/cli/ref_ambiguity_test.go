package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MikeBiancalana/reckon/internal/node"
)

func TestNoteCommands_RejectAmbiguousAliasWithoutMutating(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "show", args: []string{"show", "shared"}},
		{name: "edit", args: []string{"edit", "shared", "--title", "Changed"}},
		{name: "delete", args: []string{"delete", "shared"}},
		{name: "rename", args: []string{"rename", "shared", "Changed"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vault, _ := setupQueryVault(t)
			t.Cleanup(resetCLIFlags)
			pathA := filepath.Join(vault, "notes", "a.md")
			pathB := filepath.Join(vault, "notes", "b.md")
			writeTestNode(t, vault, "notes/a.md", node.Mint(), "note", "A", "title: A", "aliases: [shared]")
			writeTestNode(t, vault, "notes/b.md", node.Mint(), "note", "B", "title: B", "aliases: [shared]")
			beforeA := mustReadFile(t, pathA)
			beforeB := mustReadFile(t, pathB)

			_, stderr, err := runNote(t, vault, tt.args...)
			if err == nil {
				t.Fatal("expected ambiguous-ref error, got nil")
			}
			combined := err.Error() + stderr
			for _, want := range []string{"ambiguous", "notes/a.md", "notes/b.md"} {
				if !strings.Contains(combined, want) {
					t.Errorf("error missing %q: %q", want, combined)
				}
			}
			if got := mustReadFile(t, pathA); got != beforeA {
				t.Errorf("first candidate mutated\n--- before ---\n%q\n--- after ---\n%q", beforeA, got)
			}
			if got := mustReadFile(t, pathB); got != beforeB {
				t.Errorf("second candidate mutated\n--- before ---\n%q\n--- after ---\n%q", beforeB, got)
			}
		})
	}
}

func TestTodoCommands_RejectAmbiguousAliasWithoutMutating(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "show", args: []string{"show", "shared"}},
		{name: "edit", args: []string{"edit", "shared", "--deadline", "2026-12-30"}},
		{name: "delete", args: []string{"delete", "shared"}},
		{name: "done", args: []string{"done", "shared"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vault, _ := setupQueryVault(t)
			t.Cleanup(resetCLIFlags)
			pathA := filepath.Join(vault, "todos", "a.md")
			pathB := filepath.Join(vault, "todos", "b.md")
			writeTestNode(t, vault, "todos/a.md", node.Mint(), "todo", "A", "state: open", "aliases: [shared]")
			writeTestNode(t, vault, "todos/b.md", node.Mint(), "todo", "B", "state: open", "aliases: [shared]")
			beforeA := mustReadFile(t, pathA)
			beforeB := mustReadFile(t, pathB)

			_, stderr, err := runTodo(t, vault, tt.args...)
			if err == nil {
				t.Fatal("expected ambiguous-ref error, got nil")
			}
			combined := err.Error() + stderr
			for _, want := range []string{"ambiguous", "todos/a.md", "todos/b.md"} {
				if !strings.Contains(combined, want) {
					t.Errorf("error missing %q: %q", want, combined)
				}
			}
			if got := mustReadFile(t, pathA); got != beforeA {
				t.Errorf("first candidate mutated\n--- before ---\n%q\n--- after ---\n%q", beforeA, got)
			}
			if got := mustReadFile(t, pathB); got != beforeB {
				t.Errorf("second candidate mutated\n--- before ---\n%q\n--- after ---\n%q", beforeB, got)
			}
		})
	}
}

func TestRefResolvers_RejectDuplicateULIDs(t *testing.T) {
	t.Run("note", func(t *testing.T) {
		vault, _ := setupQueryVault(t)
		id := node.Mint()
		writeTestNode(t, vault, "notes/a.md", id, "note", "A", "title: A")
		writeTestNode(t, vault, "notes/b.md", id, "note", "B", "title: B")
		n, _, err := findNoteByRefOrAlias(filepath.Join(vault, "notes"), id)
		if err == nil || n != nil {
			t.Fatalf("duplicate ULID resolved n=%v err=%v, want ambiguity", n, err)
		}
		for _, want := range []string{"ambiguous", "notes/a.md", "notes/b.md"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error missing %q: %v", want, err)
			}
		}
	})

	t.Run("todo", func(t *testing.T) {
		vault, _ := setupQueryVault(t)
		id := node.Mint()
		writeTestNode(t, vault, "todos/a.md", id, "todo", "A", "state: open")
		writeTestNode(t, vault, "todos/b.md", id, "todo", "B", "state: open")
		n, _, err := resolveDurableTodoRef("todo delete", vault, id)
		if err == nil || n != nil {
			t.Fatalf("duplicate ULID resolved n=%v err=%v, want ambiguity", n, err)
		}
		for _, want := range []string{"ambiguous", "todos/a.md", "todos/b.md"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error missing %q: %v", want, err)
			}
		}
	})
}

func TestNoteShow_ResolvesFilenameSlugWithoutAlias(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	id := node.Mint()
	writeTestNode(t, vault, "notes/plain-slug.md", id, "note", "Body", "title: Plain Slug")

	out, stderr, err := runNote(t, vault, "show", "plain-slug", "--json")
	if err != nil {
		t.Fatalf("rk note show by filename slug: %v\nstderr: %s", err, stderr)
	}
	var res noteShowResult
	mustDecodeJSON(t, out, &res)
	if res.ID != id || res.Path != "notes/plain-slug.md" || res.Title != "Plain Slug" {
		t.Errorf("show result = %+v", res)
	}
}

func TestNoteResolver_AmbiguityIncludesBrokenAndCRLFStemCandidates(t *testing.T) {
	for _, kind := range []string{"crlf", "malformed", "unreadable"} {
		t.Run(kind, func(t *testing.T) {
			vault, _ := setupQueryVault(t)
			sharedPath := filepath.Join(vault, "notes", "shared.md")
			switch kind {
			case "crlf":
				mustWriteFile(t, sharedPath, "---\r\nid: "+node.Mint()+"\r\ntype: note\r\ntitle: Shared\r\n---\r\nBody\r\n")
			case "malformed":
				mustWriteFile(t, sharedPath, "<<<<<<< conflict\n")
			case "unreadable":
				mustMkdirAll(t, filepath.Dir(sharedPath))
				if err := os.Symlink(filepath.Join(vault, "missing.md"), sharedPath); err != nil {
					t.Fatalf("create broken symlink: %v", err)
				}
			}
			writeTestNode(t, vault, "notes/other.md", node.Mint(), "note", "Other", "title: Other", "aliases: [shared]")

			n, _, err := findNoteByRefOrAlias(filepath.Join(vault, "notes"), "shared")
			if err == nil || n != nil {
				t.Fatalf("broken slug candidate was ignored: n=%v err=%v", n, err)
			}
			for _, want := range []string{"ambiguous", "notes/shared.md", "notes/other.md"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error missing %q: %v", want, err)
				}
			}
		})
	}
}

func TestTodoResolver_AmbiguityIncludesBrokenStemCandidates(t *testing.T) {
	for _, kind := range []string{"malformed", "unreadable"} {
		t.Run(kind, func(t *testing.T) {
			vault, _ := setupQueryVault(t)
			sharedPath := filepath.Join(vault, "todos", "shared.md")
			switch kind {
			case "malformed":
				mustWriteFile(t, sharedPath, "<<<<<<< conflict\n")
			case "unreadable":
				mustMkdirAll(t, filepath.Dir(sharedPath))
				if err := os.Symlink(filepath.Join(vault, "missing.md"), sharedPath); err != nil {
					t.Fatalf("create broken symlink: %v", err)
				}
			}
			writeTestNode(t, vault, "todos/other.md", node.Mint(), "todo", "Other", "state: open", "aliases: [shared]")

			n, _, err := resolveDurableTodoRef("todo delete", vault, "shared")
			if err == nil || n != nil {
				t.Fatalf("broken stem candidate was ignored: n=%v err=%v", n, err)
			}
			for _, want := range []string{"ambiguous", "todos/shared.md", "todos/other.md"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error missing %q: %v", want, err)
				}
			}
		})
	}
}
