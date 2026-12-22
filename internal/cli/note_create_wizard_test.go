// Tests for `rk note add`'s wizard dispatch: noteAddWantsTUI's
// predicate logic, the wizard-result-map conversion functions
// (wizardNoteParams, normalizeNoteAddParams, buildNoteLinkRows), and
// convergence between the classic flag-driven path and the wizard path
// (both must produce the same createNote call / on-disk file).
package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/MikeBiancalana/reckon/internal/config"
)

// ─────────────────────────────────────────────────────────────────────────────
// Dispatch predicate: noteAddWantsTUI's flag-set gating.
// ─────────────────────────────────────────────────────────────────────────────

// TestNoteAddWantsTUI_TrueOnBareInteractive: bare invocation on a
// reported real TTY must route to the wizard.
func TestNoteAddWantsTUI_TrueOnBareInteractive(t *testing.T) {
	prevInteractive := isInteractive
	t.Cleanup(func() {
		isInteractive = prevInteractive
		resetNoteFlags(noteAddCmd)
	})
	isInteractive = func() bool { return true }

	if !noteAddWantsTUI(noteAddCmd, nil) {
		t.Error("noteAddWantsTUI(bare, TTY) = false, want true")
	}
}

// TestNoteAddWantsTUI_FalseWhenArgsPresent: any positional arg (the
// title) routes classic regardless of TTY.
func TestNoteAddWantsTUI_FalseWhenArgsPresent(t *testing.T) {
	prevInteractive := isInteractive
	t.Cleanup(func() { isInteractive = prevInteractive })
	isInteractive = func() bool { return true }

	if noteAddWantsTUI(noteAddCmd, []string{"My Title"}) {
		t.Error("noteAddWantsTUI(args present) = true, want false")
	}
}

// TestNoteAddWantsTUI_FalseWhenNonInteractive: a reported non-TTY routes
// classic even with zero args.
func TestNoteAddWantsTUI_FalseWhenNonInteractive(t *testing.T) {
	prevInteractive := isInteractive
	t.Cleanup(func() { isInteractive = prevInteractive })
	isInteractive = func() bool { return false }

	if noteAddWantsTUI(noteAddCmd, nil) {
		t.Error("noteAddWantsTUI(non-interactive) = true, want false")
	}
}

// TestNoteAddWantsTUI_FalseWhenInputFlagChanged: each note-add input
// flag, individually Changed, routes classic even on a reported TTY with
// zero args.
func TestNoteAddWantsTUI_FalseWhenInputFlagChanged(t *testing.T) {
	prevInteractive := isInteractive
	t.Cleanup(func() { isInteractive = prevInteractive })
	isInteractive = func() bool { return true }

	cases := []struct{ name, value string }{
		{"slug", "custom-slug"},
		{"type", "reference"},
		{"author", "ada"},
		{"stage", "seedling"},
		{"description", "a description"},
		{"dir", "sub"},
		{"tag", "foo"},
		{"alias", "alt-name"},
		{"body", "hello"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(func() { resetNoteFlags(noteAddCmd) })
			mustSetFlag(t, noteAddCmd, tc.name, tc.value)
			if noteAddWantsTUI(noteAddCmd, nil) {
				t.Errorf("noteAddWantsTUI = true with --%s Changed, want false", tc.name)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// CLI dispatch integration, at the RootCmd.Execute level.
// ─────────────────────────────────────────────────────────────────────────────

// TestNoteAdd_BareNonInteractive_NewEmptyTitleErrorNotYetReachable: bare
// invocation on a non-TTY must hit a new, non-interactivity-flavored
// "note add: title must not be empty" guard -- distinct from cobra's own
// generic arg-count message, since Args is loosened to cobra.ArbitraryArgs
// specifically so this runtime guard (not cobra) rejects the empty title.
func TestNoteAdd_BareNonInteractive_NewEmptyTitleErrorNotYetReachable(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)

	prevInteractive := isInteractive
	t.Cleanup(func() { isInteractive = prevInteractive })
	isInteractive = func() bool { return false }

	_, stderr, err := runNote(t, vault, "add")
	if err == nil {
		t.Fatal("expected an error for bare note add, got nil")
	}
	combined := err.Error() + stderr
	if !strings.Contains(combined, "title must not be empty") {
		t.Errorf("expected the empty-title guard's \"title must not be empty\" error, got: %v (stderr=%q)", err, stderr)
	}
}

// TestNoteAdd_TagFlagNoPositionalTitle_Errors: --tag with no positional
// title errors, via the new empty-title runtime guard now that cobra's own
// MinimumNArgs validator no longer rejects it first. Deliberately does not
// pin the exact message, since the enforcing mechanism changed.
func TestNoteAdd_TagFlagNoPositionalTitle_Errors(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)

	prevInteractive := isInteractive
	t.Cleanup(func() { isInteractive = prevInteractive })
	isInteractive = func() bool { return true }

	if _, _, err := runNote(t, vault, "add", "--tag", "foo"); err == nil {
		t.Fatal("expected an error for --tag with no positional title")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Pure conversion: wizardNoteParams, normalizeNoteAddParams.
// ─────────────────────────────────────────────────────────────────────────────

// TestWizardNoteParams_TitleBodyAndLinksTokens: the raw (pre-normalize)
// conversion appends one "[[slug]]" token per selected link to the body,
// alongside carrying Title through and resolving a non-empty Author.
func TestWizardNoteParams_TitleBodyAndLinksTokens(t *testing.T) {
	results := map[string]any{
		"title": "PAS Entity Model",
		"body":  "Some notes.",
		"links": []string{"oauth-flow-patterns", "second-note"},
	}

	got := wizardNoteParams(results)

	if got.Title != "PAS Entity Model" {
		t.Errorf("Title = %q, want %q", got.Title, "PAS Entity Model")
	}
	if !strings.Contains(got.Body, "Some notes.") {
		t.Errorf("Body = %q, want it to still contain the original body text", got.Body)
	}
	if !strings.Contains(got.Body, "[[oauth-flow-patterns]]") || !strings.Contains(got.Body, "[[second-note]]") {
		t.Errorf("Body = %q, want a [[slug]] token appended for each selected link", got.Body)
	}
	if got.Author == "" {
		t.Error("Author is empty, want resolveAuthor(\"\")'s non-empty result")
	}
}

// TestNormalizeNoteAddParams_SlugifiesTypeDefaultsAndBodyNewline: the
// load-bearing transforms both runNoteAddE and the wizard path share
// (slugify(title) when Slug unset, Type default "note", body
// trailing-newline normalization) must be reproduced by this shared helper.
func TestNormalizeNoteAddParams_SlugifiesTypeDefaultsAndBodyNewline(t *testing.T) {
	raw := noteAddParams{
		Title: "My Title",
		Body:  "hello",
	}

	got, err := normalizeNoteAddParams(raw)
	if err != nil {
		t.Fatalf("normalizeNoteAddParams: %v", err)
	}
	if got.Slug != "my-title" {
		t.Errorf("Slug = %q, want %q (slugify(title))", got.Slug, "my-title")
	}
	if got.Type != "note" {
		t.Errorf("Type = %q, want default %q", got.Type, "note")
	}
	if got.Body != "hello\n" {
		t.Errorf("Body = %q, want trailing-newline-normalized %q", got.Body, "hello\n")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// buildNoteLinkRows.
// ─────────────────────────────────────────────────────────────────────────────

// TestBuildNoteLinkRows_ReturnsExistingNotesWithSlugProp: the row source for
// the links MultiNotePicker step must list existing notes with
// Props["slug"] set (mirrors NotePicker's own row convention, note_v1.go's
// "SELECT id, loc FROM nodes WHERE type='note'" query).
func TestBuildNoteLinkRows_ReturnsExistingNotesWithSlugProp(t *testing.T) {
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)

	out, stderr, err := runNote(t, vault, "add", "OAuth Flow Patterns", "--json")
	if err != nil {
		t.Fatalf("seed note add: %v\nstderr: %s", err, stderr)
	}
	var seedRes noteAddResult
	mustDecodeJSON(t, out, &seedRes)
	resetCLIFlags()

	cfg, err := config.LoadWithOverrides(vault, "")
	if err != nil {
		t.Fatalf("config.LoadWithOverrides: %v", err)
	}

	rows, err := buildNoteLinkRows(cfg)
	if err != nil {
		t.Fatalf("buildNoteLinkRows: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %+v, want 1", rows)
	}
	if rows[0].Props["slug"] != "oauth-flow-patterns" {
		t.Errorf("rows[0].Props[slug] = %q, want %q", rows[0].Props["slug"], "oauth-flow-patterns")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Convergence: flag path vs. wizard-conversion-fed createNote.
// ─────────────────────────────────────────────────────────────────────────────

// TestNoteAddWizard_FileConvergence_FlagVsWizard: the classic
// flag-driven path and the wizard conversion path, given the same logical
// title/body, must produce byte-identical notes/<slug>.md files modulo the
// id:/time: lines -- proving the wizard path reuses slugify(title) and the
// trailing-newline normalization, not raw values. Carries no links.
func TestNoteAddWizard_FileConvergence_FlagVsWizard(t *testing.T) {
	// Flag path: real classic RunE, real file.
	flagVault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	out, stderr, err := runNote(t, flagVault, "add", "My Title", "--body", "some body text", "--json")
	if err != nil {
		t.Fatalf("flag-path rk note add: %v\nstderr: %s", err, stderr)
	}
	var flagRes noteAddResult
	mustDecodeJSON(t, out, &flagRes)
	flagRaw := mustReadFile(t, filepath.Join(flagVault, flagRes.Path))
	resetCLIFlags()

	// Wizard path: synthetic result map -> wizardNoteParams ->
	// normalizeNoteAddParams -> createNote directly (the same
	// converge-point function the classic path calls).
	results := map[string]any{
		"title": "My Title",
		"body":  "some body text",
		"links": []string{},
	}
	raw := wizardNoteParams(results)
	params, err := normalizeNoteAddParams(raw)
	if err != nil {
		t.Fatalf("normalizeNoteAddParams: %v", err)
	}

	wizVault, _ := setupQueryVault(t)
	wizNotesDir := filepath.Join(wizVault, "notes")
	wizRes, err := createNote(wizNotesDir, params)
	if err != nil {
		t.Fatalf("createNote (wizard path): %v", err)
	}
	wizRaw := mustReadFile(t, filepath.Join(wizVault, wizRes.Path))

	got := normalizeVolatileFrontmatter(wizRaw)
	want := normalizeVolatileFrontmatter(flagRaw)
	if got != want {
		t.Errorf("wizard-path file != flag-path file (modulo id:/time:):\nwizard: %q\nflag:   %q", got, want)
	}
}
