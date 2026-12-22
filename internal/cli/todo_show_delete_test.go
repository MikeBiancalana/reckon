package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MikeBiancalana/reckon/internal/config"
	"github.com/MikeBiancalana/reckon/internal/index"
	"github.com/MikeBiancalana/reckon/internal/node"
)

func TestTodoShow_DurableFullDetails(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)

	dependencyID := node.Mint()
	writeTestNode(t, vault, "todos/"+dependencyID+".md", dependencyID, "todo", "Dependency", "state: open")
	id := node.Mint()
	writeTestNode(t, vault, "todos/"+id+".md", id, "todo", "Ship v1\n\nFull body detail",
		"state: open",
		"scheduled: 2026-12-23",
		"deadline: 2026-12-24",
		"priority: A",
		"repeat: +1d",
		"aliases: [ship-it]",
		"custom: retained",
		`depends-on: "[[`+dependencyID+`]]"`,
	)

	out, stderr, err := runTodo(t, vault, "show", "ship-it", "--json")
	if err != nil {
		t.Fatalf("rk todo show: %v\nstderr: %s", err, stderr)
	}
	var res todoShowResult
	mustDecodeJSON(t, out, &res)
	if res.Kind != "durable" || res.ID != id || res.Ref != "ship-it" {
		t.Errorf("identity = %+v, want durable %s via ship-it", res, id)
	}
	if res.Path != "todos/"+id+".md" || res.State != "open" || res.Title != "Ship v1" {
		t.Errorf("path/state/title = %q/%q/%q", res.Path, res.State, res.Title)
	}
	if res.Scheduled != "2026-12-23" || res.Deadline != "2026-12-24" || res.Priority != "A" || res.Repeat != "+1d" {
		t.Errorf("metadata = %+v", res)
	}
	if res.Depends != dependencyID || res.Props["custom"] != "retained" {
		t.Errorf("depends/props = %q/%+v", res.Depends, res.Props)
	}
	if !strings.Contains(res.Body, "Full body detail") {
		t.Errorf("Body = %q, want full multi-line body", res.Body)
	}

	resetCLIFlags()
	pretty, stderr, err := runTodo(t, vault, "show", id)
	if err != nil {
		t.Fatalf("rk todo show pretty: %v\nstderr: %s", err, stderr)
	}
	for _, want := range []string{"Full body detail", "priority: A", "depends: " + dependencyID, "aliases: ship-it"} {
		if !strings.Contains(pretty, want) {
			t.Errorf("pretty output missing %q: %q", want, pretty)
		}
	}
}

func TestTodoShow_EphemeralAndQuietQuery(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	writeEphemeralContainer(t, vault, node.Mint(),
		checklistLine(false, "first item"),
		checklistLine(true, "second item"),
	)

	out, stderr, err := runTodo(t, vault, "show", "2", "--ephemeral", "--ndjson")
	if err != nil {
		t.Fatalf("rk todo show --ephemeral: %v\nstderr: %s", err, stderr)
	}
	var res todoShowResult
	mustDecodeJSON(t, out, &res)
	if res.Kind != "ephemeral" || res.Line != 2 || res.Body != "second item" {
		t.Errorf("result = %+v, want ephemeral line 2", res)
	}
	if res.Checked == nil || !*res.Checked {
		t.Errorf("Checked = %v, want true", res.Checked)
	}

	resetCLIFlags()
	out, stderr, err = runTodo(t, vault, "show", "1", "--ephemeral", "--quiet")
	if err != nil {
		t.Fatalf("rk todo show --quiet: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(out, "first item") {
		t.Errorf("query output suppressed by --quiet: %q", out)
	}
}

func TestTodoDelete_DurableByAlias(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)

	id := node.Mint()
	otherID := node.Mint()
	writeTestNode(t, vault, "todos/"+id+".md", id, "todo", "Delete me", "state: open", "aliases: [delete-me]")
	writeTestNode(t, vault, "todos/"+otherID+".md", otherID, "todo", "Keep me", "state: open")

	out, stderr, err := runTodo(t, vault, "delete", "delete-me", "--json")
	if err != nil {
		t.Fatalf("rk todo delete: %v\nstderr: %s", err, stderr)
	}
	var res todoDeleteResult
	mustDecodeJSON(t, out, &res)
	if res.Kind != "durable" || res.ID != id || res.Path != "todos/"+id+".md" {
		t.Errorf("result = %+v", res)
	}
	if _, err := os.Stat(filepath.Join(vault, "todos", id+".md")); !os.IsNotExist(err) {
		t.Errorf("deleted todo still exists, stat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(vault, "todos", otherID+".md")); err != nil {
		t.Errorf("sibling todo was affected: %v", err)
	}
}

func TestTodoDelete_EphemeralPreservesSiblingBytes(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	path := writeEphemeralContainer(t, vault, node.Mint(),
		checklistLine(false, "first item"),
		checklistLine(false, "second item"),
		checklistLine(true, "third item"),
	)
	before := mustReadFile(t, path)

	out, stderr, err := runTodo(t, vault, "delete", "2", "--ephemeral", "--json")
	if err != nil {
		t.Fatalf("rk todo delete --ephemeral: %v\nstderr: %s", err, stderr)
	}
	var res todoDeleteResult
	mustDecodeJSON(t, out, &res)
	if res.Kind != "ephemeral" || res.Line != 2 || res.Path != "todos/inbox.md" {
		t.Errorf("result = %+v", res)
	}
	want := strings.Replace(before, "- [ ] second item\n", "", 1)
	if got := mustReadFile(t, path); got != want {
		t.Errorf("inbox bytes changed beyond target line\n--- want ---\n%q\n--- got ---\n%q", want, got)
	}
}

func TestTodoDelete_QuietAndNotFound(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	id := node.Mint()
	writeTestNode(t, vault, "todos/"+id+".md", id, "todo", "Delete quietly", "state: open")

	out, stderr, err := runTodo(t, vault, "delete", id, "--quiet")
	if err != nil {
		t.Fatalf("rk todo delete --quiet: %v\nstderr: %s", err, stderr)
	}
	if out != "" {
		t.Errorf("quiet mutation output = %q, want empty", out)
	}
	resetCLIFlags()

	for _, args := range [][]string{
		{"show", "missing"},
		{"delete", "missing"},
		{"show", "0", "--ephemeral"},
		{"delete", "99", "--ephemeral"},
	} {
		resetCLIFlags()
		if _, _, err := runTodo(t, vault, args...); err == nil {
			t.Errorf("rk todo %v: expected an error, got nil", args)
		}
	}
}

func TestTodoDelete_DurableReconcilesExistingIndex(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	id := node.Mint()
	writeTestNode(t, vault, "todos/"+id+".md", id, "todo", "Delete and reindex", "state: open")
	buildIndex(t, vault)

	if _, stderr, err := runTodo(t, vault, "delete", id, "--json"); err != nil {
		t.Fatalf("rk todo delete: %v\nstderr: %s", err, stderr)
	}
	cfg, err := config.LoadWithOverrides(vault, "")
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	ix, err := index.Open(cfg)
	if err != nil {
		t.Fatalf("open existing index: %v", err)
	}
	defer ix.Close()
	// Deliberately do not call Reconcile: delete must already have refreshed
	// the index that existed before the command ran.
	var count int
	if err := ix.DB().QueryRow("SELECT COUNT(*) FROM nodes WHERE id = ?", id).Scan(&count); err != nil {
		t.Fatalf("query index after delete: %v", err)
	}
	if count != 0 {
		t.Errorf("deleted todo still has %d index rows, want 0", count)
	}
}

func TestRemoveChecklistLine_LastUnterminatedLine(t *testing.T) {
	raw := []byte("# Inbox\n\n- [ ] one\n- [ ] two")
	got, ok, err := removeChecklistLine(raw, 2)
	if err != nil {
		t.Fatalf("removeChecklistLine: %v", err)
	}
	if !ok {
		t.Fatal("removeChecklistLine reported not found")
	}
	want := "# Inbox\n\n- [ ] one"
	if string(got) != want {
		t.Errorf("removeChecklistLine = %q, want %q", got, want)
	}
}
