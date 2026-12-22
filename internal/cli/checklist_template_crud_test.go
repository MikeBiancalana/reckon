package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MikeBiancalana/reckon/internal/checklist"
)

func TestChecklistAdd_AndDeprecatedCreateAlias(t *testing.T) {
	setupChecklistEnv(t)

	out, stderr, err := runChecklist(t, "add", "foo", "--item", "a", "--json")
	if err != nil {
		t.Fatalf("checklist add: %v\nstderr: %s", err, stderr)
	}
	var added checklist.Template
	mustDecodeJSON(t, out, &added)
	if added.Name != "foo" || len(added.Items) != 1 {
		t.Errorf("added = %+v", added)
	}
	resetCLIFlags()

	out, stderr, err = runChecklist(t, "create", "bar", "--item", "b", "--json")
	if err != nil {
		t.Fatalf("deprecated checklist create: %v\nstderr: %s", err, stderr)
	}
	var legacy checklist.Template
	mustDecodeJSON(t, out, &legacy)
	if legacy.Name != "bar" {
		t.Errorf("legacy Name = %q, want bar", legacy.Name)
	}
	if !strings.Contains(strings.ToLower(stderr), "deprecated") || !strings.Contains(stderr, "add") {
		t.Errorf("deprecation warning = %q, want deprecated + add", stderr)
	}
	resetCLIFlags()

	help, stderr, err := runChecklist(t, "--help")
	if err != nil {
		t.Fatalf("checklist --help: %v\nstderr: %s", err, stderr)
	}
	for _, verb := range []string{"add", "list", "show", "edit", "delete", "start", "check", "status", "reset", "abandon", "run"} {
		if !strings.Contains(help, verb) {
			t.Errorf("help missing %q: %q", verb, help)
		}
	}
	if strings.Contains(help, "create <name>") {
		t.Errorf("deprecated create appeared in help: %q", help)
	}
}

func TestChecklistShow_TemplateDetailsByNameAndID(t *testing.T) {
	setupChecklistEnv(t)
	out, stderr, err := runChecklist(t, "add", "foo", "--item", "a", "--item", "b", "--json")
	if err != nil {
		t.Fatalf("checklist add: %v\nstderr: %s", err, stderr)
	}
	var added checklist.Template
	mustDecodeJSON(t, out, &added)
	resetCLIFlags()

	out, stderr, err = runChecklist(t, "show", "foo", "--json")
	if err != nil {
		t.Fatalf("checklist show: %v\nstderr: %s", err, stderr)
	}
	var shown checklist.Template
	mustDecodeJSON(t, out, &shown)
	if shown.ID != added.ID || shown.Name != "foo" || len(shown.Items) != 2 || shown.Items[1].Text != "b" {
		t.Errorf("shown = %+v", shown)
	}
	resetCLIFlags()

	out, stderr, err = runChecklist(t, "show", added.ID, "--ndjson", "--quiet")
	if err != nil {
		t.Fatalf("checklist show by ID: %v\nstderr: %s", err, stderr)
	}
	mustDecodeJSON(t, out, &shown)
	if shown.ID != added.ID {
		t.Errorf("show by ID = %+v, want %s", shown, added.ID)
	}
	resetCLIFlags()

	out, stderr, err = runChecklist(t, "show", "foo", "--quiet")
	if err != nil {
		t.Fatalf("checklist show pretty --quiet: %v\nstderr: %s", err, stderr)
	}
	for _, want := range []string{"foo", "items: 2", "0. a", "1. b"} {
		if !strings.Contains(out, want) {
			t.Errorf("pretty show missing %q: %q", want, out)
		}
	}
	resetCLIFlags()
	if _, _, err := runChecklist(t, "show", "missing"); err == nil {
		t.Error("expected not-found error for show missing")
	}
}

func TestChecklistEdit_RenameReplaceItemsAndPreserveRunSnapshot(t *testing.T) {
	setupChecklistEnv(t)
	out, stderr, err := runChecklist(t, "add", "old", "--item", "a", "--item", "b", "--json")
	if err != nil {
		t.Fatalf("checklist add: %v\nstderr: %s", err, stderr)
	}
	var added checklist.Template
	mustDecodeJSON(t, out, &added)
	resetCLIFlags()
	if _, stderr, err := runChecklist(t, "start", "old", "--json"); err != nil {
		t.Fatalf("checklist start: %v\nstderr: %s", err, stderr)
	}
	resetCLIFlags()

	out, stderr, err = runChecklist(t, "edit", "old", "--name", "new", "--item", "x", "--item", "y", "--item", "z", "--json")
	if err != nil {
		t.Fatalf("checklist edit: %v\nstderr: %s", err, stderr)
	}
	var updated checklist.Template
	mustDecodeJSON(t, out, &updated)
	if updated.ID != added.ID || updated.Name != "new" || len(updated.Items) != 3 {
		t.Errorf("updated = %+v", updated)
	}
	for i, want := range []string{"x", "y", "z"} {
		if updated.Items[i].Position != i || updated.Items[i].Text != want {
			t.Errorf("Items[%d] = %+v, want %q at %d", i, updated.Items[i], want, i)
		}
	}
	resetCLIFlags()
	if _, _, err := runChecklist(t, "show", "old"); err == nil {
		t.Error("old template name still resolves after rename")
	}
	resetCLIFlags()

	svc, db, err := openChecklistService()
	if err != nil {
		t.Fatalf("openChecklistService: %v", err)
	}
	defer db.Close()
	run, err := svc.GetActiveRun("new")
	if err != nil {
		t.Fatalf("GetActiveRun(new): %v", err)
	}
	if run.TemplateName != "old" || len(run.Items) != 2 || run.Items[0].Text != "a" {
		t.Errorf("historical run was rewritten: %+v", run)
	}
}

func TestChecklistEdit_ItemsFileAndValidation(t *testing.T) {
	setupChecklistEnv(t)
	if _, stderr, err := runChecklist(t, "add", "foo", "--item", "original", "--json"); err != nil {
		t.Fatalf("checklist add: %v\nstderr: %s", err, stderr)
	}
	resetCLIFlags()

	dir := t.TempDir()
	itemsPath := filepath.Join(dir, "items.txt")
	if err := os.WriteFile(itemsPath, []byte("first\nsecond\n"), 0o644); err != nil {
		t.Fatalf("write items file: %v", err)
	}
	out, stderr, err := runChecklist(t, "edit", "foo", "--items-file", itemsPath, "--json")
	if err != nil {
		t.Fatalf("checklist edit --items-file: %v\nstderr: %s", err, stderr)
	}
	var updated checklist.Template
	mustDecodeJSON(t, out, &updated)
	if len(updated.Items) != 2 || updated.Items[0].Text != "first" || updated.Items[1].Text != "second" {
		t.Errorf("updated.Items = %+v", updated.Items)
	}
	resetCLIFlags()

	emptyPath := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(emptyPath, []byte("\n \n"), 0o644); err != nil {
		t.Fatalf("write empty items file: %v", err)
	}
	for _, args := range [][]string{
		{"edit", "foo"},
		{"edit", "foo", "--item", "x", "--items-file", itemsPath},
		{"edit", "foo", "--items-file", emptyPath},
		{"edit", "foo", "--name", " "},
		{"edit", "missing", "--name", "new"},
	} {
		resetCLIFlags()
		if _, _, err := runChecklist(t, args...); err == nil {
			t.Errorf("rk checklist %v: expected an error, got nil", args)
		}
	}
}

func TestChecklistDelete_CascadesRunsAndRespectsQuiet(t *testing.T) {
	setupChecklistEnv(t)
	out, stderr, err := runChecklist(t, "add", "foo", "--item", "a", "--json")
	if err != nil {
		t.Fatalf("checklist add: %v\nstderr: %s", err, stderr)
	}
	var added checklist.Template
	mustDecodeJSON(t, out, &added)
	resetCLIFlags()
	if _, stderr, err := runChecklist(t, "start", "foo"); err != nil {
		t.Fatalf("checklist start: %v\nstderr: %s", err, stderr)
	}
	resetCLIFlags()

	out, stderr, err = runChecklist(t, "delete", "foo", "--json")
	if err != nil {
		t.Fatalf("checklist delete: %v\nstderr: %s", err, stderr)
	}
	var deleted checklistDeleteResult
	mustDecodeJSON(t, out, &deleted)
	if deleted.ID != added.ID || deleted.Name != "foo" {
		t.Errorf("deleted = %+v", deleted)
	}
	resetCLIFlags()
	if _, _, err := runChecklist(t, "show", "foo"); err == nil {
		t.Error("deleted template still resolves")
	}

	svc, db, err := openChecklistService()
	if err != nil {
		t.Fatalf("openChecklistService: %v", err)
	}
	runs, err := svc.ListRuns(true)
	db.Close()
	if err != nil {
		t.Fatalf("ListRuns: %v", err)
	}
	if len(runs) != 0 {
		t.Errorf("runs remain after template delete: %+v", runs)
	}
	resetCLIFlags()

	if _, stderr, err := runChecklist(t, "add", "bar", "--item", "b"); err != nil {
		t.Fatalf("checklist add bar: %v\nstderr: %s", err, stderr)
	}
	resetCLIFlags()
	out, stderr, err = runChecklist(t, "delete", "bar", "--quiet")
	if err != nil {
		t.Fatalf("checklist delete --quiet: %v\nstderr: %s", err, stderr)
	}
	if out != "" {
		t.Errorf("quiet delete output = %q, want empty", out)
	}
	resetCLIFlags()
	if _, _, err := runChecklist(t, "delete", "missing"); err == nil {
		t.Error("expected not-found error for delete missing")
	}
}
