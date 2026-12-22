package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/MikeBiancalana/reckon/internal/node"
)

func TestNoteEdit_InvalidListValuesFailBeforeAnyMutation(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "tag newline", args: []string{"edit", "note", "--tag", "bad\nvalue"}, wantErr: "single line"},
		{name: "alias carriage return", args: []string{"edit", "note", "--alias", "bad\rvalue"}, wantErr: "single line"},
		{name: "tag comma", args: []string{"edit", "note", "--tag", "bad,value"}, wantErr: "flow-list delimiters"},
		{name: "alias brackets", args: []string{"edit", "note", "--alias", "bad[value]"}, wantErr: "flow-list delimiters"},
		{name: "tag braces", args: []string{"edit", "note", "--tag", "bad{value}"}, wantErr: "flow-list delimiters"},
		{name: "alias quote", args: []string{"edit", "note", "--alias", `bad"value`}, wantErr: "flow-list delimiters"},
		{name: "earlier title does not partially write", args: []string{"edit", "note", "--title", "Changed", "--tag", "bad,value"}, wantErr: "flow-list delimiters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vault, _ := setupQueryVault(t)
			t.Cleanup(resetCLIFlags)
			path := filepath.Join(vault, "notes", "note.md")
			src := "---\n" +
				"id: " + node.Mint() + "\n" +
				"type: note\n" +
				"title: Original\n" +
				"tags: [keep]\n" +
				"aliases: [note, keep-alias]\n" +
				"x-custom: keep-me\n" +
				"---\nBody\n"
			mustWriteFile(t, path, src)

			_, stderr, err := runNote(t, vault, tt.args...)
			if err == nil {
				t.Fatal("expected invalid list value to fail, got nil")
			}
			if combined := err.Error() + stderr; !strings.Contains(combined, tt.wantErr) {
				t.Errorf("error missing %q: %q", tt.wantErr, combined)
			}
			if got := mustReadFile(t, path); got != src {
				t.Errorf("rejected edit changed file\n--- before ---\n%q\n--- after ---\n%q", src, got)
			}
		})
	}
}

func TestNoteEdit_EmptyTagValueStillClearsIntentionally(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	path := filepath.Join(vault, "notes", "note.md")
	mustWriteFile(t, path, "---\n"+
		"id: "+node.Mint()+"\n"+
		"type: note\n"+
		"title: Original\n"+
		"tags: [keep]\n"+
		"---\nBody\n")

	_, stderr, err := runNote(t, vault, "edit", "note", "--tag", "", "--json")
	if err != nil {
		t.Fatalf("rk note edit --tag '': %v\nstderr: %s", err, stderr)
	}
	n, err := node.Parse([]byte(mustReadFile(t, path)))
	if err != nil {
		t.Fatalf("parse edited note: %v", err)
	}
	if _, exists := n.Props["tags"]; exists {
		t.Errorf("tags = %+v, want intentionally cleared", n.Props)
	}
}
