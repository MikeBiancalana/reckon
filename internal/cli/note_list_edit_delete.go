package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/MikeBiancalana/reckon/internal/config"
	"github.com/MikeBiancalana/reckon/internal/node"
	"github.com/MikeBiancalana/reckon/internal/output"
	"github.com/spf13/cobra"
)

// noteListItem is one row of `rk note list` output.
type noteListItem struct {
	ID          string   `json:"id,omitempty"`
	Type        string   `json:"type"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Stage       string   `json:"stage,omitempty"`
	Tags        string   `json:"tags,omitempty"`
	Slug        string   `json:"slug"`
	Path        string   `json:"path"`
	Aliases     []string `json:"aliases,omitempty"`
}

// noteListResult wraps note rows so empty JSON output is {"items": []}.
type noteListResult struct {
	Items []noteListItem `json:"items"`
}

func (r noteListResult) Pretty() string {
	if len(r.Items) == 0 {
		return "note: no notes"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "note: %d note(s)", len(r.Items))
	for _, item := range r.Items {
		title := item.Title
		if title == "" {
			title = item.Slug
		}
		fmt.Fprintf(&b, "\n  %s [%s] %s (%s)", item.ID, item.Type, title, item.Path)
	}
	return b.String()
}

func runNoteListE(cmd *cobra.Command, args []string) error {
	defer resetNoteFlags(cmd)

	mode, err := output.ModeFromFlags(jsonFlag, ndjsonFlag)
	if err != nil {
		return fmt.Errorf("note list: %w", err)
	}
	cfg, err := config.LoadWithOverrides(vaultFlag, "")
	if err != nil {
		return fmt.Errorf("note list: load config: %w", err)
	}
	files, err := noteFiles(filepath.Join(cfg.VaultDir, "notes"))
	if err != nil {
		return fmt.Errorf("note list: scan notes dir: %w", err)
	}

	res := noteListResult{Items: []noteListItem{}}
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("note list: read %s: %w", path, err)
		}
		n, err := node.Parse(raw)
		if err != nil {
			return fmt.Errorf("note list: parse %s: %w", path, err)
		}
		res.Items = append(res.Items, noteListItem{
			ID:          n.ULID,
			Type:        n.Type,
			Title:       n.Props["title"],
			Description: n.Props["description"],
			Stage:       n.Props["stage"],
			Tags:        n.Props["tags"],
			Slug:        strings.TrimSuffix(filepath.Base(path), ".md"),
			Path:        relTodoPath(cfg.VaultDir, path),
			Aliases:     append([]string(nil), n.Aliases...),
		})
	}
	sort.Slice(res.Items, func(i, j int) bool {
		if res.Items[i].Path == res.Items[j].Path {
			return res.Items[i].ID < res.Items[j].ID
		}
		return res.Items[i].Path < res.Items[j].Path
	})

	// List is a query: its data is the requested output, even with --quiet.
	if err := output.New(cmd.OutOrStdout(), mode).Print(res); err != nil {
		return fmt.Errorf("note list: print result: %w", err)
	}
	return nil
}

// noteEditResult summarizes the fields changed by `rk note edit` and carries
// the resulting note's current values.
type noteEditResult struct {
	ID          string   `json:"id,omitempty"`
	Ref         string   `json:"ref"`
	Path        string   `json:"path"`
	Type        string   `json:"type"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Stage       string   `json:"stage,omitempty"`
	Tags        string   `json:"tags,omitempty"`
	Author      string   `json:"author,omitempty"`
	Aliases     []string `json:"aliases,omitempty"`
	Body        string   `json:"body"`
	Changed     []string `json:"changed,omitempty"`
}

func (r noteEditResult) Pretty() string {
	return fmt.Sprintf("note: updated %s (%s)", r.Path, strings.Join(r.Changed, ", "))
}

func runNoteEditE(cmd *cobra.Command, args []string) error {
	defer resetNoteFlags(cmd)

	ref := args[0]
	if err := checkNoteRef("note edit", ref); err != nil {
		return err
	}
	flags := cmd.Flags()
	requested := make(map[string]bool)
	for _, name := range []string{"title", "description", "stage", "tag", "alias", "body", "type", "author"} {
		requested[name] = flags.Changed(name)
	}
	if !requested["title"] && !requested["description"] && !requested["stage"] &&
		!requested["tag"] && !requested["alias"] && !requested["body"] &&
		!requested["type"] && !requested["author"] {
		return fmt.Errorf("note edit: nothing to change (give --title/--description/--stage/--tag/--alias/--body/--type/--author)")
	}
	stringValues := make(map[string]string, 6)
	for _, name := range []string{"title", "description", "stage", "body", "type", "author"} {
		value, err := flags.GetString(name)
		if err != nil {
			return fmt.Errorf("note edit: read --%s: %w", name, err)
		}
		stringValues[name] = value
	}
	rawTags, err := flags.GetStringArray("tag")
	if err != nil {
		return fmt.Errorf("note edit: read --tag: %w", err)
	}
	rawAliases, err := flags.GetStringArray("alias")
	if err != nil {
		return fmt.Errorf("note edit: read --alias: %w", err)
	}
	if requested["title"] && strings.TrimSpace(stringValues["title"]) == "" {
		return fmt.Errorf("note edit: --title must not be empty")
	}
	if requested["type"] && strings.TrimSpace(stringValues["type"]) == "" {
		return fmt.Errorf("note edit: --type must not be empty")
	}
	stage := strings.TrimSpace(stringValues["stage"])
	if requested["stage"] && stage != "" {
		if err := validateStage(stage); err != nil {
			return fmt.Errorf("note edit: %w", err)
		}
	}
	for _, field := range []struct {
		name         string
		value        string
		allowNewline bool
	}{
		{name: "title", value: stringValues["title"]},
		{name: "description", value: stringValues["description"]},
		{name: "stage", value: stringValues["stage"]},
		{name: "body", value: stringValues["body"], allowNewline: true},
		{name: "type", value: stringValues["type"]},
		{name: "author", value: stringValues["author"]},
	} {
		if requested[field.name] && !field.allowNewline && strings.ContainsAny(field.value, "\r\n") {
			return fmt.Errorf("note edit: --%s must be a single line", field.name)
		}
	}
	var tags, aliases []string
	if requested["tag"] {
		var err error
		tags, err = cleanNoteListValues(rawTags)
		if err != nil {
			return fmt.Errorf("note edit: --tag: %w", err)
		}
	}
	if requested["alias"] {
		var err error
		aliases, err = cleanNoteListValues(rawAliases)
		if err != nil {
			return fmt.Errorf("note edit: --alias: %w", err)
		}
	}

	mode, err := output.ModeFromFlags(jsonFlag, ndjsonFlag)
	if err != nil {
		return fmt.Errorf("note edit: %w", err)
	}
	cfg, err := config.LoadWithOverrides(vaultFlag, "")
	if err != nil {
		return fmt.Errorf("note edit: load config: %w", err)
	}
	notesDir := filepath.Join(cfg.VaultDir, "notes")
	n, path, err := resolveNoteRef("note edit", notesDir, ref)
	if err != nil {
		return err
	}
	if n == nil {
		return fmt.Errorf("note edit: no note found matching %q (not found)", ref)
	}
	original := n.Serialize()
	res := noteEditResult{ID: n.ULID, Ref: ref, Path: relTodoPath(cfg.VaultDir, path)}

	if requested["title"] {
		if err := n.UpsertField("title", strings.TrimSpace(stringValues["title"])); err != nil {
			return fmt.Errorf("note edit: --title: %w", err)
		}
		res.Changed = append(res.Changed, "title")
	}
	if requested["description"] {
		if err := setOrClearNoteField(n, "description", strings.TrimSpace(stringValues["description"])); err != nil {
			return fmt.Errorf("note edit: --description: %w", err)
		}
		res.Changed = append(res.Changed, "description")
	}
	if requested["stage"] {
		if err := setOrClearNoteField(n, "stage", stage); err != nil {
			return fmt.Errorf("note edit: --stage: %w", err)
		}
		res.Changed = append(res.Changed, "stage")
	}
	if requested["tag"] {
		if len(tags) == 0 {
			err = n.RemoveField("tags")
		} else {
			err = n.UpsertField("tags", "["+strings.Join(tags, ", ")+"]")
		}
		if err != nil {
			return fmt.Errorf("note edit: --tag: %w", err)
		}
		res.Changed = append(res.Changed, "tags")
	}
	if requested["alias"] {
		if err := n.SetAliases(aliases); err != nil {
			return fmt.Errorf("note edit: --alias: %w", err)
		}
		res.Changed = append(res.Changed, "aliases")
	}
	if requested["body"] {
		body := stringValues["body"]
		if body != "" && !strings.HasSuffix(body, "\n") {
			body += "\n"
		}
		if err := replaceNoteBody(n, body); err != nil {
			return fmt.Errorf("note edit: --body: %w", err)
		}
		res.Changed = append(res.Changed, "body")
	}
	if requested["type"] {
		if err := n.UpsertField("type", strings.TrimSpace(stringValues["type"])); err != nil {
			return fmt.Errorf("note edit: --type: %w", err)
		}
		res.Changed = append(res.Changed, "type")
	}
	if requested["author"] {
		if err := setOrClearNoteField(n, "author", strings.TrimSpace(stringValues["author"])); err != nil {
			return fmt.Errorf("note edit: --author: %w", err)
		}
		res.Changed = append(res.Changed, "author")
	}

	res.Type = n.Type
	res.Title = n.Props["title"]
	res.Description = n.Props["description"]
	res.Stage = n.Props["stage"]
	res.Tags = n.Props["tags"]
	res.Author = n.Author
	res.Aliases = append([]string(nil), n.Aliases...)
	res.Body = n.Body
	if !bytes.Equal(original, n.Serialize()) {
		if err := writeFileAtomic(path, n.Serialize()); err != nil {
			return fmt.Errorf("note edit: write: %w", err)
		}
	}
	if err := reconcileAfterEdit(nil, cfg); err != nil && !quietFlag {
		fmt.Fprintf(cmd.ErrOrStderr(), "note edit: warning: reconcile index after write: %v\n", err)
	}
	if !(mode == output.Pretty && quietFlag) {
		if err := output.New(cmd.OutOrStdout(), mode).Print(res); err != nil {
			return fmt.Errorf("note edit: print result (file already written): %w", err)
		}
	}
	return nil
}

func setOrClearNoteField(n *node.Node, key, value string) error {
	if value == "" {
		return n.RemoveField(key)
	}
	return n.UpsertField(key, value)
}

func cleanNoteListValues(values []string) ([]string, error) {
	cleaned := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, raw := range values {
		if strings.ContainsAny(raw, "\r\n") {
			return nil, fmt.Errorf("value %q must be a single line", raw)
		}
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		// The node format uses simple flow lists without YAML unquoting. Reject
		// delimiters rather than silently dropping values or writing a list that
		// reads back with different identities.
		if strings.ContainsAny(value, ",[]{}\\\"'") {
			return nil, fmt.Errorf("value %q contains unsupported flow-list delimiters (comma, brackets, braces, quotes, or backslash)", value)
		}
		if seen[value] {
			continue
		}
		seen[value] = true
		cleaned = append(cleaned, value)
	}
	return cleaned, nil
}

// replaceNoteBody replaces only the body suffix, leaving the authoritative
// frontmatter bytes untouched, then re-parses so all derived views stay in
// sync with Raw.
func replaceNoteBody(n *node.Node, body string) error {
	bodyStart := len(n.Raw) - len(n.Body)
	if bodyStart < 0 || string(n.Raw[bodyStart:]) != n.Body {
		return fmt.Errorf("internal: node body is not a suffix of raw bytes")
	}
	updated := make([]byte, 0, bodyStart+len(body))
	updated = append(updated, n.Raw[:bodyStart]...)
	updated = append(updated, body...)
	reparsed, err := node.ParseAt(updated, n.Loc)
	if err != nil {
		return fmt.Errorf("re-parse after body splice: %w", err)
	}
	*n = *reparsed
	return nil
}

// noteDeleteResult is the structured summary of one `rk note delete` run.
type noteDeleteResult struct {
	ID    string `json:"id,omitempty"`
	Ref   string `json:"ref"`
	Path  string `json:"path"`
	Title string `json:"title,omitempty"`
}

func (r noteDeleteResult) Pretty() string {
	return fmt.Sprintf("note: deleted %s (id %s)", r.Path, r.ID)
}

func runNoteDeleteE(cmd *cobra.Command, args []string) error {
	defer resetNoteFlags(cmd)

	ref := args[0]
	if err := checkNoteRef("note delete", ref); err != nil {
		return err
	}
	mode, err := output.ModeFromFlags(jsonFlag, ndjsonFlag)
	if err != nil {
		return fmt.Errorf("note delete: %w", err)
	}
	cfg, err := config.LoadWithOverrides(vaultFlag, "")
	if err != nil {
		return fmt.Errorf("note delete: load config: %w", err)
	}
	n, path, err := resolveNoteRef("note delete", filepath.Join(cfg.VaultDir, "notes"), ref)
	if err != nil {
		return err
	}
	if n == nil {
		return fmt.Errorf("note delete: no note found matching %q (not found)", ref)
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("note delete: remove %s: %w", path, err)
	}
	if err := reconcileAfterEdit(nil, cfg); err != nil && !quietFlag {
		fmt.Fprintf(cmd.ErrOrStderr(), "note delete: warning: reconcile index after write: %v\n", err)
	}
	res := noteDeleteResult{
		ID: n.ULID, Ref: ref, Path: relTodoPath(cfg.VaultDir, path), Title: n.Props["title"],
	}
	if !(mode == output.Pretty && quietFlag) {
		if err := output.New(cmd.OutOrStdout(), mode).Print(res); err != nil {
			return fmt.Errorf("note delete: print result: %w", err)
		}
	}
	return nil
}
