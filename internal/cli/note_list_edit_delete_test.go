package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MikeBiancalana/reckon/internal/node"
)

func TestNoteAdd_AndDeprecatedCreateAlias(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)

	out, stderr, err := runNote(t, vault, "add", "New Note", "--json")
	if err != nil {
		t.Fatalf("rk note add: %v\nstderr: %s", err, stderr)
	}
	var added noteAddResult
	mustDecodeJSON(t, out, &added)
	if added.Path != "notes/new-note.md" {
		t.Errorf("Path = %q, want notes/new-note.md", added.Path)
	}
	resetCLIFlags()

	out, stderr, err = runNote(t, vault, "create", "Legacy Note", "--json")
	if err != nil {
		t.Fatalf("deprecated rk note create: %v\nstderr: %s", err, stderr)
	}
	var legacy noteAddResult
	mustDecodeJSON(t, out, &legacy)
	if !strings.Contains(strings.ToLower(stderr), "deprecated") || !strings.Contains(stderr, "add") {
		t.Errorf("deprecation warning = %q, want deprecated + add", stderr)
	}
	if _, err := os.Stat(filepath.Join(vault, legacy.Path)); err != nil {
		t.Errorf("deprecated alias did not create note: %v", err)
	}
	resetCLIFlags()

	help, stderr, err := runNote(t, vault, "--help")
	if err != nil {
		t.Fatalf("rk note --help: %v\nstderr: %s", err, stderr)
	}
	for _, verb := range []string{"add", "list", "show", "edit", "delete", "rename", "index"} {
		if !strings.Contains(help, verb) {
			t.Errorf("help missing %q: %q", verb, help)
		}
	}
	if strings.Contains(help, "create <title>") {
		t.Errorf("deprecated create appeared in help: %q", help)
	}
}

func TestNoteList_AllNotesSortedAndIndexExcluded(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)

	if _, stderr, err := runNote(t, vault, "add", "Zeta", "--json"); err != nil {
		t.Fatalf("add Zeta: %v\nstderr: %s", err, stderr)
	}
	resetCLIFlags()
	if _, stderr, err := runNote(t, vault, "add", "Alpha", "--dir", "sub", "--description", "First", "--stage", "seedling", "--tag", "one", "--json"); err != nil {
		t.Fatalf("add Alpha: %v\nstderr: %s", err, stderr)
	}
	resetCLIFlags()
	mustWriteFile(t, filepath.Join(vault, "notes", "index.md"), noteIndexMarker+"\n\n# Notes Index\n")

	out, stderr, err := runNote(t, vault, "list", "--json")
	if err != nil {
		t.Fatalf("rk note list: %v\nstderr: %s", err, stderr)
	}
	var res noteListResult
	mustDecodeJSON(t, out, &res)
	if len(res.Items) != 2 {
		t.Fatalf("Items = %+v, want 2 (generated index excluded)", res.Items)
	}
	if res.Items[0].Path != "notes/sub/alpha.md" || res.Items[1].Path != "notes/zeta.md" {
		t.Errorf("paths not sorted: %+v", res.Items)
	}
	alpha := res.Items[0]
	if alpha.Title != "Alpha" || alpha.Description != "First" || alpha.Stage != "seedling" || alpha.Tags != "[one]" || alpha.Slug != "alpha" {
		t.Errorf("Alpha metadata = %+v", alpha)
	}
}

func TestNoteList_Empty(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	out, stderr, err := runNote(t, vault, "list", "--json")
	if err != nil {
		t.Fatalf("rk note list: %v\nstderr: %s", err, stderr)
	}
	if strings.TrimSpace(out) != `{"items":[]}` {
		t.Errorf("empty JSON = %q, want {\"items\":[]}", out)
	}
}

func TestNoteEdit_FieldsBodyAndBytePreservation(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	id := node.Mint()
	path := filepath.Join(vault, "notes", "old-slug.md")
	src := "---\n" +
		"id: " + id + "\n" +
		"type: note\n" +
		"title: Old Title\n" +
		"description: old description\n" +
		"stage: seedling\n" +
		"tags: [old]\n" +
		"aliases: [old-slug, old-alias]\n" +
		"x-custom: keep-me\n" +
		"---\n" +
		"Old body\n"
	mustWriteFile(t, path, src)

	out, stderr, err := runNote(t, vault, "edit", "old-slug",
		"--title", "New Title",
		"--description", "",
		"--stage", "evergreen",
		"--tag", "new-one", "--tag", "new-two",
		"--alias", "new-slug", "--alias", "other",
		"--body", "New body\n\nDetails",
		"--author", "alice",
		"--json",
	)
	if err != nil {
		t.Fatalf("rk note edit: %v\nstderr: %s", err, stderr)
	}
	var res noteEditResult
	mustDecodeJSON(t, out, &res)
	wantChanged := []string{"title", "description", "stage", "tags", "aliases", "body", "author"}
	if strings.Join(res.Changed, ",") != strings.Join(wantChanged, ",") {
		t.Errorf("Changed = %v, want %v", res.Changed, wantChanged)
	}
	if res.Path != "notes/old-slug.md" || res.Title != "New Title" || res.Stage != "evergreen" || res.Body != "New body\n\nDetails\n" {
		t.Errorf("result = %+v", res)
	}
	if res.Tags != "[new-one, new-two]" || res.Author != "alice" {
		t.Errorf("result tags/author = %q/%q, want [new-one, new-two]/alice", res.Tags, res.Author)
	}

	raw := mustReadFile(t, path)
	n, err := node.Parse([]byte(raw))
	if err != nil {
		t.Fatalf("parse edited note: %v", err)
	}
	if n.Props["title"] != "New Title" || n.Props["stage"] != "evergreen" || n.Props["tags"] != "[new-one, new-two]" {
		t.Errorf("Props = %+v", n.Props)
	}
	if _, exists := n.Props["description"]; exists {
		t.Errorf("description was not cleared: %+v", n.Props)
	}
	if !strings.Contains(raw, "x-custom: keep-me\n") {
		t.Errorf("unknown frontmatter was not preserved: %q", raw)
	}
	if strings.Join(n.Aliases, ",") != "new-slug,other" || n.Author != "alice" {
		t.Errorf("Aliases/Author = %v/%q", n.Aliases, n.Author)
	}
	if n.Body != "New body\n\nDetails\n" {
		t.Errorf("Body = %q", n.Body)
	}
}

func TestNoteEdit_RejectsNoChangesAndInvalidStageWithoutWriting(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	id := node.Mint()
	path := filepath.Join(vault, "notes", "note.md")
	src := "---\nid: " + id + "\ntype: note\ntitle: Original\nstage: seedling\n---\nBody\n"
	mustWriteFile(t, path, src)

	if _, _, err := runNote(t, vault, "edit", "note"); err == nil {
		t.Fatal("expected no-change error, got nil")
	}
	resetCLIFlags()
	if _, _, err := runNote(t, vault, "edit", "note", "--stage", "mature"); err == nil {
		t.Fatal("expected invalid-stage error, got nil")
	}
	if got := mustReadFile(t, path); got != src {
		t.Errorf("rejected edit changed file\n--- want ---\n%q\n--- got ---\n%q", src, got)
	}
}

func TestNoteDelete_BySlugAndQuiet(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	for _, title := range []string{"Delete Me", "Keep Me"} {
		if _, stderr, err := runNote(t, vault, "add", title, "--json"); err != nil {
			t.Fatalf("add %s: %v\nstderr: %s", title, err, stderr)
		}
		resetCLIFlags()
	}

	out, stderr, err := runNote(t, vault, "delete", "delete-me", "--json")
	if err != nil {
		t.Fatalf("rk note delete: %v\nstderr: %s", err, stderr)
	}
	var res noteDeleteResult
	mustDecodeJSON(t, out, &res)
	if res.Path != "notes/delete-me.md" || res.Title != "Delete Me" {
		t.Errorf("result = %+v", res)
	}
	if _, err := os.Stat(filepath.Join(vault, "notes", "delete-me.md")); !os.IsNotExist(err) {
		t.Errorf("deleted note still exists, stat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(vault, "notes", "keep-me.md")); err != nil {
		t.Errorf("sibling note affected: %v", err)
	}
	resetCLIFlags()

	out, stderr, err = runNote(t, vault, "delete", "keep-me", "--quiet")
	if err != nil {
		t.Fatalf("rk note delete --quiet: %v\nstderr: %s", err, stderr)
	}
	if out != "" {
		t.Errorf("quiet delete output = %q, want empty", out)
	}
}

func TestNoteEditDelete_RejectEmptyAndMissingRefs(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	mustWriteFile(t, filepath.Join(vault, "notes", "idless.md"), idlessNoteSrc)

	for _, args := range [][]string{
		{"edit", "", "--title", "New"},
		{"delete", "  "},
		{"edit", "missing", "--title", "New"},
		{"delete", "missing"},
	} {
		resetCLIFlags()
		if _, _, err := runNote(t, vault, args...); err == nil {
			t.Errorf("rk note %v: expected an error, got nil", args)
		}
	}
}
