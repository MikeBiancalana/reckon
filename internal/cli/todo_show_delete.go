package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/MikeBiancalana/reckon/internal/config"
	"github.com/MikeBiancalana/reckon/internal/node"
	"github.com/MikeBiancalana/reckon/internal/output"
	"github.com/spf13/cobra"
)

// todoShowResult is the full structured representation of one durable or
// ephemeral todo. Props copies all frontmatter props, including fields that
// also have dedicated result columns and extension fields without them.
type todoShowResult struct {
	Kind      string            `json:"kind"`
	Ref       string            `json:"ref"`
	ID        string            `json:"id,omitempty"`
	Path      string            `json:"path,omitempty"`
	Container string            `json:"container,omitempty"`
	Line      int               `json:"line,omitempty"`
	State     string            `json:"state,omitempty"`
	Checked   *bool             `json:"checked,omitempty"`
	Scheduled string            `json:"scheduled,omitempty"`
	Deadline  string            `json:"deadline,omitempty"`
	Priority  string            `json:"priority,omitempty"`
	Depends   string            `json:"depends,omitempty"`
	Repeat    string            `json:"repeat,omitempty"`
	Aliases   []string          `json:"aliases,omitempty"`
	Author    string            `json:"author,omitempty"`
	Time      string            `json:"time,omitempty"`
	Props     map[string]string `json:"props,omitempty"`
	Body      string            `json:"body"`
	Title     string            `json:"title,omitempty"`
}

func (r todoShowResult) Pretty() string {
	if r.Kind == "ephemeral" {
		mark := " "
		if r.Checked != nil && *r.Checked {
			mark = "x"
		}
		return fmt.Sprintf("todo: %s#%d [%s] %s", r.Container, r.Line, mark, r.Body)
	}

	var b strings.Builder
	title := r.Title
	if title == "" {
		title = r.ID
	}
	fmt.Fprintf(&b, "todo: %s [%s] %s", r.ID, r.State, title)
	fmt.Fprintf(&b, "\n  path: %s", r.Path)
	for _, field := range []struct {
		name  string
		value string
	}{
		{"scheduled", r.Scheduled},
		{"deadline", r.Deadline},
		{"priority", r.Priority},
		{"depends", r.Depends},
		{"repeat", r.Repeat},
		{"author", r.Author},
		{"time", r.Time},
	} {
		if field.value != "" {
			fmt.Fprintf(&b, "\n  %s: %s", field.name, field.value)
		}
	}
	if len(r.Aliases) > 0 {
		fmt.Fprintf(&b, "\n  aliases: %s", strings.Join(r.Aliases, ", "))
	}
	if r.Body != "" {
		b.WriteString("\n  body:")
		for _, line := range strings.Split(strings.TrimSuffix(r.Body, "\n"), "\n") {
			fmt.Fprintf(&b, "\n    %s", line)
		}
	}
	return b.String()
}

// todoDeleteResult is the structured summary of one `rk todo delete` run.
type todoDeleteResult struct {
	Kind string `json:"kind"`
	Ref  string `json:"ref"`
	Path string `json:"path,omitempty"`
	ID   string `json:"id,omitempty"`
	Line int    `json:"line,omitempty"`
}

func (r todoDeleteResult) Pretty() string {
	if r.Kind == "ephemeral" {
		return fmt.Sprintf("todo: deleted ephemeral item %d from %s", r.Line, r.Path)
	}
	return fmt.Sprintf("todo: deleted %s (id %s)", r.Path, r.ID)
}

func runTodoShowE(cmd *cobra.Command, args []string) error {
	defer resetTodoFlags(cmd)

	ref := args[0]
	ephemeral, err := cmd.Flags().GetBool("ephemeral")
	if err != nil {
		return fmt.Errorf("todo show: read --ephemeral: %w", err)
	}
	mode, err := output.ModeFromFlags(jsonFlag, ndjsonFlag)
	if err != nil {
		return fmt.Errorf("todo show: %w", err)
	}
	cfg, err := config.LoadWithOverrides(vaultFlag, "")
	if err != nil {
		return fmt.Errorf("todo show: load config: %w", err)
	}

	var res todoShowResult
	if ephemeral {
		res, err = showEphemeralTodo(cfg.VaultDir, ref)
	} else {
		res, err = showDurableTodo(cfg.VaultDir, ref)
	}
	if err != nil {
		return err
	}
	// Show is a query: its data is the requested output, even with --quiet.
	return output.New(cmd.OutOrStdout(), mode).Print(res)
}

func showDurableTodo(vaultDir, ref string) (todoShowResult, error) {
	n, path, err := resolveDurableTodoRef("todo show", vaultDir, ref)
	if err != nil {
		return todoShowResult{}, err
	}
	if n == nil {
		return todoShowResult{}, fmt.Errorf("todo show: no todo found matching %q (not found)", ref)
	}

	var depends []string
	for _, link := range n.Links {
		if link.Rel == "depends-on" || link.Rel == "depends" {
			depends = append(depends, link.To)
		}
	}
	props := make(map[string]string, len(n.Props))
	for key, value := range n.Props {
		props[key] = value
	}
	return todoShowResult{
		Kind:      "durable",
		Ref:       ref,
		ID:        n.ULID,
		Path:      relTodoPath(vaultDir, path),
		State:     n.Props["state"],
		Scheduled: n.Props["scheduled"],
		Deadline:  n.Props["deadline"],
		Priority:  n.Props["priority"],
		Depends:   strings.Join(depends, ", "),
		Repeat:    n.Props["repeat"],
		Aliases:   append([]string(nil), n.Aliases...),
		Author:    n.Author,
		Time:      n.Time,
		Props:     props,
		Body:      n.Body,
		Title:     deriveTodoTitle(n.Body),
	}, nil
}

func showEphemeralTodo(vaultDir, ref string) (todoShowResult, error) {
	_, item, err := loadEphemeralTodoForRef("todo show", vaultDir, ref)
	if err != nil {
		return todoShowResult{}, err
	}
	checked := item.checked
	return todoShowResult{
		Kind:      "ephemeral",
		Ref:       ref,
		Container: "todos/inbox.md",
		Line:      item.index,
		Checked:   &checked,
		Body:      item.text,
		Title:     item.text,
	}, nil
}

func runTodoDeleteE(cmd *cobra.Command, args []string) error {
	defer resetTodoFlags(cmd)

	ref := args[0]
	ephemeral, err := cmd.Flags().GetBool("ephemeral")
	if err != nil {
		return fmt.Errorf("todo delete: read --ephemeral: %w", err)
	}
	mode, err := output.ModeFromFlags(jsonFlag, ndjsonFlag)
	if err != nil {
		return fmt.Errorf("todo delete: %w", err)
	}
	cfg, err := config.LoadWithOverrides(vaultFlag, "")
	if err != nil {
		return fmt.Errorf("todo delete: load config: %w", err)
	}

	var res todoDeleteResult
	if ephemeral {
		res, err = deleteEphemeralTodo(cfg.VaultDir, ref)
	} else {
		res, err = deleteDurableTodo(cfg.VaultDir, ref)
	}
	if err != nil {
		return err
	}
	if !ephemeral {
		if err := reconcileAfterEdit(nil, cfg); err != nil && !quietFlag {
			fmt.Fprintf(cmd.ErrOrStderr(), "todo delete: warning: reconcile index after write: %v\n", err)
		}
	}
	if !(mode == output.Pretty && quietFlag) {
		if err := output.New(cmd.OutOrStdout(), mode).Print(res); err != nil {
			return fmt.Errorf("todo delete: print result: %w", err)
		}
	}
	return nil
}

func deleteDurableTodo(vaultDir, ref string) (todoDeleteResult, error) {
	n, path, err := resolveDurableTodoRef("todo delete", vaultDir, ref)
	if err != nil {
		return todoDeleteResult{}, err
	}
	if n == nil {
		return todoDeleteResult{}, fmt.Errorf("todo delete: no todo found matching %q (not found)", ref)
	}
	if err := os.Remove(path); err != nil {
		return todoDeleteResult{}, fmt.Errorf("todo delete: remove %s: %w", path, err)
	}
	return todoDeleteResult{
		Kind: "durable",
		Ref:  ref,
		Path: relTodoPath(vaultDir, path),
		ID:   n.ULID,
	}, nil
}

func deleteEphemeralTodo(vaultDir, ref string) (todoDeleteResult, error) {
	raw, item, err := loadEphemeralTodoForRef("todo delete", vaultDir, ref)
	if err != nil {
		return todoDeleteResult{}, err
	}
	updated, ok, err := removeChecklistLine(raw, item.index)
	if err != nil {
		return todoDeleteResult{}, fmt.Errorf("todo delete: update checkbox: %w", err)
	}
	if !ok {
		return todoDeleteResult{}, fmt.Errorf("todo delete: index %d out of range (not found)", item.index)
	}
	path := filepath.Join(vaultDir, "todos", "inbox.md")
	if err := writeFileAtomic(path, updated); err != nil {
		return todoDeleteResult{}, fmt.Errorf("todo delete: write %s: %w", path, err)
	}
	return todoDeleteResult{Kind: "ephemeral", Ref: ref, Path: "todos/inbox.md", Line: item.index}, nil
}

func loadEphemeralTodoForRef(verb, vaultDir, ref string) ([]byte, checklistLineItem, error) {
	idx, err := strconv.Atoi(ref)
	if err != nil || idx < 1 {
		return nil, checklistLineItem{}, fmt.Errorf("%s: --ephemeral requires a positive 1-based index, got %q", verb, ref)
	}
	path := filepath.Join(vaultDir, "todos", "inbox.md")
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, checklistLineItem{}, fmt.Errorf("%s: ephemeral container not found (not found): %s", verb, path)
	}
	if err != nil {
		return nil, checklistLineItem{}, fmt.Errorf("%s: read %s: %w", verb, path, err)
	}
	if bytes.Contains(raw, []byte("\r\n")) {
		return nil, checklistLineItem{}, fmt.Errorf("%s: CRLF line endings are not supported (reckon-vj55): %s", verb, path)
	}
	n, err := node.Parse(raw)
	if err != nil {
		return nil, checklistLineItem{}, fmt.Errorf("%s: parse %s: %w", verb, path, err)
	}
	for _, item := range splitChecklistLines(n.Body) {
		if item.index == idx {
			return raw, item, nil
		}
	}
	return nil, checklistLineItem{}, fmt.Errorf("%s: index %d out of range (not found)", verb, idx)
}

// removeChecklistLine removes exactly one checkbox line from the parsed node
// body, preserving every other byte including all frontmatter. When the final
// unterminated body line is removed, its preceding newline goes with it so the
// body does not gain a trailing newline.
func removeChecklistLine(raw []byte, idx int) ([]byte, bool, error) {
	n, err := node.Parse(raw)
	if err != nil {
		return nil, false, fmt.Errorf("parse ephemeral container: %w", err)
	}
	body := []byte(n.Body)
	matches := checklistMarkRe.FindAllSubmatchIndex(body, -1)
	if idx < 1 || idx > len(matches) {
		return nil, false, nil
	}
	match := matches[idx-1]
	start := bytes.LastIndexByte(body[:match[0]], '\n') + 1
	end := len(body)
	terminated := false
	if newline := bytes.IndexByte(body[match[1]:], '\n'); newline >= 0 {
		end = match[1] + newline + 1
		terminated = true
	}
	if !terminated && start > 0 {
		start--
	}
	updatedBody := make([]byte, 0, len(body)-(end-start))
	updatedBody = append(updatedBody, body[:start]...)
	updatedBody = append(updatedBody, body[end:]...)
	updated, err := spliceEphemeralBody(raw, n, updatedBody)
	if err != nil {
		return nil, false, err
	}
	return updated, true, nil
}

func deriveTodoTitle(body string) string {
	for _, line := range strings.Split(body, "\n") {
		if title := strings.TrimSpace(line); title != "" {
			return title
		}
	}
	return ""
}
